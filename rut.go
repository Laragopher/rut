// Package rut parses, validates, formats and generates Chilean RUTs, and
// integrates them with Laravel Go: validation rules, query helpers, schema
// columns and request binding.
//
// Embed [Rut] in a model with the db tag "rut,embed" to store it in the
// rut_num and rut_vd columns. Declare it in a form struct to bind and parse it
// from request input.
package rut

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Number boundaries of the RUT categories.
const (
	Min                   = 100_000
	Max                   = 200_000_000
	InvestorBase          = 46_000_000
	InvestmentCompanyBase = 47_000_000
	ContingencyBase       = 48_000_000
	CompanyBase           = 60_000_000
	TemporalBase          = 100_000_000
)

// Rut is a RUT split into its number and verification digit. It does not
// validate itself: use [Rut.IsValid].
//
// Rut is a multi-column value. Embed it with the db tag "rut,embed" and it
// maps to the rut_num and rut_vd columns. It deliberately implements neither
// driver.Valuer nor sql.Scanner, which would make it a single column.
type Rut struct {
	Num int
	Vd  string
}

// Of returns a Rut with the verification digit in the case set by
// [Config.Uppercase]. Struct literals skip that normalization.
func Of(num int, vd string) Rut {
	if settings().Uppercase {
		return Rut{num, strings.ToUpper(vd)}
	}

	return Rut{num, strings.ToLower(vd)}
}

// FromNum returns the RUT of a number, with its verification digit computed.
func FromNum(num int) Rut {
	return Of(num, VerificationDigit(num))
}

// Parse builds a RUT from a string, an int or a [Rut]. Any character other than
// digits and K is dropped from strings. Parse does not check the verification
// digit: use [Rut.IsValid] or [Rut.Validate].
func Parse(v any) (Rut, error) {
	if r, ok := v.(Rut); ok {
		return Of(r.Num, r.Vd), nil
	}

	var s string
	if v != nil {
		var ok bool
		if s, ok = text(v); !ok {
			s = fmt.Sprint(v)
		}
	}

	num, vd, err := Split(s)
	if err != nil {
		return Rut{}, err
	}

	return Of(num, vd), nil
}

// text returns a string or a number as text, with no exponent for floats.
func text(v any) (string, bool) {
	switch v := v.(type) {
	case string:
		return v, true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	}

	rv := reflect.ValueOf(v)
	switch {
	case rv.CanInt():
		return strconv.FormatInt(rv.Int(), 10), true
	case rv.CanUint():
		return strconv.FormatUint(rv.Uint(), 10), true
	}

	return "", false
}

// ParseAll parses each value with [Parse] and stops at the first failure.
func ParseAll[T any](values []T) ([]Rut, error) {
	ruts := make([]Rut, len(values))
	for i, v := range values {
		r, err := Parse(v)
		if err != nil {
			return nil, fmt.Errorf("rut: the value at index %d: %w", i, err)
		}
		ruts[i] = r
	}

	return ruts, nil
}

// Split separates a text into the number and the verification digit, the last
// valid character. It returns an [*EmptyError] when fewer than two valid
// characters remain. Like a lax integer cast, the number is the leading digits
// of the body, and the digit keeps the case it has.
func Split(s string) (num int, vd string, err error) {
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == 'k' || r == 'K' {
			return r
		}

		return -1
	}, s)
	if len(clean) < 2 {
		return 0, "", &EmptyError{Given: len(clean)}
	}

	body, vd := clean[:len(clean)-1], clean[len(clean)-1:]
	end := strings.IndexFunc(body, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(body)
	}
	// An empty body is 0 and an overflow saturates, as in a lax integer cast.
	num, _ = strconv.Atoi(body[:end])

	return num, vd, nil
}

// VerificationDigit returns the modulo 11 digit of a number: 0-9 or K.
func VerificationDigit(num int) string {
	sum, multiplier := 0, 2
	for n := num; n > 0; n /= 10 {
		sum += n % 10 * multiplier
		if multiplier++; multiplier == 8 {
			multiplier = 2
		}
	}

	switch digit := 11 - sum%11; digit {
	case 11:
		return "0"
	case 10:
		return "K"
	default:
		return strconv.Itoa(digit)
	}
}

