// Package lib is an area whose surface api holds Config, its field Port and Open.
package lib

// Config is a configuration, with a name and a description promoted from meta.
type Config struct {
	Port int
	meta
}

// meta is what a configuration is called.
type meta struct{ Name string }

// Describe describes the configuration.
func (m meta) Describe() string { return m.Name }

// Secret is a key off every surface.
type Secret struct{ Key string }

// Open returns the configuration.
func Open() Config { return Config{Port: 1} }

// Hidden is a const off every surface.
const Hidden = 1
