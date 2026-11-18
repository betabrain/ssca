// Package engine lies in core outside trace: it uses trace's surface spans, and what no surface holds.
package engine

import "nested/core/trace"

// Go starts a span.
func Go() trace.Span {
	_ = trace.Internal
	return trace.Start()
}
