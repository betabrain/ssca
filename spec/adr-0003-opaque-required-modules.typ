#import "lib.typ": ac, acref, adr

== ADR-0003 · The packages of required modules are opaque <adr-0003>
#strong[Status:] accepted; amends #adr("0002")

#strong[Context.] ssca loaded only the standard library and the module itself, so a module that
requires another failed the load: a module that requires a git library and an SQLite driver, or a
test module that requires the modules it tests, kept no structure rule at all. #adr("0002") left
this to a later step that would resolve the dependencies from the module cache.

#strong[Decision.] `internal/load` reads the module paths that `go.mod` requires, from require
lines and from require blocks. An import of a path that is neither of the module nor of the
standard library and that lies in a required module resolves to an opaque package: an empty
package, for which Load reads no file, named as goimports assumes a package is named: the last
element of the path that is not a major version (`v2`, `v3`, ...), without a `go-` prefix, cut at
its first character that cannot be in an identifier (`github.com/go-git/go-git/v6` is `git`,
`gopkg.in/yaml.v3` is `yaml`).
- `go/types` reports such an import as broken and treats the package as fake: every name the
  module takes from it is left without a type and reports nothing. The loader drops that one
  report, by its position at the import's path, and keeps every other error.
- A replace directive changes nothing: the module it names is required, and opaque, like any
  other. An import of a module that `go.mod` does not require fails the load.
- A type of the module that embeds a type of an opaque package, directly or through other
  embedded fields, has members the loader cannot see: `go/types` reports a selector on such a type
  that names no member it declares as undefined, and the type's use as a value of an interface as
  missing the interface's methods. The loader drops those two reports, and only those, when the
  type at their position embeds an opaque type: the selector is left without a type, as every
  name taken from an opaque package is, and the assignment stands.

#strong[Consequences.] Modules with dependencies load, and every rule over their own code holds
as it does for any other module: imports, the uses of the standard library and of the module's
own functions, package-level vars, init, names, tests and their markers. What comes from a
required module carries no type: `NotCall` cannot name one of its functions (an invalid
argument), a call of one is never reported, a method called on one of its values is not resolved,
and a var initialised from one is of no allowed kind.
- A package whose name differs from the assumed one, imported without a name of its own, leaves
  its uses undefined, and the load fails at them, naming their positions; such an import is
  written with its name. goimports' rule takes any `v` and number for a version, `v0`, `v1` and
  `v01` included.
- A file that dot-imports an opaque package loads: the reports of undefined names in it are
  dropped, since the package may declare them, so a misspelt name in such a file loads where
  `go build` would fail.
- `go/types` marks a fake package used, so an unused import of an opaque package would load; the
  loader looks for a use of the import's name in its file itself and fails the load without one,
  as `go build` does. A dot import's use cannot be told, and loads.
- A member promoted from an opaque embedded type carries no type either: a call of it is never
  reported, and a misspelt member of such a type, or an interface it does not satisfy, loads
  where `go build` would fail; the type-checker's other errors at those positions, a mismatch with
  a type that is no interface among them, still fail the load.

#strong[Rejected.] Type-checking the required modules from the module cache, as #adr("0002")
foresaw: it reads the user's module cache from a test, needs the versions resolved as go resolves
them, and type-checks large dependencies on every Load, for rules that name only the standard
library and the module's own code. Following only the replace directives that name local
directories, which loads some modules but not those with published dependencies. Giving the
opaque package's names types of their own, which needs the required module's declarations; and
dropping every error that mentions such a type, which would hide real errors of the module's own
code.

#strong[Meets.] ssca needs only the standard library (#link(<requirements>)[Requirements]). Its
criteria are in #link(<crit-adr-0003>)[the acceptance criteria].
