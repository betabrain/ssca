package ssca

import "d9s.ch/golang-stack/ssca/internal/engine/rules"

// Default is a default of Load that a Load can opt out of for a scope, with OptOut (spec
// ADR-0011). A fixed default, such as the test shape, has no constant, so no opt-out of it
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
	// scope is the file, by its package's import path and its name joined by a slash
	// ("10kpm/x/tool/gen.go"). A file that another constraint leaves out stays refused, with no opt-out.
	Ignored
	// Unsafe refuses an import of unsafe, which reaches memory past the types rules read, in
	// non-test and test files alike (spec ADR-0020). Its scope is the file, named as for Ignored
	// ("10kpm/x/sys/proc_darwin.go"): every other file's import of unsafe stays refused.
	Unsafe
)

// String names the default as Go source does, Default(n) for a value that is none of them.
func (d Default) String() string { return rules.Default(d).String() }

// OptOut takes the default rule off for one scope, with the reason why, a decision or a backlog
// entry: the refusals of rule in scope are left out of the Load, and every other refusal of rule
// stands. The scope is the rule's own unit: a package by its import path for Plugin and Templates
// ("10kpm/x/ext"); a function or package-level var by its package's import path and its name joined
// by a dot for Skip, Fallthrough, NakedReturn and Goto ("10kpm/x/store.requireGit"), a method with
// its receiver's type between them ("10kpm/x/lex.Lexer.next"); a var so named for PackageVar
// ("10kpm/x/load.cache"); a package's init functions, path.init, for Init; and a declaration by
// name for DocComment, a function, type, const or var as path.Name ("10kpm/x/api.Config"), a method
// as path.Type.Name; and a file by the import path of its directory's package and its name joined
// by a slash for Ignored ("10kpm/x/tool/gen.go") and Unsafe ("10kpm/x/sys/proc_darwin.go"), a file
// at the module's root by the module's path ("10kpm/x/gen.go"). An external test package is
// named by its path, the directory's with _test. A Default that names none of the constants, an
// empty or blank reason, a scope malformed for its rule's unit, and two OptOuts of one rule and
// scope fail the Load, reading nothing; an OptOut whose scope names no package of the module, one of
// Ignored or Unsafe whose scope names no file of a directory the Load walks, a missing file, a
// directory or a file of testdata or a nested module, and one that leaves out no refusal, stale,
// fail it too, so that no exception outlives what it excuses.
func OptOut(rule Default, scope, reason string) Option {
	return option{rules.OptOut(rules.Default(rule), scope, reason)}
}
