package rut_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/laragopher/rut"
)

const col = "rut_num"

func insert(t *testing.T, ctx context.Context, nums ...int) {
	t.Helper()
	for _, num := range nums {
		if err := model.Create(ctx, &User{Name: "n", Rut: rut.FromNum(num)}); err != nil {
			t.Fatal(err)
		}
	}
}

// names returns the sorted names of the users in q.
func names(t *testing.T, ctx context.Context, q *model.Builder[User]) []string {
	t.Helper()
	users, err := q.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range users {
		got = append(got, u.Name)
	}
	slices.Sort(got)

	return got
}

func equal(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWhereRut(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))
	q := model.Query[User]

	equal(t, names(t, ctx, rut.WhereRut(q(), col, carmen)), "Carmen")
	equal(t, names(t, ctx, rut.WhereRut(q(), col, rut.FromNum(53851562))))
	equal(t, names(t, ctx, rut.WhereRutNot(q(), col, carmen)), "John", "Michael")
	equal(t, names(t, ctx, rut.OrWhereRut(q().WhereEq("name", "John"), col, carmen)), "John", "Carmen")
	equal(t, names(t, ctx, rut.OrWhereRutNot(q().WhereEq("name", "John"), col, carmen)), "John", "Michael")
}

func TestWhereRutIn(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))
	q := model.Query[User]
	unknown := rut.FromNum(53851562)

	equal(t, names(t, ctx, rut.WhereRutIn(q(), col, []rut.Rut{unknown, carmen})), "Carmen")
	equal(t, names(t, ctx, rut.WhereRutIn(q(), col, []rut.Rut{john, carmen})), "John", "Carmen")
	equal(t, names(t, ctx, rut.WhereRutNotIn(q(), col, []rut.Rut{unknown, carmen})), "John", "Michael")
	equal(t, names(t, ctx, rut.WhereRutNotIn(q(), col, []rut.Rut{john, michael, carmen})))
	equal(t, names(t, ctx, rut.OrWhereRutIn(q().WhereEq("name", "Michael"), col, []rut.Rut{carmen})), "Michael", "Carmen")
	equal(t, names(t, ctx, rut.OrWhereRutNotIn(q().WhereEq("name", "Michael"), col, []rut.Rut{john, michael})), "Michael", "Carmen")
}

func TestWhereRutIsCategories(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		where func(*model.Builder[User]) *model.Builder[User]
		or    func(*model.Builder[User]) *model.Builder[User]
		in    int // the lowest number of the category
		out   int // the first number past it
	}{
		{"investor",
			func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsInvestor(q, col) },
			func(q *model.Builder[User]) *model.Builder[User] { return rut.OrWhereRutIsInvestor(q, col) },
			rut.InvestorBase, rut.InvestmentCompanyBase},
		{"investment company",
			func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsInvestmentCompany(q, col) },
			func(q *model.Builder[User]) *model.Builder[User] { return rut.OrWhereRutIsInvestmentCompany(q, col) },
			rut.InvestmentCompanyBase, rut.ContingencyBase},
		{"contingency",
			func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsContingency(q, col) },
			func(q *model.Builder[User]) *model.Builder[User] { return rut.OrWhereRutIsContingency(q, col) },
			rut.ContingencyBase, rut.CompanyBase},
		{"company",
			func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsCompany(q, col) },
			func(q *model.Builder[User]) *model.Builder[User] { return rut.OrWhereRutIsCompany(q, col) },
			rut.CompanyBase, rut.TemporalBase},
		{"temporal",
			func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsTemporal(q, col) },
			func(q *model.Builder[User]) *model.Builder[User] { return rut.OrWhereRutIsTemporal(q, col) },
			rut.TemporalBase, rut.Max},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := seed(t, newApp(t))

			equal(t, names(t, ctx, tt.where(model.Query[User]())))
			insert(t, ctx, tt.in-1) // the number below the category
			equal(t, names(t, ctx, tt.where(model.Query[User]())))
			insert(t, ctx, tt.in)
			equal(t, names(t, ctx, tt.where(model.Query[User]())), "n")
			insert(t, ctx, tt.out)
			equal(t, names(t, ctx, tt.where(model.Query[User]())), "n")

			equal(t, names(t, ctx, tt.or(model.Query[User]().WhereEq("name", "John"))), "John", "n")
		})
	}
}

// The PHP scope started the temporal range at the company base, matching
// companies, and left out MAX. The range is [100M, 200M).
func TestWhereRutIsTemporalRange(t *testing.T) {
	t.Parallel()
	ctx := newApp(t).Context()

	for _, num := range []int{rut.CompanyBase, rut.TemporalBase - 1, rut.TemporalBase, rut.Max - 1, rut.Max} {
		if err := model.Create(ctx, &User{Name: "n", Rut: rut.FromNum(num)}); err != nil {
			t.Fatal(err)
		}
	}
	users, err := rut.WhereRutIsTemporal(model.Query[User](), col).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, u := range users {
		got = append(got, u.Rut.Num)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{rut.TemporalBase, rut.Max - 1}) {
		t.Errorf("got %v", got)
	}
}

