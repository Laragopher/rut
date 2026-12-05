package rut

import "sync/atomic"

// Config holds the package settings. Each application changes the defaults
// with the functions it gives to [New]. Only BlacklistDummies reads the
// environment: it is the one setting that differs between production and a
// developer's machine.
type Config struct {
	// Format is how [Rut.String] writes a RUT. It is [FormatStrict] by default.
	Format Format
	// JSONFormat is how [Rut.MarshalJSON] writes a RUT. It follows Format
	// when nil.
	JSONFormat *Format
	// JSON writes a RUT as any JSON value, such as an object. It takes
	// precedence over JSONFormat.
	JSON func(Rut) any
	// Uppercase writes the K digit as uppercase. It is on by default.
	Uppercase bool
	// BlacklistDummies makes [IsBlacklisted] and the validation rules reject
	// dummy RUTs, like 11.111.111-1. It is off by default, as in the PHP
	// package. RUT_BLACKLIST_DUMMIES=true sets it, as production does.
	BlacklistDummies bool
	// Dummies replaces the numbers of the dummy RUTs. It is [DefaultDummies]
	// when nil.
	Dummies []int
}

// defaults returns the package defaults, the one place they are written. [New]
// reads the environment over them, then runs the application's functions.
func defaults() Config {
	return Config{Format: FormatStrict, Uppercase: true, BlacklistDummies: false}
}

var defaultDummies = []int{
	177777, 233333, 466666, 522222, 699999, 755555, 811111, 988888,
	1777777, 2333333, 4666666, 5222222, 6999999, 7555555, 8111111, 9888888,
	11111111, 22222222, 33333333, 76000000, 77777777, 88888888, 99999999,
}

// DefaultDummies returns the dummy RUTs rejected when [Config.BlacklistDummies]
// is on, with their verification digits computed.
func DefaultDummies() []Rut {
	ruts := make([]Rut, len(defaultDummies))
	for i, num := range defaultDummies {
		ruts[i] = FromNum(num)
	}

	return ruts
}

// snapshot is a [Config] with its dummy numbers indexed. It is never changed
// after it is stored.
type snapshot struct {
	Config
	dummies map[int]struct{}
}

func newSnapshot(cfg Config) *snapshot {
	nums := cfg.Dummies
	if nums == nil {
		nums = defaultDummies
	}
	s := &snapshot{Config: cfg, dummies: make(map[int]struct{}, len(nums))}
	for _, num := range nums {
		s.dummies[num] = struct{}{}
	}

	return s
}

// current is the process-wide config, read by [Rut.String], [Rut.MarshalJSON]
// and [IsBlacklisted], which have no context. Register stores it, so the last
// application started wins.
var current atomic.Pointer[snapshot]

var defaultSnapshot = newSnapshot(defaults())

func settings() *snapshot {
	if s := current.Load(); s != nil {
		return s
	}

	return defaultSnapshot
}

// IsBlacklisted reports whether [Config.BlacklistDummies] is on and the RUT
// number is a dummy one. The digit is ignored.
func IsBlacklisted(r Rut) bool {
	s := settings()
	if !s.BlacklistDummies {
		return false
	}
	_, dummy := s.dummies[r.Num]

	return dummy
}
