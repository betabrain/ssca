package ssca

import (
	"fmt"
	"strconv"
)

// Option is an option of Load. Module is the one there is; a Load without one loads the module
// the test runs in.
//
//sumtype:decl
type Option interface{ option() }

// Module names the module Load loads by its root, the directory that holds its go.mod, relative
// to the directory the test runs in or absolute: another module than the test's, or a fixture
// module under testdata, which a Load of the module around it skips. A directory below a module's
// root fails the Load, naming the root above it, as do an empty dir, one that does not exist, a
// file, and a directory with no go.mod at or above it.
func Module(dir string) Option { return moduleOption{dir: dir} }

// moduleOption is what Module returns.
type moduleOption struct{ dir string }

func (moduleOption) option() {}

// moduleOf returns the directory the options name the module by, "" for the module the test runs
// in, or the problems of the options: a nil Option, an empty Module directory, and more than one
// Module.
func moduleOf(options []Option) (string, []string) {
	var problems, modules []string
	dir := ""
	for _, option := range options {
		if option == nil {
			problems = append(problems, "an Option is nil")
			continue
		}
		if m, ok := option.(moduleOption); ok {
			modules = append(modules, render(m))
			dir = m.dir
			if m.dir == "" {
				problems = append(problems, render(m)+": an empty directory names no module")
			}
		}
	}
	if len(modules) > 1 {
		problems = append(problems, fmt.Sprintf("%d Module options, and a Load loads one module", len(modules)))
	}
	return dir, problems
}

// rendered renders the options as written.
func rendered(options []Option) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		out = append(out, render(option))
	}
	return out
}

// render renders an option as written: nil for a nil Option.
func render(option Option) string {
	switch o := option.(type) {
	case moduleOption:
		return "Module(" + strconv.Quote(o.dir) + ")"
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%T", option)
	}
}
