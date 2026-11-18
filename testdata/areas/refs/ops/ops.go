// Package ops opens the configuration through the surface maintenance, and names it through api.
package ops

import "refs/lib"

// Port is the configured port.
func Port() int {
	var c lib.Config = lib.Open()
	return c.Port
}
