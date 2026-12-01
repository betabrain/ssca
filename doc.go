// Package ssca (Structure and Source Code Analysis) lets ordinary unit tests check the structure of
// Go code. A test loads a whole module and states rules over it as chains that read like
// sentences:
//
//	code, err := ssca.Load()
//	if err != nil {
//		t.Fatal(err)
//	}
//	core := code.Packages().Inside("10kpm/rtm/trace")
//	core.Files().NonTest().Must().NotImport("os", "net/...").Check(t)
//	code.Files().Test().Must().NotCall("time.Sleep", "os.Setenv").Check(t)
//	code.Packages().Except(core).Tests().Must().MatchName("^Test_").Check(t)
//
// Load loads the module the test runs in, or with Module(dir) the module whose root is dir, every
// package of it with its test files, for the host's build configuration or for each one a
// Build(target, tags...) declares, judging the union; it takes no test and returns the Code, or a
// LoadError listing every problem and every refusal of its defaults: a file no declared
// configuration builds, but a generator script behind //go:build ignore that OptOut(Ignored, file,
// reason) names, a file importing C, assembly and the other sources go build hands to
// another tool, //go:linkname, unsafe, but in a file that OptOut(Unsafe, file, reason) names, calls
// through reflect by name, and every test out of the
// shape of GO-32, its markers, its one Act and an Assert that can fail. The markers are // Arrange,
// // Act and // Assert, unless Markers(GivenWhenThen) selects // given, // when and // then for the
// same rules. Its other defaults, plugin,
// the template packages, skips, fallthrough, naked returns, goto outside tests, package-level vars
// beyond GO-09's, func init and an exported name without a doc comment that starts with its name,
// a Load takes off for one scope each with OptOut(rule, scope,
// reason), naming a Default; an opt-out that excuses nothing fails the Load. A chain starts on the
// loaded Code (Packages, Files, Funcs, Types, Tests) and steps down only, Packages to Files to Funcs, Types or Tests, any step skippable, each step
// holding every unit inside the selection, test files' included. Selectors keep part of a selection: At and
// Inside by package path, failing the rule for a path that matches nothing; Test and NonTest,
// Exported and Unexported; and the name selectors. Or, And and Except combine two selections of one
// kind and one load; Implementing, Embedding and Interfaces, each with its negation, keep types by
// what they are. Must() switches to conditions: on imports, who imports a package as well
// (NotBeImportedBy, OnlyBeImportedBy); on uses, of functions (NotCall) and of any declaration
// (NotReference); where functions and types lie (BeInside); what types implement (Implement,
// NotImplement); names; the exported surface. Areas state an architecture beside the chains, as
// values built in one expression: Code.Area(name, pkgs, surfaces...) builds a named selection of
// packages with its surfaces, the areas nesting as a tree read from their packages;
// Surface(name, selections...) a named part of an area, granted with For(names...), naming areas by
// name, or Public; and code.Areas(areas...).Check(t) refuses every package in no area, every
// reference that crosses into an area off the surfaces granted to the referrer, at every area it
// enters, every surface that is not closed, every interface of a surface that the area its
// ImplementedBy names does not implement, and every cycle between sibling areas but those
// AllowCycle allows.
// Check(t) reports: one t.Errorf per
// violation, naming its file:line:col. A rule whose selection is empty fails unless the selection
// Must() ends says AllowEmpty(), because a rule that matches nothing proves nothing.
//
// Loading uses only the standard library: go/build picks the files for each build configuration
// (cgo disabled), go/parser parses them and go/types type-checks them, the standard library from
// GOROOT's source. The standard library is checked once per process and configuration, and each
// module once per configuration while its files are unchanged; both are shared by every Load. A
// package of a module that go.mod requires is opaque: it is read from nowhere, and what the module
// takes from it carries no type. Imports from any other module are not supported: a file, a test
// file included, that imports one, a nested module's included, fails the load, as does an import
// of an internal package that Go's rule forbids. ssca judges code shape; a test's ID in its name
// is linkage, which rtm check decides.
package ssca
