package core

import (
	"embed"
	"errors"
)

// ErrGone is a sentinel error.
var ErrGone = errors.New("gone")

//go:embed core.go
var source embed.FS

var _ = source
