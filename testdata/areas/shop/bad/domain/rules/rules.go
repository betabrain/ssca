// Package rules holds the domain's rules, which no other area sees.
package rules

import "errors"

// ErrInvalid is the error of an order the rules refuse.
var ErrInvalid = errors.New("invalid order")

// Valid reports whether an order of total may be placed.
func Valid(total int) bool { return total > 0 }
