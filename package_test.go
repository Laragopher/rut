package rut_test

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/laragopher/rut"
)

// These tests change the process-wide settings, so they do not run in
// parallel, and each restores the defaults.

func TestRegisterAppliesConfig(t *testing.T) {
	defer rut.Reset()
	newApp(t, func(c *rut.Config) {
		c.Format = rut.FormatRaw
		c.Uppercase = false
		basic := rut.FormatBasic
		c.JSONFormat = &basic
	})

	r := rut.Of(20490006, "K")
	if r.Vd != "k" || r.String() != "20490006k" {
		t.Errorf("got %+v %s", r, r)
	}
	if got, _ := json.Marshal(r); string(got) != `"20490006-k"` {
		t.Errorf("json: %s", got)
	}
}

func TestRegisterReadsBlacklistFromEnvironment(t *testing.T) {
	defer rut.Reset()
	dummy := rut.FromNum(11111111)

	newAppEnv(t, map[string]string{"RUT_BLACKLIST_DUMMIES": "false"})
	if rut.IsBlacklisted(dummy) {
		t.Error("RUT_BLACKLIST_DUMMIES=false did not turn the blacklist off")
	}
	newAppEnv(t, map[string]string{"RUT_BLACKLIST_DUMMIES": "true"})
	if !rut.IsBlacklisted(dummy) {
		t.Error("RUT_BLACKLIST_DUMMIES=true did not turn the blacklist on")
	}
}

func TestRegisterDefaults(t *testing.T) {
	defer rut.Reset()
	c := newApp(t)

	r := rut.Of(20490006, "k")
	if r.Vd != "K" || r.String() != "20.490.006-K" {
		t.Errorf("got %+v %s", r, r)
	}
	if got, _ := json.Marshal(r); string(got) != `"20.490.006-K"` {
		t.Errorf("json: %s", got)
	}
	if rut.IsBlacklisted(rut.FromNum(11111111)) {
		t.Error("the blacklist is off by default")
	}
	expect(t, c.Context(), rut.Valid(), rut.FromNum(11111111))
}

func TestConfigureRunsAfterEnvironment(t *testing.T) {
	defer rut.Reset()
	newAppEnv(t, map[string]string{"RUT_BLACKLIST_DUMMIES": "false"}, func(c *rut.Config) { c.BlacklistDummies = true })

	if !rut.IsBlacklisted(rut.FromNum(11111111)) {
		t.Error("configure did not override the environment")
	}
}

func TestInvalidBlacklistValueAbortsStartup(t *testing.T) {
	defer rut.Reset()
	t.Setenv("RUT_BLACKLIST_DUMMIES", "maybe")

	_, err := laravel.New(laravel.Options{Packages: []laravel.Package{rut.New()}})
	if err == nil {
		t.Fatal("expected an error")
	}
	t.Log(err)
}

func TestDefaultDummies(t *testing.T) {
	nums := []int{
		177777, 233333, 466666, 522222, 699999, 755555, 811111, 988888,
		1777777, 2333333, 4666666, 5222222, 6999999, 7555555, 8111111, 9888888,
		11111111, 22222222, 33333333, 76000000, 77777777, 88888888, 99999999,
	}
	got := rut.DefaultDummies()
	if len(got) != len(nums) {
		t.Fatalf("got %d dummies", len(got))
	}
	for i, num := range nums {
		if got[i] != rut.FromNum(num) || !got[i].IsValid() {
			t.Errorf("dummy %d: got %+v", i, got[i])
		}
	}
	if got[16].Format(rut.FormatStrict) != "11.111.111-1" {
		t.Errorf("got %s", got[16])
	}
}

func TestConfiguredDummiesReplaceTheDefaults(t *testing.T) {
	defer rut.Reset()
	newApp(t, func(c *rut.Config) { c.BlacklistDummies = true; c.Dummies = []int{24000000, 18765432} })

	for num, want := range map[int]bool{24000000: true, 18765432: true, 11111111: false} {
		if got := rut.IsBlacklisted(rut.FromNum(num)); got != want {
			t.Errorf("%d: got %v", num, got)
		}
	}
	// The digit is ignored.
	if !rut.IsBlacklisted(rut.Rut{Num: 24000000, Vd: "1"}) {
		t.Error("only the number counts")
	}
}

func TestDefaultDummiesAreBlacklistedOnlyWhenEnabled(t *testing.T) {
	defer rut.Reset()
	newApp(t, func(c *rut.Config) { c.BlacklistDummies = true })
	for _, d := range rut.DefaultDummies() {
		if !rut.IsBlacklisted(d) {
			t.Errorf("%s", d)
		}
	}
	if rut.IsBlacklisted(rut.FromNum(18765432)) {
		t.Error("a regular RUT is not a dummy")
	}

	newApp(t, func(c *rut.Config) { c.BlacklistDummies = false })
	for _, d := range rut.DefaultDummies() {
		if rut.IsBlacklisted(d) {
			t.Errorf("%s", d)
		}
	}
}

