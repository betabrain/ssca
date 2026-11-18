// Package y of c uses a's x.
package y

import ax "cycles/a/x"

// Y returns what a's x returns.
func Y() int { return ax.X() }
