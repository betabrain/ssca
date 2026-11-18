package ssca

import "fmt"

// Default is a default of Load that a Load can opt out of for a scope, with OptOut (backlog
// p2gq65hw). A fixed default, such as the test shape, has no constant, so no opt-out of it
// compiles. The zero value is none of them.
type Default int

// The defaults a Load can opt out of, each named in its refusals by its constant's name.
const (
	// Plugin refuses an import of plugin.
	Plugin Default = iota + 1
	// Templates refuses an import of text/template or html/template.
	Templates
	// Skip refuses a skip a test reaches.
	Skip
	// Fallthrough refuses a fallthrough statement.
	Fallthrough
	// NakedReturn refuses a return without results in a function with named results.
	NakedReturn
	// Goto refuses a goto outside a test.
	Goto
	// PackageVar refuses a package-level var beyond GO-09's kinds.
	PackageVar
	// Init refuses a func init.
	Init
)

// String names the default as Go source does, Default(n) for a value that is none of them.
func (d Default) String() string {
	names := []string{"", "Plugin", "Templates", "Skip", "Fallthrough", "NakedReturn", "Goto", "PackageVar", "Init"}
	if d < Plugin || d > Init {
		return fmt.Sprintf("Default(%d)", int(d))
	}
	return names[d]
}

// OptOut takes the default rule off for one scope, with the reason why. Not implemented yet: Load
// ignores it.
func OptOut(rule Default, scope, reason string) Option {
	return optOutOption{rule: rule, scope: scope, reason: reason}
}

// optOutOption is what OptOut returns.
type optOutOption struct {
	rule   Default
	scope  string
	reason string
}

func (optOutOption) option() {}