func TestWhereRutIsPerson(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))
	person := func(q *model.Builder[User]) *model.Builder[User] { return rut.WhereRutIsPerson(q, col) }

	equal(t, names(t, ctx, person(model.Query[User]())), "John", "Michael", "Carmen")
	insert(t, ctx, rut.InvestorBase-1)
	if got := names(t, ctx, person(model.Query[User]())); len(got) != 4 {
		t.Errorf("got %v", got)
	}
	insert(t, ctx, rut.InvestorBase)
	if got := names(t, ctx, person(model.Query[User]())); len(got) != 4 {
		t.Errorf("got %v", got)
	}

	insert(t, ctx, rut.CompanyBase)
	equal(t, names(t, ctx, rut.OrWhereRutIsPerson(model.Query[User]().WhereEq("name", "n"), col)), "John", "Michael", "Carmen", "n", "n", "n")
}

func TestWhereRutLike(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))
	q := model.Query[User]

	equal(t, names(t, ctx, rut.WhereRutLike(q(), col, "745161")))
	insert(t, ctx, 27451610)
	equal(t, names(t, ctx, rut.WhereRutLike(q(), col, "745161")), "n")
	equal(t, names(t, ctx, rut.OrWhereRutLike(q().WhereEq("name", "John"), col, "745161")), "John", "n")
	equal(t, names(t, ctx, rut.WhereRutNotLike(q(), col, "745161")), "John", "Michael", "Carmen")
	equal(t, names(t, ctx, rut.OrWhereRutNotLike(q().WhereEq("name", "John"), col, "745161")), "John", "Michael", "Carmen")
}

func TestScopesWorkOnDBQuery(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	for name, q := range map[string]*db.Query{
		"WhereRut":         rut.WhereRut(db.Table("users"), col, carmen),
		"WhereRutIn":       rut.WhereRutIn(db.Table("users"), col, []rut.Rut{carmen}),
		"WhereRutNotIn":    rut.WhereRutNotIn(db.Table("users"), col, []rut.Rut{john, michael}),
		"WhereRutLike":     rut.WhereRutLike(db.Table("users"), col, "490006"),
		"WhereRutIsPerson": rut.WhereRutIsPerson(db.Table("users"), col).WhereEq(col, carmen.Num),
		"Or":               rut.OrWhereRutIn(db.Table("users").WhereEq(col, carmen.Num), col, []rut.Rut{carmen}),
	} {
		if n, err := q.Count(ctx); err != nil || n != 1 {
			t.Errorf("%s: count %d, err %v", name, n, err)
		}
	}
	if n, err := rut.WhereRutIsCompany(db.Table("users"), col).Count(ctx); err != nil || n != 0 {
		t.Errorf("IsCompany: count %d, err %v", n, err)
	}
}

func TestFind(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	u, err := rut.Find[User](ctx, col, carmen)
	if err != nil || u.Name != "Carmen" {
		t.Errorf("got %+v %v", u, err)
	}
	if _, err := rut.Find[User](ctx, col, rut.FromNum(53851562)); !db.IsNotFound(err) {
		t.Errorf("got %v", err)
	}
}

func TestFindMany(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	users, err := rut.FindMany[User](ctx, col, []rut.Rut{john, carmen, rut.FromNum(53851562)})
	if err != nil || len(users) != 2 {
		t.Errorf("got %v %v", users, err)
	}
}

func TestFindManyOrFail(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	users, err := rut.FindManyOrFail[User](ctx, col, []rut.Rut{john, carmen})
	if err != nil || len(users) != 2 {
		t.Errorf("got %v %v", users, err)
	}

	_, err = rut.FindManyOrFail[User](ctx, col, []rut.Rut{john, rut.FromNum(53851562)})
	if !db.IsNotFound(err) {
		t.Errorf("missing: got %v", err)
	}
}

// The PHP method compared the result with the count of the raw inputs, so
// the same RUT written in several ways was reported as missing.
func TestFindManyOrFailCountsUniqueNumbers(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))

	same, err := rut.ParseAll([]string{"20490006K", "20.490.006-K", "20490006-k", "18765432-7"})
	if err != nil {
		t.Fatal(err)
	}
	users, err := rut.FindManyOrFail[User](ctx, col, same)
	if err != nil || len(users) != 2 {
		t.Errorf("got %v %v", users, err)
	}

	same = append(same, rut.FromNum(53851562))
	if _, err := rut.FindManyOrFail[User](ctx, col, same); !db.IsNotFound(err) {
		t.Errorf("a missing number still fails: %v", err)
	}
}

// Two rows for one number must not make the lookup report a missing one.
func TestFindManyOrFailToleratesDuplicateRows(t *testing.T) {
	t.Parallel()
	ctx := seed(t, newApp(t))
	insert(t, ctx, john.Num)

	users, err := rut.FindManyOrFail[User](ctx, col, []rut.Rut{john, carmen})
	if err != nil || len(users) != 3 {
		t.Errorf("got %v %v", users, err)
	}
}
