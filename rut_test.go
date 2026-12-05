package rut_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"

	"github.com/laragopher/rut"
)

func TestOfNormalizesDigitCase(t *testing.T) {
	if got := rut.Of(10, "k"); got.Num != 10 || got.Vd != "K" {
		t.Fatalf("got %+v", got)
	}
	if got := rut.Of(10, "100"); got.Vd != "100" {
		t.Fatalf("got %+v", got)
	}

	defer rut.Apply(rut.Config{Uppercase: false})()
	if got := rut.Of(10, "K"); got.Vd != "k" {
		t.Fatalf("lowercase: got %+v", got)
	}
}

func TestCategoryBoundaries(t *testing.T) {
	tests := []struct {
		name string
		is   func(rut.Rut) bool
		in   int
		out  int
	}{
		{"person", rut.Rut.IsPerson, 45999999, 46000000},
		{"investor", rut.Rut.IsInvestor, 46000000, 47000000},
		{"investment company", rut.Rut.IsInvestmentCompany, 47000000, 48000000},
		{"contingency", rut.Rut.IsContingency, 48000000, 60000000},
		{"company", rut.Rut.IsCompany, 60000000, 100000000},
		{"temporal", rut.Rut.IsTemporal, 100000000, 200000000},
		{"permanent", rut.Rut.IsPermanent, 99999999, 100000000},
	}
	for _, tt := range tests {
		if !tt.is(rut.FromNum(tt.in)) || tt.is(rut.FromNum(tt.out)) {
			t.Errorf("%s: in %d, out %d", tt.name, tt.in, tt.out)
		}
	}

	if r := rut.FromNum(rut.Max); r.IsTemporal() || r.IsPermanent() || !r.IsValid() {
		t.Errorf("Max belongs to no category but is valid: %+v", r)
	}
}

func TestValidity(t *testing.T) {
	tests := []struct {
		r    rut.Rut
		want bool
	}{
		{rut.Rut{Num: 10, Vd: "10"}, false},
		{rut.FromNum(99999), false},
		{rut.FromNum(100000), true},
		{rut.FromNum(200000000), true},
		{rut.FromNum(200000001), false},
		{rut.Rut{Num: 20490006, Vd: "k"}, true},
	}
	for _, tt := range tests {
		if got := tt.r.IsValid(); got != tt.want {
			t.Errorf("%+v: got %v", tt.r, got)
		}
	}

	if err := (rut.Rut{Num: 10, Vd: "10"}).Validate(); !errors.Is(err, rut.ErrInvalid) || err.Error() != "rut: the number is out of range or the verification digit is wrong" {
		t.Errorf("got %v", err)
	}
	if err := rut.FromNum(99637702).Validate(); err != nil {
		t.Errorf("valid: %v", err)
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"996377024", true}, {"99637702-4", true}, {"996377020", false}, {"99637702-0", false}, {"0", false}, {"1-0", false},
	}
	for _, tt := range tests {
		r, err := rut.Parse(tt.text)
		if got := err == nil && r.IsValid(); got != tt.want {
			t.Errorf("%q: got %v", tt.text, got)
		}
	}
	if !rut.Check(99637702, "4") || rut.Check(99637702, "0") {
		t.Error("Check(num, vd)")
	}
}

func TestVerificationDigit(t *testing.T) {
	tests := map[int]string{
		0: "0", 10000: "5", 99637702: "4", 18765432: "7", 99999: "7",
		53851562: "0", 20490006: "K", 50537182: "8", 14328145: "0", 19743721: "9",
	}
	for num, want := range tests {
		if got := rut.VerificationDigit(num); got != want {
			t.Errorf("%d: got %s, want %s", num, got, want)
		}
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		a, b rut.Rut
		want bool
	}{
		{rut.Of(10, "100"), rut.Of(10, "100"), true},
		{rut.Of(10, "100"), rut.Of(10, "k"), false},
		{rut.Of(53851562, "0"), mustParse(t, "53851562-0"), true},
		{rut.Of(53851562, "0"), mustParse(t, "72611521-4"), false},
		{rut.FromNum(99999), mustParse(t, "99999-7"), true},
		{rut.Rut{Num: 10, Vd: "k"}, rut.Of(10, "K"), true},
	}
	for _, tt := range tests {
		if got := tt.a.Equal(tt.b); got != tt.want {
			t.Errorf("%+v == %+v: got %v", tt.a, tt.b, got)
		}
	}
}

