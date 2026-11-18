// Package api is an area whose surfaces reach types: a hidden one, one of a public surface, one of
// a surface for fewer users, and one off every surface.
package api

// New returns the hidden impl.
func New() *impl { return &impl{} }

// impl is what New returns.
type impl struct{ Name string }

// Do does what impl does.
func (*impl) Do() {}

// Options configure Run.
type Options struct {
	Level  Level
	Limits map[string]Limit
	hidden level
}

// Level is a level, on the public surface levels.
type Level int

// Limit is a limit, off every surface.
type Limit struct{}

// level is a field's hidden type.
type level int

// Run runs with the options.
func Run(o Options) error { return nil }

// Each calls f for each value.
func Each[T Constraint](f func(T)) {}

// Constraint is a constraint, off every surface.
type Constraint interface{ ~int }
