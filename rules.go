package rut

import (
	"context"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
)

// Rule is the [validation.Rule] returned by [Valid] and [ValidStrict]. A blank
// field is skipped, so combine it with a required rule when needed.
type Rule struct {
	strict  bool
	message string
}

// Valid fails a field that is not a valid RUT, or a dummy one when
// [Config.BlacklistDummies] is on. The field may be a string, an int, a [Rut],
// or a list of them, and every item must pass. A string may hold any other
// character, which is dropped, like 1974WD!37ASDASD219.
func Valid() Rule {
	return Rule{message: "The :attribute field must be a valid RUT."}
}

// ValidStrict is like [Valid] but a string must also be written exactly as
// [FormatStrict] writes it, like 14.328.145-0. An int or a [Rut] always fails.
func ValidStrict() Rule {
	return Rule{strict: true, message: "The :attribute field must be a properly formatted RUT."}
}

// Message returns a copy of the rule failing with text, which may use
// :attribute.
func (r Rule) Message(text string) Rule {
	r.message = text

	return r
}

// Validate implements [validation.Rule].
func (r Rule) Validate(ctx context.Context, f validation.Field) error {
	name := "rut"
	if r.strict {
		name = "rut_strict"
	}

	for _, v := range items(fieldValue(f)) {
		rut, ok := parseValue(v)
		if !ok || !usable(rut) {
			return &validation.Failure{Rule: name, Message: r.message}
		}
		if s, isString := v.(string); r.strict && (!isString || rut.Format(FormatStrict) != s) {
			return &validation.Failure{Rule: name, Message: r.message}
		}
	}

	return nil
}

// ExistsRule is the [validation.Rule] returned by [Exists] and [NumExists].
type ExistsRule[T any] struct{ lookup[T] }

// Exists fails a field that is not a valid RUT, or has no row in T. The RUT is
// stored in the embedded column, so column is the embed name, like "rut" for
// rut_num and rut_vd. It is the field name when omitted. The digit is compared
// ignoring case.
//
// Like the framework's database rules, it panics if a column is not one of T's.
func Exists[T any](column ...string) ExistsRule[T] {
	return ExistsRule[T]{lookup[T]{column: first(column), message: "The selected :attribute is invalid."}}
}

// NumExists is like [Exists] but only the number is compared, in the integer
// column. It is the field name followed by _num when omitted.
func NumExists[T any](column ...string) ExistsRule[T] {
	r := Exists[T](column...)
	r.num = true

	return r
}

// Where restricts the rows to those where column equals value, or is NULL when
// value is nil.
func (r ExistsRule[T]) Where(column string, value any) ExistsRule[T] {
	r.lookup = r.where(column, value)

	return r
}

// Message returns a copy of the rule failing with text, which may use
// :attribute.
func (r ExistsRule[T]) Message(text string) ExistsRule[T] {
	r.message = text

	return r
}

// Validate implements [validation.Rule].
func (r ExistsRule[T]) Validate(ctx context.Context, f validation.Field) error {
	return r.check(ctx, f, "rut_exists", false)
}

// UniqueRule is the [validation.Rule] returned by [Unique] and [NumUnique].
type UniqueRule[T any] struct{ lookup[T] }

// Unique fails a field that is not a valid RUT, or already has a row in T. See
// [Exists] for the column.
func Unique[T any](column ...string) UniqueRule[T] {
	return UniqueRule[T]{lookup[T]{column: first(column), message: "The :attribute has already been taken."}}
}

// NumUnique is like [Unique] but only the number is compared. See [NumExists].
func NumUnique[T any](column ...string) UniqueRule[T] {
	r := Unique[T](column...)
	r.num = true

	return r
}

// Where restricts the rows to those where column equals value, or is NULL when
// value is nil.
func (r UniqueRule[T]) Where(column string, value any) UniqueRule[T] {
	r.lookup = r.where(column, value)

	return r
}

// Ignore leaves out the row with the given ID, so a model can keep its own
// RUT. Pass a T, a *T or a raw ID; nil ignores nothing.
func (r UniqueRule[T]) Ignore(target any) UniqueRule[T] {
	r.ignore = nil
	switch t := target.(type) {
	case nil:
	case T:
		r.ignore = model.Keys([]T{t})[0]
	case *T:
		if t != nil {
			r.ignore = model.Keys([]T{*t})[0]
		}
	default:
		r.ignore = target
	}

	return r
}

// Message returns a copy of the rule failing with text, which may use
// :attribute.
func (r UniqueRule[T]) Message(text string) UniqueRule[T] {
	r.message = text

	return r
}

// Validate implements [validation.Rule].
func (r UniqueRule[T]) Validate(ctx context.Context, f validation.Field) error {
	return r.check(ctx, f, "rut_unique", true)
}

type filter struct {
	column string
	value  any
}

// lookup is the query shared by the database rules.
type lookup[T any] struct {
	column  string
	num     bool
	filters []filter
	ignore  any
	message string
}

func (l lookup[T]) where(column string, value any) lookup[T] {
	l.filters = append(slices.Clip(l.filters), filter{column, value})

	return l
}

// check fails the field when it is not a usable RUT, or when a row existing
// is not what failIfFound asks for.
func (l lookup[T]) check(ctx context.Context, f validation.Field, rule string, failIfFound bool) error {
	fail := &validation.Failure{Rule: rule, Message: l.message}
	rut, ok := parseValue(fieldValue(f))
	if !ok || !usable(rut) {
		return fail
	}

	column := l.column
	if column == "" {
		column = f.Name()
		if l.num {
			column += "_num"
		}
	}

	q := model.Query[T]()
	if l.num {
		q = q.WhereEq(column, rut.Num)
	} else {
		// Case-insensitive, so a lowercase k in the database matches.
		q = q.WhereEq(column+"_num", rut.Num).WhereLike(column+"_vd", rut.Vd, false)
	}
	for _, w := range l.filters {
		if w.value == nil {
			q = q.WhereNull(w.column)

			continue
		}
		q = q.WhereEq(w.column, w.value)
	}
	if l.ignore != nil {
		q = q.WhereNe(keyColumn[T](), l.ignore)
	}

	found, err := q.Exists(ctx)
	if err != nil || found != failIfFound {
		return err
	}

	return fail
}

func first(columns []string) string {
	if len(columns) == 0 {
		return ""
	}

	return columns[0]
}

// usable reports whether the RUT is valid and not blacklisted.
func usable(r Rut) bool {
	return r.IsValid() && !IsBlacklisted(r)
}

// fieldValue returns the typed value bound to the field, or the raw input.
func fieldValue(f validation.Field) any {
	if bound, ok := f.Bound(); ok {
		return bound
	}

	return f.Value
}

// items returns the elements of a list, or the value itself.
func items(v any) []any {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return []any{v}
	}

	list := make([]any, rv.Len())
	for i := range list {
		list[i] = rv.Index(i).Interface()
	}

	return list
}

// parseValue parses a string, a number or a [Rut]. Anything else, like a map,
// is not a RUT.
func parseValue(v any) (Rut, bool) {
	if r, ok := v.(Rut); ok {
		return Of(r.Num, r.Vd), true
	}
	s, ok := text(v)
	if !ok {
		return Rut{}, false
	}

	r, err := Parse(s)

	return r, err == nil
}

// keyColumn is the column of T's ID field, "id" unless its db tag renames it.
func keyColumn[T any]() string {
	field, err := model.KeyField(reflect.TypeFor[T]())
	if err != nil {
		return "id"
	}
	if name, _, _ := strings.Cut(field.Tag.Get("db"), ","); name != "" && name != "-" {
		return name
	}

	return "id"
}
