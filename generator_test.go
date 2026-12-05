package rut_test

import (
	"errors"
	"testing"

	"github.com/laragopher/rut"
)

func TestGeneratorIsImmutable(t *testing.T) {
	g := rut.NewGenerator()
	changed := g.Unique(true).AsPeople()

	for _, r := range mustMake(t, g, 200) {
		if r.Num > rut.Max || r.Num < rut.Min {
			t.Fatalf("original generator changed: %+v", r)
		}
	}
	if changed == g {
		t.Error("setters should return a different value")
	}
}

func TestGeneratorRanges(t *testing.T) {
	tests := []struct {
		name   string
		g      rut.Generator
		lo, hi int // inclusive
	}{
		{"people", rut.NewGenerator().AsPeople(), 100000, 45999999},
		{"investors", rut.NewGenerator().AsInvestors(), 46000000, 46999999},
		{"investment companies", rut.NewGenerator().AsInvestmentCompanies(), 47000000, 47999999},
		{"contingency", rut.NewGenerator().AsContingency(), 48000000, 59999999},
		{"companies", rut.NewGenerator().AsCompanies(), 60000000, 99999999},
		{"temporal", rut.NewGenerator().AsTemporal(), 100000000, 200000000},
		{"definitive", rut.NewGenerator().AsDefinitive(), 100000, 99999999},
		{"anything", rut.NewGenerator().AsPeople().AsAnything(), 100000, 200000000},
	}
	for _, tt := range tests {
		for _, r := range mustMake(t, tt.g, 300) {
			if r.Num < tt.lo || r.Num > tt.hi || !r.IsValid() {
				t.Fatalf("%s: %+v outside [%d, %d] or invalid", tt.name, r, tt.lo, tt.hi)
			}
		}
	}
}

func TestGeneratorMake(t *testing.T) {
	g := rut.NewGenerator()
	if got := g.MakeOne(); !got.IsValid() {
		t.Errorf("MakeOne: %+v", got)
	}
	if got := mustMake(t, g, 15); len(got) != 15 {
		t.Errorf("got %d", len(got))
	}
	for _, n := range []int{0, -2} {
		if got := mustMake(t, g, n); len(got) != 0 {
			t.Errorf("Make(%d) returned %d", n, len(got))
		}
	}
	if got := g.Between(10000, 10000).MakeOne(); got.Num != 10000 {
		t.Errorf("got %+v", got)
	}
}

func TestGeneratorNonUniqueHasNoLimit(t *testing.T) {
	g := rut.NewGenerator().Between(10000, 10010)
	for _, n := range []int{9, 10, 11, 12, 50} {
		if got := mustMake(t, g, n); len(got) != n {
			t.Errorf("Make(%d) returned %d", n, len(got))
		}
	}
	if got := mustMake(t, rut.NewGenerator().Between(10000, 10000), 5); len(got) != 5 {
		t.Errorf("single number: %d", len(got))
	}
}

func TestGeneratorUniqueCapacity(t *testing.T) {
	g := rut.NewGenerator().Unique(true).Between(10000, 10010) // 11 numbers

	for _, n := range []int{10, 11} {
		got := mustMake(t, g, n)
		seen := map[int]bool{}
		for _, r := range got {
			if seen[r.Num] {
				t.Fatalf("Make(%d) repeated %d", n, r.Num)
			}
			seen[r.Num] = true
		}
		if len(got) != n {
			t.Errorf("Make(%d) returned %d", n, len(got))
		}
	}

	_, err := g.Make(12)
	var capacity *rut.CapacityError
	if !errors.Is(err, rut.ErrCapacity) || !errors.As(err, &capacity) ||
		err.Error() != "rut: the generator was asked for 12 unique RUTs, but its range holds 11" {
		t.Errorf("got %v", err)
	}
}

// A single-number range used to loop forever when asked for two unique RUTs.
func TestGeneratorUniqueSingleNumber(t *testing.T) {
	g := rut.NewGenerator().Unique(true).Between(10000, 10000)

	if got := mustMake(t, g, 1); len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
	if _, err := g.Make(2); err == nil || err.Error() != "rut: the generator was asked for 2 unique RUTs, but its range holds 1" {
		t.Errorf("got %v", err)
	}
}

func mustMake(t *testing.T, g rut.Generator, n int) []rut.Rut {
	t.Helper()
	ruts, err := g.Make(n)
	if err != nil {
		t.Fatal(err)
	}

	return ruts
}
