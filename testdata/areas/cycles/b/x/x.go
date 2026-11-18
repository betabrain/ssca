// Package x of b uses c's x.
package x

import cx "cycles/c/x"

// X returns what c's x returns.
func X() int { return cx.X() }
