// Package trace is an area nested in core: it uses core off core's surfaces, and config through a
// surface granted to core.
package trace

import (
	"nested/config"
	"nested/core"
)

// Span is a traced span.
type Span struct{ Name string }

// Start starts a span.
func Start() Span {
	_ = core.Helper()
	return Span{Name: config.Name}
}

// Internal is off the surface spans.
const Internal = 1
