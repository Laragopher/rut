package rut

import (
	"strconv"
	"strings"

	"go.laravel.com/number"
)

// Format is the way a [Rut] is written as text.
type Format int

const (
	// FormatStrict writes dots and a hyphen, like 53.851.562-0.
	FormatStrict Format = iota
	// FormatBasic writes only the hyphen, like 53851562-0.
	FormatBasic
	// FormatRaw writes the number and the verification digit, like 538515620.
	FormatRaw
)

// Format writes the RUT in the given format. The verification digit is printed
// as stored.
func (r Rut) Format(f Format) string {
	switch f {
	case FormatBasic:
		return strconv.Itoa(r.Num) + "-" + r.Vd
	case FormatRaw:
		return strconv.Itoa(r.Num) + r.Vd
	default:
		return strings.ReplaceAll(number.Format(r.Num), ",", ".") + "-" + r.Vd
	}
}

// String writes the RUT in the format set by [Config.Format].
func (r Rut) String() string {
	return r.Format(settings().Format)
}
