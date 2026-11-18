package ssca

import (
	"errors"
	"slices"
	"strings"
)

// LoadError is the error Load returns: the call as written and every problem it found, each once,
// in the order found. A problem is what go build or go test would report, a file named relative
// to the directory the test runs in, with its position as the file holds it, or what kept Load
// from finding or reading the module. A test matches it with errors.As and reads its problems.
// Its zero value holds no problem.
type LoadError struct {
	call     string
	problems []string
}

// Error returns "ssca: ", the call as written, ": " and the problems, one a line, such as
//
//	ssca: Load(Module("testdata/broken")): a.go:3:13: undefined: x
func (e LoadError) Error() string {
	call := e.call
	if call == "" {
		call = "Load()"
	}
	return "ssca: " + call + ": " + strings.Join(e.problems, "\n")
}

// Problems returns every problem, each once, in the order found.
func (e LoadError) Problems() []string { return slices.Clone(e.problems) }

// problemsOf returns the problems the loader's error joins, each its text.
func problemsOf(err error) []string {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		return []string{err.Error()}
	}
	var problems []string
	for _, problem := range joined.Unwrap() {
		problems = append(problems, problem.Error())
	}
	return problems
}
