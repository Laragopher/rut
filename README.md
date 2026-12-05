# Rut

Parse, validate, format and generate Chilean RUTs for [Laravel Go](https://go.laravel.com). A port of
[Laragear/Rut](https://github.com/Laragear/Rut).

## Install

```shell
go get github.com/laragopher/rut
```

Register the package:

```go
Packages: []laravel.Package{rut.New()},
```

`rut.New` takes functions that change the package defaults:

```go
rut.New(func(c *rut.Config) { c.Format = rut.FormatBasic })
```

## Config

The settings flow in one direction: the package defaults (`defaults()` in `settings.go`), then the environment,
then the functions given to `rut.New`, so the application's code has the last word. The environment is read
only for the one setting that changes between production and a developer's machine.

| Field | Source | Default |
| --- | --- | --- |
| `Format` | code | `FormatStrict` |
| `JSONFormat` | code | nil: follows `Format` |
| `JSON` (`func(Rut) any`) | code | nil, wins over `JSONFormat` |
| `Uppercase` | code | `true` |
| `BlacklistDummies` | `RUT_BLACKLIST_DUMMIES` | `false` (same default as PHP: off) |
| `Dummies` (`[]int`) | code | `rut.DefaultDummies()` |

The blacklist is off by default, the same as the PHP package, so dummy RUTs like 11.111.111-1 are accepted. Production
sets `RUT_BLACKLIST_DUMMIES=true` to reject them, or the application sets `c.BlacklistDummies = true` in `rut.New`. A
value that is not a boolean stops the application from starting.

Every setting is process-wide, since `Rut.String`, `Rut.MarshalJSON` and `IsBlacklisted` have no context; the
last application started sets them. Reads and writes are atomic. `rut.IsBlacklisted(r)` reports whether a RUT is
a dummy while the blacklist is on.

## Usage

### The value

```go
r, err := rut.Parse("53.851.562-0") // also an int, or a Rut; any junk characters are dropped
r.IsValid()                         // true
r.Format(rut.FormatBasic)           // "53851562-0"; FormatStrict "53.851.562-0"; FormatRaw "538515620"
r.String()                          // uses Config.Format
r.IsPerson(); r.IsCompany(); r.IsTemporal() // also IsInvestor, IsInvestmentCompany, IsContingency, IsPermanent
r.Validate()                        // rut.ErrInvalid when not valid
r.Equal(other)

rut.FromNum(18765432)               // 18.765.432-7
rut.VerificationDigit(18765432)     // "7"
rut.ParseAll([]string{"1-9", "2-7"})
rut.TaxAuthority.ToRut()            // StaticRut constants: GenericConsumer, TestCorporateReceiver, ...
```

A failed parse is an `*rut.EmptyError`: `errors.Is(err, rut.ErrEmpty)`.

### Generate

```go
g := rut.NewGenerator().AsPeople().Unique(true)
ruts, err := g.Make(10) // *rut.CapacityError when unique and the range is smaller
one := g.MakeOne()
```

Also `AsInvestors`, `AsInvestmentCompanies`, `AsContingency`, `AsCompanies`, `AsTemporal`, `AsDefinitive`,
`AsAnything` and `Between(min, max)`. Every setter returns a copy.

### Models and forms

`Rut` is a multi-column value. Embed it, and it maps to `rut_num` and `rut_vd`. The same type can be bound
from a request, because `Rut` implements `UnmarshalText`:

```go
type User struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Rut  rut.Rut `json:"rut" db:"rut,embed"`
}

var u User
err := r.ValidateInto(&u, rule.Field(&u.Rut, rut.Valid()))
```

Text that holds no RUT fails binding as an invalid field. Use `*rut.Rut` for an optional input. For nullable
columns embed `rut.NullRut` instead (`n.Rut() (Rut, bool)`, `rut.NewNullRut(r)`).

### Nullable columns

Embeds cannot be pointers, so a model with optional RUT columns embeds `rut.NullRut` (pointer fields) and
creates the columns with `rut.NullableColumns`:

```go
type Contact struct {
	ID  int64       `json:"id"`
	Alt rut.NullRut `json:"alt" db:"alt,embed"`
}

c := Contact{Alt: rut.NewNullRut(r)}
r, ok := c.Alt.Rut() // ok is false when the columns are NULL; it marshals to JSON null
```

`NullRut` implements `UnmarshalText` (empty input is NULL), so it binds from a form too.

### Migrations

```go
rut.Columns(t, "rut").Index()         // rut_num INT UNSIGNED, rut_vd CHAR(1); returns the number column
rut.NullableColumns(t, "alt")
```

`Unsigned()` only applies on MySQL and MariaDB; SQLite and PostgreSQL ignore it, and a signed INT holds
200,000,000 fine.

### Validation rules

```go
rule.Field(&f.Rut, rut.Valid())                    // string, int, Rut or a list of them
rule.Field(&f.Rut, rut.ValidStrict())              // also written exactly as 14.328.145-0
rule.Field(&f.Rut, rut.Exists[User]())             // embedded rut_num + rut_vd, digit compared ignoring case
rule.Field(&f.Rut, rut.Unique[User]().Ignore(user).Where("team_id", 5))
rule.Field(&f.Rut, rut.NumExists[User]("rut_num")) // number only
rule.Field(&f.Rut, rut.NumUnique[User]())
```

The database column is the embed name (default: the field name), or the number column for the `Num` rules
(default: the field name plus `_num`). `Ignore` takes a `T`, a `*T` or an ID. Every rule has
`.Message("The :attribute ...")`. Defaults:

| Rule | Message |
| --- | --- |
| `Valid` | The :attribute field must be a valid RUT. |
| `ValidStrict` | The :attribute field must be a properly formatted RUT. |
| `Exists`, `NumExists` | The selected :attribute is invalid. |
| `Unique`, `NumUnique` | The :attribute has already been taken. |

With `BlacklistDummies` on, dummy RUTs such as 11.111.111-1 fail every rule.

### Query helpers

Functions over `*model.Builder[T]` and `*db.Query`, taking the number column:

```go
q := rut.WhereRut(model.Query[User](), "rut_num", r)
q = rut.OrWhereRutIn(q, "rut_num", ruts)
rut.WhereRutIsCompany(q, "rut_num")
rut.WhereRutLike(q, "rut_num", "745161")

u, err := rut.Find[User](ctx, "rut_num", r)           // db.IsNotFound(err) when missing
users, err := rut.FindManyOrFail[User](ctx, "rut_num", ruts)
```

Available: `[Or]WhereRut`, `[Or]WhereRutNot`, `[Or]WhereRutIn`, `[Or]WhereRutNotIn`,
`[Or]WhereRutIs{Person,Investor,InvestmentCompany,Contingency,Company,Temporal}`,
`[Or]WhereRut{Like,NotLike}`, `Find`, `FindMany`, `FindManyOrFail`.

## Differences from the PHP package

Dropped: Livewire synthesizer, Filament input and column, translations (messages are English only),
`Macroable`, `RutAttribute::forNum` (store an int, use `FromNum`), `findRutOrNew` (check `db.IsNotFound`),
PHP `serialize`, rule-string syntax (`rut_exists:table,...`), PhpStorm stubs and Boost docs. `HasRut` and
`CastRut` are replaced by the embedded `Rut`; `Request::rut()` by `UnmarshalText`.

Fixed bugs (see Laragear/Rut#87):

- `WhereRutIsTemporal` is `>= 100,000,000 AND < 200,000,000` (it started at 60,000,000).
- `Unique` with an ignore adds no stray clause, and ignore and `Where` combine.
- A unique generator checks its capacity as `max - min + 1`, also for one number; a non-unique one has no limit.
- `FindManyOrFail` counts the unique numbers, however they were written.

Other changes: `Equal` ignores the digit case (PHP compared strictly); query helpers take a `Rut` or `[]Rut` (parse first), so they never fail on bad text; the
database rules compare the digit through `WhereLike` ignoring case; a column the model lacks panics, as in
the framework's own rules; `Config.Dummies` replaces the default list instead of `setDummies`; the
blacklist is process-wide like the formats, and off by default: same default as PHP. Settings other than the blacklist
have no environment variables.

Error messages follow Go and Laravel Go style instead of the PHP texts: lowercase, prefixed with `rut:`, with
no trailing period, and accurate (a RUT needs 2 valid characters, not 7). `errors.Is` still matches
`ErrEmpty`, `ErrInvalid` and `ErrCapacity`. The validation messages, which end users read, follow the
framework's own rule wording (`The :attribute field must be ...`).

## License

MIT, see [LICENSE.md](LICENSE.md).
