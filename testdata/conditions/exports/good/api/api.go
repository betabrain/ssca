// Package api is a fixture whose top-level surface ExportExactly pins.
package api

import "errors"

// Version is an exported constant.
const Version = 1

// The levels: two exported constants and a hidden one.
const (
	// Low is exported.
	Low = iota
	// High is exported.
	High
	hidden
)

// ErrClosed is an exported var.
var ErrClosed = errors.New("closed")

var _ = hidden

// Open is an exported function.
func Open() Store { return Store{} }

func open() Store { return store() }

// Store is an exported type.
type Store struct{}

type unexported struct{}

func store() Store {
	_ = unexported{}
	return Store{}
}
