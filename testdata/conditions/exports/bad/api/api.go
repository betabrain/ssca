// Package api is a fixture whose top-level surface breaks the list ExportExactly is given.
package api

// Version is an exported constant.
const Version = 1

// The levels: High is gone, Extra is new.
const (
	// Low is exported.
	Low = iota
	// Extra is exported and not listed.
	Extra
)

// Count is an exported var that is not listed; ErrClosed is gone.
var Count int

// Open is an exported function.
func Open() Store { return Store{} }

// Close is an exported function that is not listed.
func Close() {}

// Store is an exported type.
type Store struct{}

// Unlisted is an exported type that is not listed.
type Unlisted int