// Apps in parallel tests write the settings while others read them. The
// race detector checks it.
func TestSettingsAreRaceFree(t *testing.T) {
	formats := []rut.Format{rut.FormatStrict, rut.FormatBasic, rut.FormatRaw}
	t.Cleanup(rut.Reset)

	t.Run("apps", func(t *testing.T) {
		for _, format := range formats {
			t.Run(fmt.Sprint(format), func(t *testing.T) {
				t.Parallel()
				newApp(t, func(c *rut.Config) { c.Format = format })
				_ = rut.Of(1, "K").String()
			})
		}
	})

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 200 {
				restore := rut.Apply(rut.Config{Format: formats[i%3], Uppercase: i%2 == 0})
				_ = rut.Of(20490006, "k").String()
				_, _ = json.Marshal(rut.FromNum(20490006))
				_ = rut.IsBlacklisted(rut.FromNum(11111111))
				restore()
			}
		})
	}
	wg.Wait()
}

func TestRutIsModelFieldAndFormFieldInTheSameType(t *testing.T) {
	t.Parallel()
	c := newApp(t)
	ctx := c.Context()

	c.PostJSON("/api/users", map[string]any{"name": "Ana", "rut": "53.851.562-0"}).
		AssertOK().AssertJSON(map[string]any{"id": 1, "name": "Ana", "rut": "53.851.562-0"})
	c.AssertDatabaseHas("users", db.Values{"name": "Ana", "rut_num": 53851562, "rut_vd": "0"})

	// A lowercase digit and loose characters are bound as text, then stored normalized.
	c.PostJSON("/api/users", map[string]any{"name": "Carmen", "rut": "20.490.006-k"}).AssertOK()
	c.AssertDatabaseHas("users", db.Values{"name": "Carmen", "rut_num": 20490006, "rut_vd": "K"})

	u, err := model.Query[User]().WhereEq("rut", rut.Of(53851562, "0")).First(ctx)
	if err != nil || u.Name != "Ana" || u.Rut != rut.Of(53851562, "0") {
		t.Errorf("read back: %+v %v", u, err)
	}
	if got, _ := json.Marshal(u); string(got) != `{"id":1,"name":"Ana","rut":"53.851.562-0"}` {
		t.Errorf("json: %s", got)
	}

	// Text that holds no RUT fails binding; a wrong digit fails the rule.
	c.PostJSON("/api/users", map[string]any{"name": "x", "rut": "zz"}).AssertInvalidMessage("rut", "The rut field is invalid.")
	c.PostJSON("/api/users", map[string]any{"name": "x", "rut": "53.851.562-1"}).AssertInvalidMessage("rut", invalidMsg)
	c.AssertDatabaseCount("users", 2)
}

func TestRutBindsThroughPointer(t *testing.T) {
	t.Parallel()
	c := newApp(t)

	c.PostJSON("/api/forms", map[string]any{"rut": "14328145-0", "opt": "20490006-K"}).
		AssertOK().AssertJSON(map[string]any{"rut": "14.328.145-0", "opt": "20.490.006-K"})
	c.PostJSON("/api/forms", map[string]any{"rut": "14328145-0"}).
		AssertOK().AssertJSON(map[string]any{"rut": "14.328.145-0", "opt": nil})
	c.PostJSON("/api/forms", map[string]any{"rut": "14328145-0", "opt": "nope"}).
		AssertInvalidMessage("opt", "The opt field is invalid.")
	c.PostJSON("/api/forms", map[string]any{"rut": "14328145-0", "opt": "14328145-1"}).
		AssertInvalidMessage("opt", "The opt field must be a valid RUT.")
}

func TestColumns(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	for _, column := range []string{"rut_num", "rut_vd", "alt_num", "alt_vd"} {
		table := "users"
		if column[0] == 'a' {
			table = "contacts"
		}
		if ok, err := schema.HasColumn(ctx, table, column); err != nil || !ok {
			t.Errorf("%s.%s: %v %v", table, column, ok, err)
		}
	}

	// rut_num and rut_vd are not null; alt_num and alt_vd are.
	if err := model.Create(ctx, &Contact{}); err != nil {
		t.Errorf("nullable columns reject NULL: %v", err)
	}
	if err := db.Table("users").Insert(ctx, db.Values{"name": "x"}); err == nil {
		t.Error("mandatory columns accept NULL")
	}
}

func TestNullableEmbed(t *testing.T) {
	t.Parallel()
	c := newApp(t)
	ctx := c.Context()

	with := Contact{Alt: rut.NewNullRut(rut.Of(20490006, "K"))}
	without := Contact{}
	for _, contact := range []*Contact{&with, &without} {
		if err := model.Create(ctx, contact); err != nil {
			t.Fatal(err)
		}
	}
	c.AssertDatabaseHas("contacts", db.Values{"alt_num": 20490006, "alt_vd": "K"})
	c.AssertDatabaseHas("contacts", db.Values{"alt_num": nil, "alt_vd": nil})

	got, err := model.Query[Contact]().Get(ctx)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v %v", got, err)
	}
	for _, contact := range got {
		r, ok := contact.Alt.Rut()
		if contact.ID == with.ID && (!ok || r != rut.Of(20490006, "K")) || contact.ID == without.ID && ok {
			t.Errorf("%+v: %+v %v", contact, r, ok)
		}
	}

	found, err := rut.Find[Contact](ctx, "alt_num", rut.FromNum(20490006))
	if err != nil || found.ID != with.ID {
		t.Errorf("Find: %+v %v", found, err)
	}
	if out, _ := json.Marshal(without); string(out) != `{"id":2,"alt":null}` {
		t.Errorf("json: %s", out)
	}
}
