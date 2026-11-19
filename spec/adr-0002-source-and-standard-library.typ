#import "lib.typ": ac, acref, adr

== ADR-0002 · Load type-checks from source with the standard library <adr-0002>
#strong[Status:] accepted; amended by #adr("0003") and #adr("0004")

#strong[Context.] `golang.org/x/tools/go/packages` is the usual loader, but a third-party
module, and the go command (`go list -export`) is an external program. ssca is to need neither.

#strong[Decision.] `internal/load` walks the module's directories itself, from its root, picks
files with `go/build` for each build configuration the Load declares, the host's by default (cgo
disabled, the configuration's GOOS, GOARCH and tags, the release's tags), parses with `go/parser`
and type-checks with `go/types`.
- A `.go` file that imports `C` and that the configuration's constraints build is kept from
  `go/build`, which would leave it out with cgo off or, for a test file, fail on it, and parsed
  for the position of that import alone, which is refused (#adr("0012")).
- Imports of the module resolve to its directories, except a directory inside a nested module,
  which belongs to another module. Imports of the standard library are type-checked from GOROOT's
  source with function bodies ignored.
- Every import of a module file obeys Go's rule for internal packages, and what else `go build`
  rejects in the packages it builds fails the load too: a malformed import path, checked before
  anything is read for it; an import of a program from another directory; a function without a
  body, but one a `//go:wasmimport` directive imports; and two import paths that differ only in
  case.
- A package with in-package test files is checked once with them, and its external test package
  against that variant, as `go test` builds them: a package of the module that the external test
  imports and that imports the package under test, directly or not, is checked anew against the
  variant for the external test.
- Imports from a module that `go.mod` does not require are not supported; the packages of a
  required module are opaque (#adr("0003")).

#strong[Consequences.] No dependency and no subprocess. The standard library is read and
type-checked once per process and shared by every Load (#adr("0004")). A module with dependencies
loads with their packages opaque (#adr("0003")): what it takes from them carries no type. A file
that imports `C` is not invisible to the rules: it is refused, as are assembly and the other
sources `go build` hands to another tool (#adr("0012")), so that no function has a body the rules
cannot read and `go build`'s exceptions for a missing body beside them are gone. A file that the
build constraints of every declared configuration exclude, a file for another GOOS or GOARCH or
behind a tag such as `integration`, is refused rather than left out (#adr("0008")): the rules
judge what the declared configurations build, the same on every host once a test declares them.
The packages an external test reaches through the package under test are type-checked twice, as
`go test` compiles them twice.

`go build`'s own checks are matched one by one, not by running it: the import path rules are
those of `golang.org/x/mod`, copied, and a case collision is told from the import paths of the
packages loaded, as go tells it, so that a file system that ignores case loads a directory
imported by two spellings as two packages and fails, and one imported by a single wrong spelling
loads, as `go build` loads it. A package of the module that the load reaches only through an
import, in a directory its walk skips, is judged by its non-test files for an import of a program
and a missing body, as go builds it; its test files are still parsed, and a syntax error or a
forbidden internal import in one fails the load.

#strong[Meets.] ssca needs only the standard library; ssca is cgo-free
(#link(<requirements>)[Requirements]). Its criteria are in
#link(<crit-adr-0002>)[the acceptance criteria].
