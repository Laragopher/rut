package rut_test

import (
	"context"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/laragopher/rut"
)

const (
	invalidMsg  = "The rut field must be a valid RUT."
	strictMsg   = "The rut field must be a properly formatted RUT."
	selectedMsg = "The selected rut is invalid."
	takenMsg    = "The rut has already been taken."
)

// run validates value as the "rut" field and returns its messages.
func run(t *testing.T, ctx context.Context, value any, r validation.Rule) []string {
	t.Helper()

	var f struct {
		Rut any `json:"rut"`
	}
	f.Rut = value
	errs, err := validation.Validate(ctx, &f, rule.Field(&f.Rut, r))
	if err != nil {
		t.Fatal(err)
	}

	return errs.Messages("rut")
}

func expect(t *testing.T, ctx context.Context, r validation.Rule, value any, want ...string) {
	t.Helper()

	got := run(t, ctx, value, r)
	if len(got) != len(want) || (len(want) == 1 && got[0] != want[0]) {
		t.Errorf("%#v: got %v, want %v", value, got, want)
	}
}

func TestValidRule(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	for _, ok := range []any{
		"14328145-0", "143281450", "19.743.721-9", "1974WD!37ASDASD219.", "20490006k",
		143281450, float64(143281450), rut.Of(14328145, "0"), rut.FromNum(14328145),
		[]any{"14328145-0", "143281450", 197437219}, []string{"19.743.721-9"}, []string{},
	} {
		expect(t, ctx, rut.Valid(), ok)
	}

	for _, bad := range []any{
		"14328145-K", "14328145K", 143281452, rut.Of(14328145, "2"), []string{"14328145K"},
		[]string{"14328145K", "14328145-1"}, []any{"14328145-0", ""}, []any{"14328145-0", "14328145-K"},
		map[string]any{"num": 14328145}, true,
	} {
		expect(t, ctx, rut.Valid(), bad, invalidMsg)
	}
}

func TestValidRuleBlankIsSkipped(t *testing.T) {
	t.Parallel()
	expect(t, newApp(t).Context(), rut.Valid(), "")
}

func TestValidRuleBoundRut(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	var f struct {
		Rut rut.Rut `json:"rut"`
	}
	f.Rut = rut.FromNum(14328145)
	errs, err := validation.Validate(ctx, &f, rule.Field(&f.Rut, rut.Valid()))
	if err != nil || len(errs.Messages("rut")) != 0 {
		t.Errorf("valid: %v %v", errs.Messages("rut"), err)
	}

	f.Rut = rut.Of(14328145, "2")
	errs, err = validation.Validate(ctx, &f, rule.Field(&f.Rut, rut.Valid()))
	if err != nil || len(errs.Messages("rut")) != 1 {
		t.Errorf("invalid: %v %v", errs.Messages("rut"), err)
	}
}

func TestRuleMessageOverride(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	expect(t, ctx, rut.Valid().Message("Bad :attribute."), "nope", "Bad rut.")
	expect(t, ctx, rut.ValidStrict().Message("Bad :attribute."), "nope", "Bad rut.")
	expect(t, ctx, rut.Valid(), "nope", invalidMsg) // the copy did not change the original
}

func TestValidStrictRule(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	for _, ok := range []any{"14.328.145-0", "19.743.721-9", []string{"14.328.145-0", "19.743.721-9"}} {
		expect(t, ctx, rut.ValidStrict(), ok)
	}
	for _, bad := range []any{
		"14328145-0", "14.328.145-K", 143281450, rut.FromNum(14328145),
		[]string{"14.328.145-K"}, []string{"19743721-9"}, []any{"14.328.145-0", ""},
	} {
		expect(t, ctx, rut.ValidStrict(), bad, strictMsg)
	}
}

// The blacklist is process-wide, so the tests that change it do not run in
// parallel, and each restores the defaults.
func TestRulesRejectBlacklistedDummies(t *testing.T) {
	defer rut.Reset()
	ctx := newApp(t, func(c *rut.Config) { c.BlacklistDummies = true }).Context()

	for _, dummy := range rut.DefaultDummies() {
		strict := dummy.Format(rut.FormatStrict)
		expect(t, ctx, rut.Valid(), strict, invalidMsg)
		expect(t, ctx, rut.ValidStrict(), strict, strictMsg)
	}

	rut.Apply(rut.Config{Uppercase: true}) // blacklist off
	for _, dummy := range rut.DefaultDummies() {
		strict := dummy.Format(rut.FormatStrict)
		expect(t, ctx, rut.Valid(), strict)
		expect(t, ctx, rut.ValidStrict(), strict)
	}
}

