package rut

import "math/rand/v2"

// Generator makes random valid RUTs. It is an immutable value: every setter
// returns a changed copy.
type Generator struct {
	min, max int
	unique   bool
}

// NewGenerator returns a Generator for any RUT, from [Min] to [Max].
func NewGenerator() Generator {
	return Generator{min: Min, max: Max}
}

// Unique makes [Generator.Make] return no repeated number. It is off by default.
func (g Generator) Unique(unique bool) Generator {
	g.unique = unique

	return g
}

// Between sets the inclusive range of numbers.
func (g Generator) Between(min, max int) Generator {
	g.min, g.max = min, max

	return g
}

// AsPeople limits the range to natural persons.
func (g Generator) AsPeople() Generator { return g.Between(Min, InvestorBase-1) }

// AsInvestors limits the range to foreign investors.
func (g Generator) AsInvestors() Generator { return g.Between(InvestorBase, InvestmentCompanyBase-1) }

// AsInvestmentCompanies limits the range to investment companies.
func (g Generator) AsInvestmentCompanies() Generator {
	return g.Between(InvestmentCompanyBase, ContingencyBase-1)
}

// AsContingency limits the range to contingency numbers.
func (g Generator) AsContingency() Generator { return g.Between(ContingencyBase, CompanyBase-1) }

// AsCompanies limits the range to companies.
func (g Generator) AsCompanies() Generator { return g.Between(CompanyBase, TemporalBase-1) }

// AsTemporal limits the range to temporal numbers, up to [Max] inclusive.
func (g Generator) AsTemporal() Generator { return g.Between(TemporalBase, Max) }

// AsDefinitive limits the range to every permanent number.
func (g Generator) AsDefinitive() Generator { return g.Between(Min, TemporalBase-1) }

// AsAnything sets the range back to every number from [Min] to [Max].
func (g Generator) AsAnything() Generator { return g.Between(Min, Max) }

// MakeOne returns one RUT.
func (g Generator) MakeOne() Rut {
	ruts, _ := g.Make(1) // one RUT always fits the range

	return ruts[0]
}

// Make returns n RUTs, none when n is not positive. When unique, it returns a
// [*CapacityError] if n is more than the numbers in the range.
func (g Generator) Make(n int) ([]Rut, error) {
	lo := max(0, g.min)
	hi := max(lo, g.max)
	if possible := hi - lo + 1; g.unique && n > possible {
		return nil, &CapacityError{Iterations: n, Possible: possible}
	}

	ruts := make([]Rut, 0, max(n, 0))
	seen := make(map[int]struct{})
	for len(ruts) < n {
		num := lo + rand.IntN(hi-lo+1)
		if _, dup := seen[num]; g.unique && dup {
			continue
		}
		if g.unique {
			seen[num] = struct{}{}
		}
		ruts = append(ruts, FromNum(num))
	}

	return ruts, nil
}
