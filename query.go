package rut

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// builder is the method set shared by *model.Builder[T] and *db.Query. Each
// method returns the builder's own type, so the helpers below work on both and
// return what they were given.
type builder[B any] interface {
	Where(column, operator string, value any) B
	OrWhere(column, operator string, value any) B
	WhereIn(column string, values any) B
	WhereNotIn(column string, values any) B
	WhereGroup(group func(B) B) B
	OrWhereGroup(group func(B) B) B
	WhereLike(column, pattern string, caseSensitive bool) B
	OrWhereLike(column, pattern string, caseSensitive bool) B
	WhereNotLike(column, pattern string, caseSensitive bool) B
	OrWhereNotLike(column, pattern string, caseSensitive bool) B
}

// The helpers below take the name of the integer column that holds the RUT
// number, like "rut_num". They compare the number only, never the digit. With
// a *db.Query, pass the column qualified when joining tables.

// WhereRut keeps rows with the RUT number.
func WhereRut[B builder[B]](q B, column string, r Rut) B { return q.Where(column, "=", r.Num) }

// OrWhereRut is [WhereRut] joined with OR.
func OrWhereRut[B builder[B]](q B, column string, r Rut) B { return q.OrWhere(column, "=", r.Num) }

// WhereRutNot keeps rows without the RUT number.
func WhereRutNot[B builder[B]](q B, column string, r Rut) B { return q.Where(column, "<>", r.Num) }

// OrWhereRutNot is [WhereRutNot] joined with OR.
func OrWhereRutNot[B builder[B]](q B, column string, r Rut) B { return q.OrWhere(column, "<>", r.Num) }

// WhereRutIn keeps rows with any of the RUT numbers.
func WhereRutIn[B builder[B]](q B, column string, ruts []Rut) B {
	return q.WhereIn(column, nums(ruts))
}

// OrWhereRutIn is [WhereRutIn] joined with OR.
func OrWhereRutIn[B builder[B]](q B, column string, ruts []Rut) B {
	return q.OrWhereGroup(func(g B) B { return g.WhereIn(column, nums(ruts)) })
}

// WhereRutNotIn keeps rows without any of the RUT numbers.
func WhereRutNotIn[B builder[B]](q B, column string, ruts []Rut) B {
	return q.WhereNotIn(column, nums(ruts))
}

// OrWhereRutNotIn is [WhereRutNotIn] joined with OR.
func OrWhereRutNotIn[B builder[B]](q B, column string, ruts []Rut) B {
	return q.OrWhereGroup(func(g B) B { return g.WhereNotIn(column, nums(ruts)) })
}

// WhereRutIsPerson keeps rows with the number of a person.
func WhereRutIsPerson[B builder[B]](q B, column string) B { return q.Where(column, "<", InvestorBase) }

// OrWhereRutIsPerson is [WhereRutIsPerson] joined with OR.
func OrWhereRutIsPerson[B builder[B]](q B, column string) B {
	return q.OrWhere(column, "<", InvestorBase)
}

// WhereRutIsInvestor keeps rows with the number of an investor.
func WhereRutIsInvestor[B builder[B]](q B, column string) B {
	return q.WhereGroup(between[B](column, InvestorBase, InvestmentCompanyBase))
}

// OrWhereRutIsInvestor is [WhereRutIsInvestor] joined with OR.
func OrWhereRutIsInvestor[B builder[B]](q B, column string) B {
	return q.OrWhereGroup(between[B](column, InvestorBase, InvestmentCompanyBase))
}

// WhereRutIsInvestmentCompany keeps rows with the number of an investment company.
func WhereRutIsInvestmentCompany[B builder[B]](q B, column string) B {
	return q.WhereGroup(between[B](column, InvestmentCompanyBase, ContingencyBase))
}

// OrWhereRutIsInvestmentCompany is [WhereRutIsInvestmentCompany] joined with OR.
func OrWhereRutIsInvestmentCompany[B builder[B]](q B, column string) B {
	return q.OrWhereGroup(between[B](column, InvestmentCompanyBase, ContingencyBase))
}

