package a

import "tree/a/b"

// A returns what b returns.
func A() int { return b.B() }