// Check reports whether a number is in range and the digit is its own,
// ignoring case.
func Check(num int, vd string) bool {
	return num >= Min && num <= Max && strings.ToUpper(vd) == VerificationDigit(num)
}

// IsValid reports whether the number is in range and the digit is correct.
func (r Rut) IsValid() bool { return Check(r.Num, r.Vd) }

// Validate returns [ErrInvalid] when the RUT is not valid.
func (r Rut) Validate() error {
	if !r.IsValid() {
		return ErrInvalid
	}

	return nil
}

// Equal reports whether both RUTs have the same number and digit, ignoring
// the digit case.
func (r Rut) Equal(other Rut) bool {
	return r.Num == other.Num && strings.EqualFold(r.Vd, other.Vd)
}

// IsPerson reports whether the number belongs to a natural person.
func (r Rut) IsPerson() bool { return r.Num < InvestorBase }

// IsInvestor reports whether the number belongs to a foreign investor.
func (r Rut) IsInvestor() bool { return r.Num >= InvestorBase && r.Num < InvestmentCompanyBase }

// IsInvestmentCompany reports whether the number belongs to an investment company.
func (r Rut) IsInvestmentCompany() bool {
	return r.Num >= InvestmentCompanyBase && r.Num < ContingencyBase
}

// IsContingency reports whether the number is a contingency number.
func (r Rut) IsContingency() bool { return r.Num >= ContingencyBase && r.Num < CompanyBase }

// IsCompany reports whether the number belongs to a company.
func (r Rut) IsCompany() bool { return r.Num >= CompanyBase && r.Num < TemporalBase }

// IsTemporal reports whether the number is a temporal one. [Max] itself is
// valid but belongs to no category.
func (r Rut) IsTemporal() bool { return r.Num >= TemporalBase && r.Num < Max }

// IsPermanent reports whether the number is a definitive one, not a temporal.
func (r Rut) IsPermanent() bool { return r.Num < TemporalBase }

// MarshalText writes the RUT in the format set by [Config.Format].
func (r Rut) MarshalText() ([]byte, error) { return []byte(r.String()), nil }

// UnmarshalText parses the RUT like [Parse]. The request binder uses it, so a
// Rut field in a form struct is bound from input, and a failure becomes an
// invalid field.
func (r *Rut) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*r = parsed

	return nil
}

// MarshalJSON writes the RUT as set by [Config.JSON] or [Config.JSONFormat],
// falling back to [Config.Format].
func (r Rut) MarshalJSON() ([]byte, error) {
	cfg := settings()
	if cfg.JSON != nil {
		return json.Marshal(cfg.JSON(r))
	}
	if cfg.JSONFormat != nil {
		return json.Marshal(r.Format(*cfg.JSONFormat))
	}

	return json.Marshal(r.String())
}

// NullRut is the nullable form of [Rut] for models whose RUT columns accept
// NULL. Embed it with the db tag "rut,embed"; both columns must be nullable
// (see [NullableColumns]).
type NullRut struct {
	Num *int    `json:"num"`
	Vd  *string `json:"vd"`
}

// NewNullRut returns a NullRut holding r.
func NewNullRut(r Rut) NullRut { return NullRut{&r.Num, &r.Vd} }

// Rut returns the RUT, and false when either column is NULL.
func (n NullRut) Rut() (Rut, bool) {
	if n.Num == nil || n.Vd == nil {
		return Rut{}, false
	}

	return Of(*n.Num, *n.Vd), true
}

// UnmarshalText parses the RUT like [Parse], so a NullRut binds from a form.
// Empty input sets both columns to NULL.
func (n *NullRut) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*n = NullRut{}

		return nil
	}

	r, err := Parse(string(text))
	if err != nil {
		return err
	}
	*n = NewNullRut(r)

	return nil
}

// MarshalJSON writes the RUT like [Rut.MarshalJSON], or null.
func (n NullRut) MarshalJSON() ([]byte, error) {
	r, ok := n.Rut()
	if !ok {
		return []byte("null"), nil
	}

	return r.MarshalJSON()
}
