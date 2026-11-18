// Package app runs core, and uses trace, which no surface of core holds.
package app

import (
	"nested/core"
	"nested/core/trace"
)

// Main runs the program.
func Main() string {
	s := trace.Start()
	return core.Run() + s.Name
}
