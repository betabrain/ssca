package core

import (
	"embed"
	"errors"
	"fmt"
	"regexp"
)

// ErrGone is a sentinel error.
var ErrGone = errors.New("gone")

// ErrWrapped is one too.
var ErrWrapped = fmt.Errorf("wrapped: %w", ErrGone)

var word = regexp.MustCompile(`^\w+$`)

//go:embed core.go
var source embed.FS

var _ = word

var counter int

var (
	cache            = map[string]int{}
	enabled, verbose = true, false
)