func TestFormat(t *testing.T) {
	r := rut.Of(53851562, "0")
	for format, want := range map[rut.Format]string{
		rut.FormatStrict: "53.851.562-0",
		rut.FormatBasic:  "53851562-0",
		rut.FormatRaw:    "538515620",
	} {
		if got := r.Format(format); got != want {
			t.Errorf("format %d: got %s, want %s", format, got, want)
		}
	}
	if got := r.String(); got != "53.851.562-0" {
		t.Errorf("String: %s", got)
	}

	for num, want := range map[int]string{0: "0-0", 10000: "10.000-5", 99637702: "99.637.702-4", 18765432: "18.765.432-7"} {
		if got := rut.FromNum(num).Format(rut.FormatStrict); got != want {
			t.Errorf("%d: got %s, want %s", num, got, want)
		}
	}
}

func TestStringUsesConfiguredFormat(t *testing.T) {
	defer rut.Apply(rut.Config{Format: rut.FormatRaw, Uppercase: true})()

	if got := rut.Of(53851562, "0").String(); got != "538515620" {
		t.Errorf("got %s", got)
	}
}

func TestJSON(t *testing.T) {
	r := rut.Of(53851562, "0")
	assertJSON := func(v any, want string) {
		t.Helper()
		got, err := json.Marshal(v)
		if err != nil || string(got) != want {
			t.Errorf("got %s %v, want %s", got, err, want)
		}
	}

	assertJSON(r, `"53.851.562-0"`)
	assertJSON(map[string]rut.Rut{"rut": r}, `{"rut":"53.851.562-0"}`)

	raw := rut.FormatRaw
	restore := rut.Apply(rut.Config{Uppercase: true, JSONFormat: &raw})
	assertJSON(rut.Of(99637702, "4"), `"996377024"`)
	if got := rut.Of(99637702, "4").String(); got != "99.637.702-4" {
		t.Errorf("String keeps its own format: %s", got)
	}
	restore()

	defer rut.Apply(rut.Config{Uppercase: true, JSON: func(r rut.Rut) any { return map[string]any{"num": r.Num, "vd": r.Vd} }})()
	assertJSON(rut.Of(11111111, "1"), `{"num":11111111,"vd":"1"}`)
}