func TestExistsRule(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	for _, r := range []validation.Rule{rut.Exists[User](), rut.Exists[User]("rut")} {
		expect(t, ctx, r, "18.765.432-7")
		expect(t, ctx, r, "20490006k") // stored as K
		expect(t, ctx, r, carmen)
		expect(t, ctx, r, "53.851.562-0", selectedMsg) // valid, not stored
		expect(t, ctx, r, "18.765.432-1", selectedMsg) // invalid digit
		expect(t, ctx, r, "invalid", selectedMsg)
		expect(t, ctx, r, []string{"18765432-7"}, selectedMsg) // one value only
	}
}

func TestDatabaseRulesCompareDigitIgnoringCase(t *testing.T) {
	t.Parallel()
	c := newApp(t)
	ctx := c.Context()

	if err := model.Create(ctx, &User{Name: "Kay", Rut: rut.Rut{Num: 20490006, Vd: "k"}}); err != nil {
		t.Fatal(err)
	}
	expect(t, ctx, rut.Exists[User](), "20.490.006-K")
	expect(t, ctx, rut.Unique[User](), "20.490.006-K", takenMsg)
}

func TestExistsRuleStoredInvalidDigitFails(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	bad := User{Name: "Bad", Rut: rut.Rut{Num: 18765432, Vd: "1"}}
	if err := model.Create(ctx, &bad); err != nil {
		t.Fatal(err)
	}
	expect(t, ctx, rut.Exists[User](), "18.765.432-1", selectedMsg)
}

func TestExistsRuleWhere(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	expect(t, ctx, rut.Exists[User]().Where("name", "John"), "18.765.432-7")
	expect(t, ctx, rut.Exists[User]().Where("name", "Michael"), "18.765.432-7", selectedMsg)
	expect(t, ctx, rut.Exists[User]().Where("name", nil), "18.765.432-7", selectedMsg) // name is never NULL
}

func TestExistsRuleMessage(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	expect(t, ctx, rut.Exists[User]().Message("No :attribute here."), "53.851.562-0", "No rut here.")
	expect(t, ctx, rut.Exists[User](), "53.851.562-0", selectedMsg)
}

func TestExistsRuleBlacklist(t *testing.T) {
	defer rut.Reset()
	dummy := rut.FromNum(11111111)

	for blacklist, wantFail := range map[bool]bool{false: false, true: true} {
		ctx := seed(t, newApp(t, func(c *rut.Config) { c.BlacklistDummies = blacklist }))
		if err := model.Create(ctx, &User{Name: "Dummy", Rut: dummy}); err != nil {
			t.Fatal(err)
		}
		for _, r := range []validation.Rule{rut.Exists[User](), rut.NumExists[User]()} {
			if wantFail {
				expect(t, ctx, r, dummy, selectedMsg)
			} else {
				expect(t, ctx, r, dummy)
			}
		}
	}
}

func TestUniqueRule(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	for _, r := range []validation.Rule{rut.Unique[User](), rut.Unique[User]("rut")} {
		expect(t, ctx, r, "53.851.562-0")
		expect(t, ctx, r, "18.765.432-7", takenMsg)
		expect(t, ctx, r, "18.765.432-1", takenMsg) // an invalid RUT is never unique
		expect(t, ctx, r, "invalid", takenMsg)
	}
}

func TestUniqueRuleIgnore(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	users, err := model.Query[User]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	johnRow, michaelRow := users[0], users[1]

	expect(t, ctx, rut.Unique[User]().Ignore(johnRow.ID), "18.765.432-7")
	expect(t, ctx, rut.Unique[User]().Ignore(johnRow), "18.765.432-7")
	expect(t, ctx, rut.Unique[User]().Ignore(&johnRow), "18.765.432-7")
	expect(t, ctx, rut.Unique[User]().Ignore(michaelRow), "18.765.432-7", takenMsg)
	expect(t, ctx, rut.Unique[User]().Ignore(nil), "18.765.432-7", takenMsg)
	expect(t, ctx, rut.Unique[User]().Ignore((*User)(nil)), "18.765.432-7", takenMsg)
}

func TestUniqueRuleWhere(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	expect(t, ctx, rut.Unique[User]().Where("name", "Anything that is not John"), "18.765.432-7")
	expect(t, ctx, rut.Unique[User]().Where("name", "John"), "18.765.432-7", takenMsg)
}

