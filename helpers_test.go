package rut_test

import (
	"context"
	"maps"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/laragopher/rut"
)

// User has a mandatory RUT stored in rut_num and rut_vd.
type User struct {
	model.Model

	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Rut  rut.Rut `json:"rut" db:"rut,embed"`
}

// Contact has a RUT in the nullable columns alt_num and alt_vd.
type Contact struct {
	model.Model

	ID  int64       `json:"id"`
	Alt rut.NullRut `json:"alt" db:"alt,embed"`
}

// Legacy has a key column that is not "id".
type Legacy struct {
	model.Model

	ID  int64   `json:"id" db:"legacy_id"`
	Rut rut.Rut `json:"rut" db:"rut,embed"`
}

func (Legacy) TableName() string { return "legacies" }

// Seeded users: the first two are people, the third has a K digit.
var (
	john    = rut.FromNum(18765432)
	michael = rut.FromNum(14328145)
	carmen  = rut.FromNum(20490006)
)

var migrations = []db.Migration{{
	Name: "2026_01_01_000000_create_test_tables",
	Run: func(ctx context.Context) error {
		if err := schema.Create(ctx, "users", func(t *schema.Blueprint) {
			t.ID()
			t.String("name")
			rut.Columns(t, "rut").Index()
		}); err != nil {
			return err
		}

		if err := schema.Create(ctx, "legacies", func(t *schema.Blueprint) {
			t.Increments("legacy_id")
			rut.Columns(t, "rut")
		}); err != nil {
			return err
		}

		return schema.Create(ctx, "contacts", func(t *schema.Blueprint) {
			t.ID()
			rut.NullableColumns(t, "alt")
		})
	},
}}

// Form binds an optional RUT through a pointer.
type Form struct {
	Rut rut.Rut  `json:"rut"`
	Opt *rut.Rut `json:"opt"`
}

func newApp(t testing.TB, configure ...func(*rut.Config)) *laraveltest.Client {
	t.Helper()

	return newAppEnv(t, nil, configure...)
}

func newAppEnv(t testing.TB, env map[string]string, configure ...func(*rut.Config)) *laraveltest.Client {
	t.Helper()
	env = maps.Clone(env)
	if env == nil {
		env = map[string]string{}
	}
	env["DATABASE_URL"] = "sqlite::memory:"

	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Packages:   []laravel.Package{rut.New(configure...)},
		Migrations: migrations,
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			// User is the form and the model: Rut is bound from input, then stored.
			route.Post("/users", func(r *web.Request) *web.Response {
				var u User
				if err := r.ValidateInto(&u, rule.Field(&u.Rut, rut.Valid())); err != nil {
					return web.Fail(err)
				}
				if err := model.Create(r, &u); err != nil {
					return web.Fail(err)
				}

				return web.JSON(u)
			})
			route.Post("/forms", func(r *web.Request) *web.Response {
				var f Form
				if err := r.ValidateInto(&f, rule.Field(&f.Rut, rut.Valid()), rule.Field(&f.Opt, rut.Valid())); err != nil {
					return web.Fail(err)
				}

				return web.JSON(f)
			})
		}},
	}, laraveltest.Env(env), laraveltest.RefreshDatabase)
}

// seed inserts the three users and returns the context to query with.
func seed(t testing.TB, c *laraveltest.Client) context.Context {
	t.Helper()

	ctx := c.Context()
	for _, u := range []User{{Name: "John", Rut: john}, {Name: "Michael", Rut: michael}, {Name: "Carmen", Rut: carmen}} {
		if err := model.Create(ctx, &u); err != nil {
			t.Fatal(err)
		}
	}

	return ctx
}
