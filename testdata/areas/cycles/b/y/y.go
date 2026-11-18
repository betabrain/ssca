// Package y of b uses a's y.
package y

import ay "cycles/a/y"

// Y returns what a's y returns.
func Y() int { return ay.Y() }