// WhereRutIsContingency keeps rows with a contingency number.
func WhereRutIsContingency[B builder[B]](q B, column string) B {
	return q.WhereGroup(between[B](column, ContingencyBase, CompanyBase))
}

// OrWhereRutIsContingency is [WhereRutIsContingency] joined with OR.
func OrWhereRutIsContingency[B builder[B]](q B, column string) B {
	return q.OrWhereGroup(between[B](column, ContingencyBase, CompanyBase))
}

// WhereRutIsCompany keeps rows with the number of a company.
func WhereRutIsCompany[B builder[B]](q B, column string) B {
	return q.WhereGroup(between[B](column, CompanyBase, TemporalBase))
}

// OrWhereRutIsCompany is [WhereRutIsCompany] joined with OR.
func OrWhereRutIsCompany[B builder[B]](q B, column string) B {
	return q.OrWhereGroup(between[B](column, CompanyBase, TemporalBase))
}

// WhereRutIsTemporal keeps rows with a temporal number, from [TemporalBase]
// up to but not including [Max].
func WhereRutIsTemporal[B builder[B]](q B, column string) B {
	return q.WhereGroup(between[B](column, TemporalBase, Max))
}

// OrWhereRutIsTemporal is [WhereRutIsTemporal] joined with OR.
func OrWhereRutIsTemporal[B builder[B]](q B, column string) B {
	return q.OrWhereGroup(between[B](column, TemporalBase, Max))
}

// WhereRutLike keeps rows whose number contains the digits of search. The LIKE
// wildcards in search are not escaped.
func WhereRutLike[B builder[B]](q B, column, search string) B {
	return q.WhereLike(column, "%"+search+"%", false)
}

// OrWhereRutLike is [WhereRutLike] joined with OR.
func OrWhereRutLike[B builder[B]](q B, column, search string) B {
	return q.OrWhereLike(column, "%"+search+"%", false)
}

// WhereRutNotLike keeps rows whose number does not contain the digits of search.
func WhereRutNotLike[B builder[B]](q B, column, search string) B {
	return q.WhereNotLike(column, "%"+search+"%", false)
}

// OrWhereRutNotLike is [WhereRutNotLike] joined with OR.
func OrWhereRutNotLike[B builder[B]](q B, column, search string) B {
	return q.OrWhereNotLike(column, "%"+search+"%", false)
}

// Find returns the first T with the RUT number in column. A missing row is a
// [*db.NotFoundError], which [db.IsNotFound] detects.
func Find[T any](ctx context.Context, column string, r Rut) (T, error) {
	return WhereRut(model.Query[T](), column, r).First(ctx)
}

// FindMany returns every T with any of the RUT numbers in column.
func FindMany[T any](ctx context.Context, column string, ruts []Rut) ([]T, error) {
	return WhereRutIn(model.Query[T](), column, ruts).Get(ctx)
}

// FindManyOrFail is like [FindMany] but returns a [*db.NotFoundError] when a
// RUT number has no row. Repeated numbers count once, however they were written.
func FindManyOrFail[T any](ctx context.Context, column string, ruts []Rut) ([]T, error) {
	found, err := FindMany[T](ctx, column, ruts)
	if err != nil {
		return nil, err
	}
	if want := len(slices.Compact(slices.Sorted(slices.Values(nums(ruts))))); len(found) < want {
		return nil, fmt.Errorf("rut: found %d of %d RUTs: %w", len(found), want, &db.NotFoundError{})
	}

	return found, nil
}

// between is the group of a number from lo, inclusive, up to hi, exclusive.
func between[B builder[B]](column string, lo, hi int) func(B) B {
	return func(g B) B { return g.Where(column, ">=", lo).Where(column, "<", hi) }
}

func nums(ruts []Rut) []int {
	nums := make([]int, len(ruts))
	for i, r := range ruts {
		nums[i] = r.Num
	}

	return nums
}
