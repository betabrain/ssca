// Package x of a uses b's x and a's y.
package x

import (
	"cycles/a/y"
	bx "cycles/b/x"
)

// X adds what b's x and a's y return.
func X() int { return bx.X() + y.Y() }
