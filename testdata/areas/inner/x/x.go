// Package x uses the port below it.
package x

import "inner/x/internal/port"

// Use opens p.
func Use(p port.Port) { p.Open() }