// The PHP rule added a stray where clause when it had an ignore and no extra
// filter, and dropped the filter pairs when it had both. Ignore and Where
// combine without either.
func TestUniqueRuleIgnoreWithWhere(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	users, err := model.Query[User]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	johnRow, michaelRow := users[0], users[1]

	// John's own row is ignored, so nothing else matches.
	expect(t, ctx, rut.Unique[User]().Ignore(johnRow).Where("name", "John"), "18.765.432-7")
	// Another row is ignored, so John's row still matches both.
	expect(t, ctx, rut.Unique[User]().Ignore(michaelRow).Where("name", "John"), "18.765.432-7", takenMsg)
	// The filter does not match the ignored row's neighbor.
	expect(t, ctx, rut.Unique[User]().Ignore(michaelRow).Where("name", "Nobody"), "18.765.432-7")
}

func TestUniqueRuleMessage(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	expect(t, ctx, rut.Unique[User]().Message("Taken :attribute."), "18.765.432-7", "Taken rut.")
	expect(t, ctx, rut.Unique[User](), "18.765.432-7", takenMsg)
}

func TestUniqueRuleBlacklist(t *testing.T) {
	defer rut.Reset()
	dummy := rut.FromNum(11111111)

	expect(t, seed(t, newApp(t, func(c *rut.Config) { c.BlacklistDummies = false })), rut.Unique[User](), dummy)
	expect(t, seed(t, newApp(t, func(c *rut.Config) { c.BlacklistDummies = true })), rut.Unique[User](), dummy, takenMsg)
}

func TestNumExistsRule(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	for _, r := range []validation.Rule{rut.NumExists[User](), rut.NumExists[User]("rut_num")} {
		expect(t, ctx, r, "18.765.432-7")
		expect(t, ctx, r, john)
		expect(t, ctx, r, "invalid_rut", selectedMsg)
		expect(t, ctx, r, "53.851.562-0", selectedMsg)
		expect(t, ctx, r, "18.765.432-1", selectedMsg)
	}
	expect(t, ctx, rut.NumExists[User]().Where("name", "Michael"), "18.765.432-7", selectedMsg)
	expect(t, ctx, rut.NumExists[User]().Where("name", "John"), "18.765.432-7")
}

func TestNumUniqueRule(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	for _, r := range []validation.Rule{rut.NumUnique[User](), rut.NumUnique[User]("rut_num")} {
		expect(t, ctx, r, "53.851.562-0")
		expect(t, ctx, r, "18.765.432-7", takenMsg)
		expect(t, ctx, r, "18.765.432-1", takenMsg)
	}
	expect(t, ctx, rut.NumUnique[User]().Ignore(1), "18.765.432-7")
	expect(t, ctx, rut.NumUnique[User]().Ignore(2), "18.765.432-7", takenMsg)
}

func TestNumRulesBlacklist(t *testing.T) {
	defer rut.Reset()
	dummy := rut.FromNum(22222222)

	for blacklist, wantFail := range map[bool]bool{false: false, true: true} {
		ctx := seed(t, newApp(t, func(c *rut.Config) { c.BlacklistDummies = blacklist }))
		if err := model.Create(ctx, &User{Name: "Dummy", Rut: dummy}); err != nil {
			t.Fatal(err)
		}
		if wantFail {
			expect(t, ctx, rut.NumExists[User](), dummy, selectedMsg)
		} else {
			expect(t, ctx, rut.NumExists[User](), dummy)
		}
	}
}

func TestDatabaseRulesPanicOnUnknownColumn(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a column T does not have")
		}
	}()
	run(t, ctx, "18.765.432-7", rut.NumExists[User]("missing_num"))
}

func TestRulesWorkWithoutThePackageInstalled(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	expect(t, ctx, rut.Valid(), "14328145-0")
	expect(t, ctx, rut.Valid(), "14328145-K", invalidMsg)
	expect(t, ctx, rut.ValidStrict(), "14.328.145-0")
	expect(t, ctx, rut.ValidStrict(), "14328145-0", strictMsg)
}

func TestUniqueRuleIgnoreUsesTheKeyColumn(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	row := Legacy{Rut: john}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
	expect(t, ctx, rut.Unique[Legacy](), "18.765.432-7", takenMsg)
	expect(t, ctx, rut.Unique[Legacy]().Ignore(row), "18.765.432-7")
	expect(t, ctx, rut.Unique[Legacy]().Ignore(row.ID), "18.765.432-7")
}
