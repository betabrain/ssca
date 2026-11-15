// Package testenv skips a test whose environment lacks what it needs.
package testenv

import "testing"

// Need skips tb.
func Need(tb testing.TB) {
	tb.Skip("no tool")
}

// Env is an environment.
type Env struct{}

// Require skips tb.
func (Env) Require(tb testing.TB) {
	tb.SkipNow()
}
