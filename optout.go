package ssca

import (
	"fmt"
	"go/token"
	"path"
	"strconv"
	"strings"

	"10kpm/ssca/internal/load"
)

// Default is a default of Load that a Load can opt out of for a scope, with OptOut (backlog
// p2gq65hw). A fixed default, such as the test shape, has no constant, so no opt-out of it
// compiles. The zero value is none of them.
type Default int

// The defaults a Load can opt out of, each named in its refusals by its constant's name.
const (
	// Plugin refuses an import of plugin, which loads code no rule reads. Its scope is a package,
	// by its import path.
	Plugin Default = iota + 1
	// Templates refuses an import of text/template or html/template, whose templates reach
	// methods by name. Its scope is a package, by its import path.
	Templates
	// Skip refuses a test that reaches Skip, Skipf or SkipNow, in its body or in the code it is
	// followed into, and every other skip written in the code its binary holds. Its scope is the
	// function, method or package-level var the skip lies in, by name.
	Skip
	// Fallthrough refuses a fallthrough statement. Its scope is the function, method or
	// package-level var it lies in, by name.
	Fallthrough
	// NakedReturn refuses a return without results in a function with named results. Its scope is
	// the function, method or package-level var it lies in, by name.
	NakedReturn
	// Goto refuses a goto outside a test, where the test shape refuses it. Its scope is the
	// function, method or package-level var it lies in, by name.
	Goto
	// PackageVar refuses a package-level var of a non-test file but a sentinel error, a compiled
	// regexp and an embed target, and every package-level var of a test file, as GO-09 has them;
	// the blank identifier is never refused. Its scope is the var, by name.
	PackageVar
	// Init refuses a func init, test files included, as GO-10 has it. Its scope is the init
	// functions of a package, path.init.
	Init
	// DocComment refuses an exported name of a non-test file, but in a package main, without a doc
	// comment that starts with its name (GO-24): a function, a method of an exported type, a type,
	// whose comment may start with A, An or The, a const and a var, a parenthesised group's doc
	// comment standing for the specs without one. Its scope is the declaration, by name, path.Name,
	// a method as path.Type.Name.
	DocComment
	// Ignored takes off the fixed refusal of a file no declared configuration builds ([Unbuilt])
	// for a file whose build constraint is //go:build ignore, the expression ignore alone, as a
	// generator script that go run runs has it: the file is in no build, so no rule reads it. Its
	// scope is the file, by its clean, slash-separated path relative to the module's root
	// ("tool/gen.go"). A file that another constraint leaves out stays refused, with no opt-out.
	Ignored
)

// String names the default as Go source does, Default(n) for a value that is none of them.
func (d Default) String() string {
	switch d {
	case Plugin:
		return "Plugin"
	case Templates:
		return "Templates"
	case Skip:
		return "Skip"
	case Fallthrough:
		return "Fallthrough"
	case NakedReturn:
		return "NakedReturn"
	case Goto:
		return "Goto"
	case PackageVar:
		return "PackageVar"
	case Init:
		return "Init"
	case DocComment:
		return "DocComment"
	case Ignored:
		return "Ignored"
	default:
		return fmt.Sprintf("Default(%d)", int(d))
	}
}

// OptOut takes the default rule off for one scope, with the reason why, a decision or a backlog
// entry: the refusals of rule in scope are left out of the Load, and every other refusal of rule
// stands. The scope is the rule's own unit: a package by its import path for Plugin and Templates
// ("10kpm/x/ext"); a function or package-level var by its package's import path and its name joined
// by a dot for Skip, Fallthrough, NakedReturn and Goto ("10kpm/x/store.requireGit"), a method with
// its receiver's type between them ("10kpm/x/lex.Lexer.next"); a var so named for PackageVar
// ("10kpm/x/load.cache"); a package's init functions, path.init, for Init; and a declaration by
// name for DocComment, a function, type, const or var as path.Name ("10kpm/x/api.Config"), a method
// as path.Type.Name; and a file by its clean, slash-separated path relative to the module's root
// for Ignored ("tool/gen.go"), a path outside the root being malformed. An external test package is
// named by its path, the directory's with _test. A Default that names none of the constants, an
// empty or blank reason, a scope malformed for its rule's unit, and two OptOuts of one rule and
// scope fail the Load, reading nothing; an OptOut whose scope names no package of the module, one of
// Ignored whose scope names no file of a directory the Load walks, a missing file, a directory or a
// file of testdata or a nested module, and one that leaves out no refusal, stale, fail it too, so
// that no exception outlives what it excuses.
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

// renderOptOut renders an OptOut as written.
func renderOptOut(o optOutOption) string {
	return "OptOut(" + o.rule.String() + ", " + strconv.Quote(o.scope) + ", " + strconv.Quote(o.reason) + ")"
}

// excuse returns the opt-out as the loader reads it, or why it is invalid.
func (o optOutOption) excuse() (load.OptOut, string) {
	text := renderOptOut(o)
	var paths []string
	var problem string
	switch o.rule {
	case Plugin, Templates:
		paths = []string{o.scope}
		if !isPath(o.scope) {
			problem = "a package, named by its import path"
		}
	case Skip, Fallthrough, NakedReturn, Goto:
		paths = funcPaths(o.scope)
		if !validFuncName(o.scope) {
			problem = "a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name"
		}
	case PackageVar:
		v, ok := parseVarName(o.scope)
		paths = []string{v.path}
		if !ok {
			problem = "a var, named by its package's import path and its name joined by a dot, path.name"
		}
	case Init:
		v, ok := parseVarName(o.scope)
		paths = []string{v.path}
		if !ok || v.name != "init" {
			problem = "the init functions of a package, named path.init"
		}
	case DocComment:
		paths = funcPaths(o.scope)
		if !validFuncName(o.scope) {
			problem = "a declaration, named by its package's import path and its name joined by a dot, path.Name, a method as path.Type.Name"
		}
	case Ignored:
		if !isModuleFile(o.scope) {
			problem = "a file of the module, named by its clean, slash-separated path relative to the module's root"
		}
	default:
		return load.OptOut{}, "no default a Load can opt out of: name one of the Default constants"
	}
	switch {
	case problem != "":
		return load.OptOut{}, fmt.Sprintf("invalid scope %q: %s opts out for %s", o.scope, o.rule, problem)
	case strings.TrimSpace(o.reason) == "":
		return load.OptOut{}, "an empty reason"
	}
	return load.OptOut{Rule: o.rule.String(), Scope: o.scope, Paths: paths, Text: text}, ""
}

// isModuleFile reports whether scope names a file below the module's root by its path relative to
// the root, slash-separated and as path.Clean leaves it: not empty, not the root itself, not
// absolute, not outside the root, and holding no backslash, which would name a separator on one
// system and a character of a name on another.
func isModuleFile(scope string) bool {
	switch {
	case scope == "", scope == ".", scope == "..", path.IsAbs(scope), strings.HasPrefix(scope, "../"), strings.Contains(scope, `\`):
		return false
	default:
		return path.Clean(scope) == scope
	}
}

// funcPaths returns the import paths a function's name may name its package by: before its last
// dot, and before the dot before that, where a method's receiver type stands between them.
func funcPaths(name string) []string {
	path, _, found := cutLastDot(name)
	if !found {
		return nil
	}
	paths := []string{path}
	if outer, typeName, ok := cutLastDot(path); ok && token.IsIdentifier(typeName) {
		paths = append(paths, outer)
	}
	return paths
}
