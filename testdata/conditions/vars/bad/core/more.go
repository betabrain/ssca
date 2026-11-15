package core

import "regexp"

// documented has a doc comment but no //go:embed directive, so it is of no allowed kind.
var documented = 1

// posix is a regexp made by MustCompilePOSIX.
var posix = regexp.MustCompilePOSIX(`^a+$`)
