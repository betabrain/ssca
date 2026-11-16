// Package stop recovers in a function that a test of another package defers.
package stop

// Stop recovers.
func Stop() { _ = recover() }
