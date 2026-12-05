package rut

import laravel "go.laravel.com"

// Package installs the RUT settings in an application. List it in
// laravel.Options.Packages.
type Package struct {
	configure []func(*Config)
}

// New returns the package. Each configure function changes the package
// defaults, after the environment is read.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: configure}
}

// Register builds the settings and makes them the process-wide ones: the
// defaults, then RUT_BLACKLIST_DUMMIES, then the configure functions.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := defaults()
	cfg.BlacklistDummies = app.Env().Bool("RUT_BLACKLIST_DUMMIES", cfg.BlacklistDummies)
	for _, configure := range p.configure {
		configure(&cfg)
	}
	current.Store(newSnapshot(cfg))

	return nil
}
