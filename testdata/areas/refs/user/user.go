// Package user uses lib: through its surface api, and past it in each way a reference can take.
package user

import (
	_ "refs/lib/quiet"
	_ "refs/lib/side"

	"refs/lib"
)

// key has a Secret's shape.
type key struct{ Key string }

// first is the first of xs.
func first[T any](xs []T) T { return xs[0] }

// Use uses lib.
func Use(v any) string {
	c := lib.Open()
	c = lib.Config{Port: c.Port}
	_ = first[lib.Secret](nil)
	_ = lib.Secret(key{})
	if _, ok := v.(lib.Secret); ok {
		return c.Name
	}
	describe := c.Describe
	return describe()
}