func TestParse(t *testing.T) {
	copied := rut.FromNum(99637702)
	if got, err := rut.Parse(copied); err != nil || got != copied {
		t.Errorf("Rut: %+v %v", got, err)
	}
	if got, err := rut.Parse("996377024"); err != nil || !got.IsValid() {
		t.Errorf("string: %+v %v", got, err)
	}
	if got, err := rut.Parse(996377024); err != nil || got != rut.Of(99637702, "4") {
		t.Errorf("int: %+v %v", got, err)
	}
	if got, err := rut.Parse("20490006k"); err != nil || got.Vd != "K" {
		t.Errorf("lowercase k: %+v %v", got, err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{"1", "rut: the text needs at least 2 digits or K characters, but it had 1"},
		{"0", "rut: the text needs at least 2 digits or K characters, but it had 1"},
		{"0-MD", "rut: the text needs at least 2 digits or K characters, but it had 1"},
		{"0-", "rut: the text needs at least 2 digits or K characters, but it had 1"},
		{"invalid", "rut: the text needs at least 2 digits or K characters, but it had 0"},
		{"", "rut: the text needs at least 2 digits or K characters, but it had 0"},
		{nil, "rut: the text needs at least 2 digits or K characters, but it had 0"},
	}
	for _, tt := range tests {
		_, err := rut.Parse(tt.in)
		var empty *rut.EmptyError
		if err == nil || err.Error() != tt.want || !errors.Is(err, rut.ErrEmpty) || !errors.As(err, &empty) {
			t.Errorf("%v: got %v", tt.in, err)
		}
	}
}

func TestSplit(t *testing.T) {
	tests := []struct {
		in  string
		num int
		vd  string
	}{
		{"996377024", 99637702, "4"},
		{"!4!@&8250863*-4!", 48250863, "4"},
		{"1974WD!37ASDASD219.", 19743721, "9"},
		{"65.00!!!390XXXX2", 6500390, "2"},
		{"20490006k", 20490006, "k"}, // the digit keeps its case until Of normalizes it
		{"12K34", 12, "4"},           // a K in the body truncates the number, like a lax cast
		{"K1", 0, "1"},
	}
	for _, tt := range tests {
		num, vd, err := rut.Split(tt.in)
		if err != nil || num != tt.num || vd != tt.vd {
			t.Errorf("%q: got %d %q %v", tt.in, num, vd, err)
		}
	}
	if _, _, err := rut.Split("0"); err == nil || err.Error() != "rut: the text needs at least 2 digits or K characters, but it had 1" {
		t.Errorf("got %v", err)
	}
}

func TestParseAll(t *testing.T) {
	got, err := rut.ParseAll([]any{"996377024", rut.Of(63763609, "K"), "!4!@&8250863*-4!"})
	if err != nil || len(got) != 3 || got[0].Num != 99637702 || got[1].Vd != "K" || got[2].Num != 48250863 {
		t.Fatalf("got %+v %v", got, err)
	}

	_, err = rut.ParseAll([]string{"996377024", "invalid"})
	var empty *rut.EmptyError
	if !errors.As(err, &empty) || empty.Given != 0 {
		t.Errorf("got %v", err)
	}
}

func TestUnmarshalText(t *testing.T) {
	var r rut.Rut
	if err := r.UnmarshalText([]byte("53.851.562-0")); err != nil || r != rut.Of(53851562, "0") {
		t.Errorf("got %+v %v", r, err)
	}
	if err := r.UnmarshalText([]byte("zz")); !errors.Is(err, rut.ErrEmpty) {
		t.Errorf("got %v", err)
	}

	var decoded struct{ Rut rut.Rut }
	if err := json.Unmarshal([]byte(`{"Rut":"14328145-0"}`), &decoded); err != nil || decoded.Rut.Num != 14328145 {
		t.Errorf("json: %+v %v", decoded, err)
	}
}

func TestNullRut(t *testing.T) {
	var none rut.NullRut
	if _, ok := none.Rut(); ok {
		t.Error("zero NullRut holds a RUT")
	}
	if got, _ := json.Marshal(none); string(got) != "null" {
		t.Errorf("got %s", got)
	}

	lower := "k"
	num := 20490006
	if r, _ := (rut.NullRut{Num: &num, Vd: &lower}).Rut(); r.Vd != "K" {
		t.Errorf("digit not normalized: %+v", r)
	}

	some := rut.NewNullRut(rut.Of(53851562, "0"))
	if r, ok := some.Rut(); !ok || r.Num != 53851562 {
		t.Errorf("got %+v %v", r, ok)
	}
	if got, _ := json.Marshal(some); string(got) != `"53.851.562-0"` {
		t.Errorf("got %s", got)
	}
}

func mustParse(t *testing.T, v any) rut.Rut {
	t.Helper()
	r, err := rut.Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	return r
}

// A Valuer or Scanner would make Rut a single column and break db:"rut,embed".
func TestRutIsNotASingleColumn(t *testing.T) {
	var r any = &rut.Rut{}
	if _, ok := r.(driver.Valuer); ok {
		t.Error("Rut implements driver.Valuer")
	}
	if _, ok := r.(sql.Scanner); ok {
		t.Error("Rut implements sql.Scanner")
	}
}

func TestNullRutUnmarshalText(t *testing.T) {
	n := rut.NewNullRut(rut.FromNum(14328145))
	if err := n.UnmarshalText(nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := n.Rut(); ok {
		t.Error("empty input should be NULL")
	}

	if err := n.UnmarshalText([]byte("20.490.006-k")); err != nil {
		t.Fatal(err)
	}
	if r, ok := n.Rut(); !ok || r != rut.Of(20490006, "K") {
		t.Errorf("got %+v %v", r, ok)
	}
	if err := n.UnmarshalText([]byte("zz")); !errors.Is(err, rut.ErrEmpty) {
		t.Errorf("got %v", err)
	}
}

func TestParseNumbers(t *testing.T) {
	want := rut.Of(99637702, "4")
	for _, v := range []any{float64(996377024), int64(996377024), uint(996377024), "996377024"} {
		if got, err := rut.Parse(v); err != nil || got != want {
			t.Errorf("%T: got %+v %v", v, got, err)
		}
	}
}
