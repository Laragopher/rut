package rut

// Apply makes cfg the process-wide config without installing an application,
// and returns a function that restores the defaults.
func Apply(cfg Config) (restore func()) {
	current.Store(newSnapshot(cfg))

	return Reset
}

// Reset restores the default process-wide config.
func Reset() { current.Store(nil) }
