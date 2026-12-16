# Rut

[![Tests](https://github.com/Laragopher/rut/actions/workflows/tests.yml/badge.svg?branch=0.x)](https://github.com/Laragopher/rut/actions/workflows/tests.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/laragopher/rut.svg)](https://pkg.go.dev/github.com/laragopher/rut)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Laragopher/rut)](go.mod)
[![License](https://img.shields.io/github/license/Laragopher/rut)](LICENSE.md)

Tools to parse, validate and generate Chilean RUT in Laravel Go.

```go
import "github.com/laragopher/rut"

r, err := rut.Parse("18.765.432-7")
if err != nil {
	return err
}

if r.IsValid() {
	fmt.Println("Your RUT is valid!")
}
```

## Keep this package free

[![](https://raw.githubusercontent.com/Laragear/Rut/HEAD/.github/assets/support.png)](https://github.com/sponsors/DarkGhostHunter)

Your support allows me to keep this package free, up-to-date and maintainable. Alternatively, you can **spread the word on social media**.

## Requirements

* Go 1.27 or later
* Laravel Go (`go.laravel.com`) v0.4.0

## Installation

Fire up Go and require it into your project:

```shell
go get github.com/laragopher/rut
```

Then list the package in your application options:

```go
import (
	laravel "go.laravel.com"

	"github.com/laragopher/rut"
)

app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{rut.New()},
})
```

The package works without registering it, using its defaults. Register it to apply the [configuration](#configuration).

## Creating a RUT

To create a RUT from an already **valid** source, use `Of()` with the base number and verification digit separately. It writes the digit in the case set by the `Uppercase` setting:

```go
r := rut.Of(5_138_171, "8")
```

If you only have the number, `FromNum()` computes the module-11 verification digit automatically:

```go
r := rut.FromNum(5_138_171) // 5.138.171-8
```

Otherwise, use `Parse()` to create a `Rut` from a string, an `int` or another `Rut`. It drops every character outside `[0-9kK]`, and returns a `*rut.EmptyError` when fewer than 2 valid characters remain. It does not check the verification digit.

```go
r, err := rut.Parse("5.138.171-8")
if errors.Is(err, rut.ErrEmpty) {
	// ...
}

ruts, err := rut.ParseAll([]string{"5.138.171-8", "18.765.432-7"})

num, vd, err := rut.Split("5.138.171-8")  // 5138171, "8"
digit := rut.VerificationDigit(5_138_171) // "8"
```

## RUT Types

Officially, there are six types of RUT. To differentiate between them, use the `Is*()` methods on `Rut`:

| RUT Type                 | From          | To            | Type Check              |
|--------------------------|---------------|---------------|-------------------------|
| Person                   | `100.000`     | `45.999.999`  | `IsPerson()`            |
| Foreign Investor Person  | `46.000.000`  | `46.999.999`  | `IsInvestor()`          |
| Foreign Investor Company | `47.000.000`  | `47.999.999`  | `IsInvestmentCompany()` |
| Contingency              | `48.000.000`  | `59.999.999`  | `IsContingency()`       |
| Company                  | `60.000.000`  | `99.999.999`  | `IsCompany()`           |
| Temporal                 | `100.000.000` | `200.000.000` | `IsTemporal()`          |

Additionally, `IsPermanent()` returns `true` when the RUT number is below `100_000_000` (`rut.TemporalBase`):

```go
r, _ := rut.Parse("76.482.465-2")

r.IsPermanent() // true
r.IsTemporal()  // false
```

> [!IMPORTANT]
>
> This package considers a RUT valid when its number is between `100_000` (`rut.Min`) and `200_000_000` (`rut.Max`), inclusive. Most (if not all) people using `99_999` or lower RUT numbers are deceased. The `Max` number itself is valid, but it belongs to no category.

## Generating RUTs

The package provides `Generator`, an immutable builder for creating random, mathematically valid RUTs. Every setter returns a copy.

`NewGenerator()` makes RUTs over `rut.Min` to `rut.Max`. Call `Make(n)` to get `n` RUTs, or `MakeOne()` to get a single `Rut` directly:

```go
ruts, err := rut.NewGenerator().Make(10)
one := rut.NewGenerator().MakeOne()
```

Use the `As*()` methods to restrict generation to a specific RUT category, or `Between(min, max)` for a custom inclusive range:

```go
people, err := rut.NewGenerator().AsPeople().Make(10)
companies, err := rut.NewGenerator().AsCompanies().Make(10)
temporal := rut.NewGenerator().AsTemporal().MakeOne()
custom, err := rut.NewGenerator().Between(10_000_000, 30_000_000).Make(50)
```

Available category builders: `AsPeople()`, `AsInvestors()`, `AsInvestmentCompanies()`, `AsContingency()`, `AsCompanies()`, `AsTemporal()`, `AsDefinitive()`, and `AsAnything()`.

To prevent duplicates when generating many RUTs, call `Unique(true)`. If you ask for more RUTs than the range holds, `Make()` returns a `*rut.CapacityError`, which matches `rut.ErrCapacity`:

```go
ruts, err := rut.NewGenerator().Unique(true).AsCompanies().Make(100)

var capacity *rut.CapacityError
if errors.As(err, &capacity) {
	fmt.Println(capacity.Iterations, capacity.Possible)
}
```

A generator that is not unique has no limit.

## Serialization

By default, `Rut` formats into text using the _strict_ format, which includes dot thousands separators and a hyphen before the verification digit:

```go
r, _ := rut.Parse("51381718")

r.String() // "5.138.171-8"
```

There are three formats available to transform a RUT into a string: `FormatStrict`, `FormatBasic`, and `FormatRaw`.

| Formatting     | Example       | Description                                           |
|----------------|---------------|-------------------------------------------------------|
| `FormatStrict` | `5.138.171-8` | Default option. Dot thousands separators and a hyphen. |
| `FormatBasic`  | `5138171-8`   | No thousands separator, only the hyphen.              |
| `FormatRaw`    | `51381718`    | No thousands separator or hyphen.                     |

Pass the format to `Format()` to write a RUT in a specific style, or call `String()` for the configured default:

```go
r, _ := rut.Parse("5.138.171-8")

r.String()                // "5.138.171-8"
r.Format(rut.FormatBasic) // "5138171-8"
r.Format(rut.FormatRaw)   // "51381718"
```

`Rut` implements `MarshalJSON` and `UnmarshalText`. It writes a plain JSON string, using `Config.JSONFormat` or `Config.JSON` when set, and falls back to `Config.Format`. It reads any text the same way `Parse()` does:

```go
b, _ := json.Marshal(rut.FromNum(18_765_432))

string(b) // `"18.765.432-7"`
```

> [!TIP]
>
> You can change the global format [in the configuration](#configuration).

## Validating a RUT

Use the included [Validation rules](#validation-rules) to validate RUTs in request inputs.

Outside of HTTP validation, check a `Rut` manually with `IsValid()`:

```go
r, _ := rut.Parse("5.138.171-8")

if r.IsValid() {
	fmt.Println("The RUT is valid!")
}
```

Calling `Validate()` returns `nil` when valid or `rut.ErrInvalid` otherwise:

```go
r, _ := rut.Parse("5.138.171-K")

err := r.Validate() // rut.ErrInvalid
```

You can also check a number and a verification digit directly with `rut.Check()`, without constructing a `Rut`, and compare two RUTs with `Equal()`, which ignores the digit case:

```go
rut.Check(5_138_171, "8") // true

r.Equal(rut.FromNum(5_138_171))
```

## Validation rules

All rules implement `validation.Rule` and need no registration. Attach them with `rule.Field()` when you validate a request:

```go
var u User

err := r.ValidateInto(&u, rule.Field(&u.Rut, rut.Valid()))
```

> [!IMPORTANT]
>
> Rules skip blank fields, following Laravel Go conventions. Combine them with `rule.Required` when the field is mandatory:
>
> ```go
> rule.Field(&u.Rut, rule.Required, rut.Valid())
> ```

Every rule has `.Message("The :attribute ...")` to change its message. The defaults are:

| Rule                  | Message                                                |
|-----------------------|--------------------------------------------------------|
| `Valid`               | The :attribute field must be a valid RUT.              |
| `ValidStrict`         | The :attribute field must be a properly formatted RUT. |
| `Exists`, `NumExists` | The selected :attribute is invalid.                    |
| `Unique`, `NumUnique` | The :attribute has already been taken.                 |

### `Valid` rule

Checks that the field is a valid RUT within `rut.Min` to `rut.Max`, with the right module-11 verification digit. The field may be a string, an `int`, a `Rut`, or a list of them, and every item must pass. A string drops every character outside `[0-9kK]` before checking, and dummy RUTs are rejected when the [blacklist](#dummy-ruts-blacklist) is on.

```go
rule.Field(&f.Rut, rut.Valid())
```

### `ValidStrict` rule

Works like `Valid`, but also requires the string to be written exactly as `FormatStrict` does, character for character. An `int` or a `Rut` always fails.

```go
rule.Field(&f.Rut, rut.ValidStrict())
```

`"14.328.145-0"` passes; `"143281450"` and `"1.4328.145-0"` fail with `"The :attribute field must be a properly formatted RUT."`.

### `Exists` database rule

Checks that the RUT's number and verification digit exist in the model `T`. The RUT is validated first. The column is the embed name, like `rut` for `rut_num` and `rut_vd`, and defaults to the field name.

```go
rule.Field(&f.Rut, rut.Exists[User]())
rule.Field(&f.Rut, rut.Exists[User]("rut").Where("team_id", 5))
```

`Where()` restricts the rows to those where the column equals the value, or is `NULL` when the value is `nil`.

> [!TIP]
>
> The verification digit is compared ignoring case, so a lowercase `k` stored in the database still matches.

> [!CAUTION]
>
> Like the framework's own database rules, a column the model lacks panics.

### `NumExists` database rule

Checks only the number column without comparing the verification digit, which takes advantage of an index on `rut_num`. The submitted RUT is still validated before querying. The column defaults to the field name followed by `_num`.

```go
rule.Field(&f.Rut, rut.NumExists[User]("rut_num"))
```

### `Unique` database rule

Ensures no row in the model `T` already holds the submitted RUT number and verification digit. When updating an existing record, call `Ignore()` to skip its row. It takes a `T`, a `*T` or a raw ID.

```go
rule.Field(&f.Rut, rut.Unique[User]())
rule.Field(&f.Rut, rut.Unique[User]().Ignore(user).Where("team_id", 5))
```

> [!CAUTION]
>
> Never pass user-controlled request input into `Ignore()`. Only pass a trusted, system-generated record ID or the model itself (such as the authenticated user).

### `NumUnique` database rule

Checks that no row already holds the RUT number, ignoring the verification digit column. It supports `Ignore()` and `Where()` too:

```go
rule.Field(&f.Rut, rut.NumUnique[User]())
```

### Dummy RUTs Blacklist

While developing, you may use dummy RUTs like `11.111.111-1` or `88.888.888-8`. These are mathematically valid, so you can reject them in production by setting the `RUT_BLACKLIST_DUMMIES` environment variable to `true`, or `BlacklistDummies` to `true` in the [configuration](#configuration). A value that is not a boolean stops the application from starting.

With the blacklist enabled, every rule rejects dummy RUTs before hitting the database. `rut.IsBlacklisted()` reports whether a RUT is a dummy while the blacklist is on:

```go
rut.IsBlacklisted(rut.FromNum(11_111_111)) // true when the blacklist is on
```

#### Modifying the blacklist

The default list of 23 dummy numbers is returned by `rut.DefaultDummies()`. Replace it with `Config.Dummies`, which takes the numbers and replaces the default list instead of adding to it:

```go
rut.New(func(c *rut.Config) {
	c.BlacklistDummies = true
	c.Dummies = []int{24_000_000, 11_111_111}
})
```

## Models with `embed`

`Rut` is a multi-column value. Embed it with the `db:"rut,embed"` tag, and it maps to the `rut_num` and `rut_vd` columns.

### Migration columns

In PHP, Laragear Rut adds Blueprint macros (`$table->rut()`). In Go, call `rut.Columns()` or `rut.NullableColumns()` inside your schema closure. Each creates `{prefix}_num` (`INT UNSIGNED`) and `{prefix}_vd` (`CHAR(1)`), and returns the number column so you can chain an index on it:

```go
func(t *schema.Blueprint) {
	t.ID()
	t.String("name")
	rut.Columns(t, "rut").Index()  // `rut_num` and `rut_vd`
	rut.NullableColumns(t, "alt")  // nullable `alt_num` and `alt_vd`
}
```

> [!NOTE]
>
> `Unsigned()` only applies on MySQL and MariaDB. SQLite and PostgreSQL ignore it, and a signed `INT` holds 200,000,000 fine.

### Defining a model

Embed a `Rut` field with the `db:"rut,embed"` tag. The same type can be bound from a request, because `Rut` implements `UnmarshalText`:

```go
type User struct {
	model.Model

	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Rut  rut.Rut `json:"rut" db:"rut,embed"`
}

var u User
err := r.ValidateInto(&u, rule.Field(&u.Rut, rut.Valid()))
```

Text that holds no RUT fails binding as an invalid field. Use `*rut.Rut` for an optional input.

### Nullable columns

Embeds cannot be pointers, so a model with optional RUT columns embeds `rut.NullRut` (pointer fields) and creates the columns with `rut.NullableColumns()`:

```go
type Contact struct {
	model.Model

	ID  int64       `json:"id"`
	Alt rut.NullRut `json:"alt" db:"alt,embed"`
}

c := Contact{Alt: rut.NewNullRut(r)}

r, ok := c.Alt.Rut() // ok is false when the columns are NULL; it marshals to JSON null
```

`NullRut` implements `UnmarshalText` (empty input is `NULL`), so it binds from a form too.

### Querying models

Query helpers are functions over `*model.Builder[T]` and `*db.Query`. They take the number column, and compare only the number, never the digit:

```go
q := rut.WhereRut(model.Query[User](), "rut_num", r)
q = rut.OrWhereRutIn(q, "rut_num", ruts)
q = rut.WhereRutIsCompany(q, "rut_num")
q = rut.WhereRutLike(q, "rut_num", "745161")

users, err := q.Get(ctx)
```

To find models, use `Find()`, `FindMany()` and `FindManyOrFail()`:

```go
u, err := rut.Find[User](ctx, "rut_num", r)                // db.IsNotFound(err) when missing
users, err := rut.FindManyOrFail[User](ctx, "rut_num", ruts)
```

Available helpers, each also with an `Or` version:

* `WhereRut`, `WhereRutNot`
* `WhereRutIn`, `WhereRutNotIn`
* `WhereRutIsPerson`, `WhereRutIsInvestor`, `WhereRutIsInvestmentCompany`, `WhereRutIsContingency`, `WhereRutIsCompany`, `WhereRutIsTemporal`
* `WhereRutLike`, `WhereRutNotLike`

### In Go, PHP's Request helper and IDE stubs work differently

* **Request RUT helper**: Instead of a `$request->rut()` macro, declare a `Rut` field in a form struct and validate it with `r.ValidateInto()`. `UnmarshalText` binds it.
* **PhpStorm stubs**: Go's type system resolves every function statically, so no stub files are needed.
* **Livewire & Filament**: PHP-only frontend ecosystems with no Go equivalent; omitted from this port.

## Static RUT

Some RUTs are reserved by the SII (Chilean Internal Revenue Service) for testing, export declarations, or government institutions.

All 12 reserved RUTs are available as `StaticRut` constants:

```go
rut.TaxAuthority                  // "60.803.000-K"
rut.TaxAuthority.ToRut().IsValid() // true
```

The constants are `TestCorporateReceiver`, `TestCorporateReceiverSecondary`, `GenericConsumer`, `ForeignEntity`, `ForeignInvestor`, `DigitalContentMonetization`, `TaxAuthority`, `NationalTreasury`, `FinanceUndersecretariat`, `CivilRegistry`, `BudgetOffice` and `CustomsService`.

## Configuration

This package works out of the box, but you may want to change how a `Rut` is formatted as a string. `rut.New()` takes functions that change the package defaults:

```go
rut.New(func(c *rut.Config) {
	c.Format = rut.FormatBasic
})
```

The settings flow in one direction: the package defaults, then the environment, then the functions given to `rut.New()`, so the application's code has the last word. The environment is read only for the one setting that changes between production and a developer's machine.

| Field              | Source                  | Default                      | Description                                                                                          |
|--------------------|-------------------------|------------------------------|------------------------------------------------------------------------------------------------------|
| `Format`           | code                    | `FormatStrict`               | Default string style (`FormatStrict`, `FormatBasic` or `FormatRaw`) used by `String()`.              |
| `JSONFormat`       | code                    | `nil`                        | Format for JSON. When `nil`, JSON follows `Format`.                                                  |
| `JSON`             | code                    | `nil`                        | `func(Rut) any` to write a RUT as any JSON value, like an object. Wins over `JSONFormat`.             |
| `Uppercase`        | code                    | `true`                       | Writes the `K` verification digit in uppercase (`"K"`) or lowercase (`"k"`).                         |
| `BlacklistDummies` | `RUT_BLACKLIST_DUMMIES` | `false`                      | When `true`, validation rules and `IsBlacklisted()` reject dummy RUTs.                               |
| `Dummies`          | code                    | `rut.DefaultDummies()`       | Numbers of the dummy RUTs. Replaces the default list.                                                |

```go
format := rut.FormatRaw

rut.New(func(c *rut.Config) {
	c.Format = rut.FormatBasic
	c.JSONFormat = &format
	c.Uppercase = true
})
```

> [!TIP]
>
> `Uppercase` does not affect database validation rules: `Exists` and `Unique` compare verification digits ignoring case.

## Worker compatibility

Every setting is process-wide, since `Rut.String()`, `Rut.MarshalJSON()` and `IsBlacklisted()` have no context. The last application started sets them. Reads and writes are atomic, and the settings are never changed after they are stored.

- There are no singletons using a stale application instance.
- There are no singletons using a stale config instance.
- There are no singletons using a stale request instance.

There should be no problems using this package across goroutines and queue jobs.

## Differences from PHP

This port follows Laravel Go idioms where they diverge from PHP Laravel.

Dropped: Livewire synthesizer, Filament input and column, translations (messages are English only), `Macroable`, `RutAttribute::forNum` (store an `int`, use `FromNum()`), `findRutOrNew` (check `db.IsNotFound`), PHP `serialize`, rule-string syntax (`rut_exists:table,...`), PhpStorm stubs and Boost docs. `HasRut` and `CastRut` are replaced by the embedded `Rut`; `Request::rut()` by `UnmarshalText`.

Fixed bugs (see Laragear/Rut#87):

- `WhereRutIsTemporal` is `>= 100,000,000 AND < 200,000,000` (it started at 60,000,000).
- `Unique` with an ignore adds no stray clause, and `Ignore()` and `Where()` combine.
- A unique generator checks its capacity as `max - min + 1`, also for one number; a non-unique one has no limit.
- `FindManyOrFail` counts the unique numbers, however they were written.

Other changes:

- `Equal()` ignores the digit case (PHP compared strictly).
- Query helpers take a `Rut` or `[]Rut` (parse first), so they never fail on bad text.
- The database rules compare the digit through `WhereLike` ignoring case.
- A column the model lacks panics, as in the framework's own rules.
- `Config.Dummies` replaces the default list instead of `setDummies`.
- The blacklist is process-wide like the formats, and off by default: the same default as PHP. Settings other than the blacklist have no environment variables.

Error messages follow Go and Laravel Go style instead of the PHP texts: lowercase, prefixed with `rut:`, with no trailing period, and accurate (a RUT needs 2 valid characters, not 7). `errors.Is` still matches `ErrEmpty`, `ErrInvalid` and `ErrCapacity`. The validation messages, which end users read, follow the framework's own rule wording (`The :attribute field must be ...`).

## Security

If you discover any security-related issues, please email darkghosthunter@gmail.com instead of using the issue tracker.

# License

This specific package version is licensed under the terms of the [MIT License](LICENSE.md), at the time of publishing.

[Laravel](https://laravel.com) is a Trademark of [Taylor Otwell](https://github.com/TaylorOtwell/). Copyright © 2011–2026 Laravel LLC.
