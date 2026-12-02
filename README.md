# ssca

ssca (Structure and Source Code Analysis) is a Go library for writing tests about the *shape* of
Go code rather than its behaviour. Examples: "the core packages import nothing that does I/O", "no
test calls `time.Sleep`", "every test marks its Arrange, Act and Assert phases", "this package
exports exactly these names". Each such rule is an ordinary `go test` test, so it runs with every
other test and fails the build like one.

Why it exists: the rules of the 10kpm repository, where ssca was built (its `rules/go.md` and
`rules/testing.md`), say how code must be written so that it stays testable. A rule only a
reviewer remembers is soon broken. ssca turns those rules into tests, and it is held to them
itself: its own tests apply every rule it offers to its own code.

## Getting it

ssca's module path is `d9s.ch/golang-stack/ssca`, and it stays that. Its canonical repository is
on d9s.ch (`ssh://git@d9s.ch:5507/golang-stack/ssca.git`, the remote `origin`), which the go
command cannot fetch from outside. A public mirror, <https://github.com/betabrain/ssca> (the remote
`github`), carries `main` and every release tag. A module depends on ssca by its own path and
replaces that by the mirror, at the same version in both lines:

```
require d9s.ch/golang-stack/ssca v0.0.6

replace d9s.ch/golang-stack/ssca => github.com/betabrain/ssca v0.0.6
```

Or, with a checkout of ssca beside it, by a replace with a directory, as mina does:

```
replace d9s.ch/golang-stack/ssca => ../path/to/ssca
```

ssca's `go.mod` says `go 1.27`, so a module that requires it must say at least that too.

The go command fetches a module as a zip, and refuses a zip that holds a file path
`module.CheckFilePath` of `golang.org/x/mod` rejects: an apostrophe or a colon in a file name, for
instance. So every path ssca's repository tracks is one it accepts, and a test holds every tracked
path to it (spec ADR-0022).

**For maintainers:** push `main` and every tag to both remotes, `origin` first and then `github`
(`git push origin main --tags`, then `git push github main --tags`), so that the mirror never
lacks a release `origin` has. The commit protocol in [AGENTS.md](AGENTS.md) says "push"; in this
repository that means both remotes. It is said here rather than there because that protocol is
worded alike in other repositories, which have one remote.

## Using it

A test loads a whole module, selects the units to judge, states conditions and checks them:

![Load with options and defaults, choose, select, step down and combine, state the conditions, check; or declare areas and surfaces and check the references into them](spec/diagrams/chain.svg)

```go
func Test_zsj1g32dev_CorePackagesArePure(t *testing.T) {
	t.Parallel()
	// Arrange: the core packages of rtm, a module beside this one in the 10kpm repository
	code, err := ssca.Load(ssca.Module("../rtm"))
	if err != nil {
		t.Fatal(err)
	}
	core := code.Packages().At("10kpm/rtm/trace", "10kpm/rtm/view")

	// Act
	rule := core.Must().NotImport("os", "net/...").NotCall("time.Now")

	// Assert
	rule.Check(t)
}
```

`ssca.Load()` loads the module the test runs in, found by walking up from the test's directory
to the nearest `go.mod`; `ssca.Load(ssca.Module(dir))` loads the module whose root is `dir`,
another module or a fixture module under `testdata`. Either way it loads every package of the
module with its test files, and the rule's selection chooses what to judge. `Load` takes no test:
it returns the `Code`, or the zero `Code`, on which every selection is empty, and a `LoadError`
that lists every problem, each a line, for the test to fail on (`t.Fatal(err)`) or, in a test of
a fixture that must not load, to match with `errors.As` and compare its `Problems()`. A module
is loaded once per test process and shared by every `Load` of it while its files are unchanged,
so tests that judge one module each call `Load` and pay for one load (spec ADR-0004).

`Load` type-checks the module for the host's build configuration, cgo off, unless the test
declares the configurations it is built for, one `Build(target, tags...)` each; they then
replace the host's (spec ADR-0008):

```go
code, err := ssca.Load(ssca.Build("linux/amd64"), ssca.Build("darwin/arm64", "integration"))
```

Each configuration is type-checked once, and every rule judges the union: `x_linux.go` and
`x_darwin.go` are both judged, and a violation in a file both build is reported once. A file
that no declared configuration builds, by its `//go:build` line or its `_GOOS` or `_GOARCH`
name, is refused, so no rule passes on code it never saw: `Load` fails, its `LoadError` listing
`file:1:1: no declared build configuration builds it [Unbuilt]`. Such a refusal is the first of
ssca's *defaults*, rules `Load` applies to every load; it has no opt-out, but for a generator
script, a file whose `//go:build` line is `ignore` alone, which `go run gen.go` runs and no build
includes (spec ADR-0014):

```go
code, err := ssca.Load(ssca.OptOut(ssca.Ignored, "10kpm/x/tool/gen.go", "generates the tables"))
```

The opt-out names the file by its package's import path and its name, as every opt-out names a
package by import path; the file stays in no build, so no rule reads it. It
is stale where the file has no `//go:build ignore` or a declared configuration builds it, and a
path where no file of the module lies, a directory and a file of a directory the walk skips
(testdata, a nested module) fail the `Load`. A file behind another
constraint has no opt-out: declare the configuration that builds it. The problems of a
`LoadError`, load errors and refusals alike, are sorted by file, line and column, and with
several configurations each problem of parsing or type-checking names the configurations that
found it, `(in darwin/arm64 -tags=integration; linux/amd64)`.

The other fixed defaults refuse what would give a function code no Go file shows, or reach a
declaration by no reference a rule can see, in non-test and test files alike (spec
ADR-0012), with no opt-out but for an import of `unsafe` (below). Each refusal is listed once,
however many configurations read its file, and names none of them:

| Refuses | Where | Rule |
|---|---|---|
| a file that imports `C`, read though cgo is off, not type-checked | the import | `[Cgo]` |
| assembly: `.s`, `.S`, `.sx`, whatever the constraints say of it | the file's first line | `[Assembly]` |
| another source go build hands to a tool: C, C++, Objective-C, headers, Fortran, SWIG, `.syso` | the file's first line | `[OtherSource]` |
| a `//go:linkname` directive | the directive | `[Linkname]` |
| an import of `unsafe`, blank and dot imports included | the import | `[Unsafe]` |
| a use of `reflect.Value`'s `Call`, `CallSlice`, `Method` or `MethodByName`, or `reflect.Type`'s `Method` or `MethodByName`, or of an interface's or constraint's method of the same name and signature | the method's name | `[ReflectByName]` |

`reflect.DeepEqual`, `reflect.TypeOf` and the other uses of `reflect` reach nothing by name and
load. A file or directory whose name starts with `_` or `.`, which go build ignores, and a
directory without a `.go` file are not judged.

Every test of the module, as `Tests()` selects it, in every package and under every declared
configuration, is held to the shape of a test (10kpm's `rules/testing.md`, GO-32) by fixed
defaults as well (spec ADR-0013): one test out of shape fails every `Load` of its module.

| Refuses | Where | Rule |
|---|---|---|
| a marker `// Arrange`, `// Act` or `// Assert` missing, twice or out of order, in the test's body or, for a test that runs cases, in an outermost literal it passes to `t.Run`, `f.Fuzz` or a helper that runs it as a case; a marker outside those literals | the marker, or the body that lacks it | `[AAAMarkers]` |
| an Act that is not one assignment, var declaration or call, in the body's own block beside the Assert, calling no function literal | the Act | `[OneAct]` |
| an Assert with no statement that can fail the test through its own testing value; a `return` before it; a `goto`; a deferred `recover`, or any other that a test can defer; a write of a testing value | the statement | `[Assertion]` |

A body whose markers are out of shape is refused for its markers alone: its Act and its Assert
are not judged, so one problem is reported once.

The markers are a convention the `Load` selects (spec ADR-0021). A module whose tests are written
given, when, then selects it with `Markers`, and every rule above holds as it is, under the same
rule names, with `// given` for the Arrange, `// when` for the Act and `// then` for the Assert,
lower-case:

```go
code, err := ssca.Load(ssca.Markers(ssca.GivenWhenThen))
```

```go
func TestStoreKeepsWhatItIsGiven(t *testing.T) {
	// given: an empty store
	s := store.New()

	// when
	s.Put("k", "v")

	// then
	if got := s.Get("k"); got != "v" {
		t.Errorf("Get: %q, want %q", got, "v")
	}
}
```

The refusals then name the convention's markers and phases (`no // when marker [AAAMarkers]`,
`the when phase holds 2 statements, want one [OneAct]`), and a `// Arrange`, `// Act` or
`// Assert` marker left in a test's body is refused, so that a module holds one convention. The
default, `ssca.ArrangeActAssert`, is what a `Load` without `Markers` selects; under it, a comment
that starts with given, when or then is a comment like any other. One `Markers` per `Load`: a
second one, or a `Convention` that is none of the constants, fails the `Load`.

- **What a test phase is.** `[OneAct]` wants the Act and Assert markers in the body's own block
  and reads the one statement between them; `[Assertion]` reads the statements after the Assert
  marker in the innermost block, or case clause of a `switch` or `select`, that holds it. An
  Assert "can fail" when it runs a call of a failing method of package `testing` on the test's own
  testing value, or a call that is handed that value, whatever that call does with it: the test's
  parameter, a case literal's, a name bound to one of them, or a conversion of one to a testing
  type; a wrapper such as `quiet{t}` is not the test's own, and a conversion is no call. A
  function literal's body counts only where the Assert runs it (called where it stands, or passed
  to `t.Run`, `f.Fuzz` or a helper that runs it as a case), never through a name it is bound to,
  and a `go` statement's call never counts. It also refuses a `return` that can end the test
  before its Assert, outside function literals, and a `goto`. The reading is syntactic: a guard
  that never lets the failing call run (`if false && …`) passes.
- **What is refused, not followed.** A value can reach a test by more ways than any reading
  follows, so three constructs are refused where they stand. Every `recover` in the code a test's
  binary holds is refused but one in a function literal deferred where it stands
  (`defer func() { ... recover() ... }()`), which ends its caller alone and, in a test, is
  refused at the defer: a function that calls `recover` can reach a test's `defer` by a name, a
  var, a field, an interface or a returned value. The code a test's binary holds is read as go
  test builds it: every file of the test's package and the non-test files of the module's
  packages it imports; a required module's stays out of reach. Every write of a testing value in
  a test is refused: an assignment, a range clause that assigns it, or its address taken. And a
  helper runs a case only where it calls the body it is given with the case's own testing value
  (`t.Run(name, func(t *testing.T) { body(t) })`); a helper that only names it, or calls it on
  another value, runs none.

The defaults a `Load` can opt out of refuse what good practice rules out (spec ADR-0011),
in non-test and test files alike unless the table says otherwise, each refusal naming
its `Default` constant as its rule and the scope an opt-out of it names:

| Refuses | Where | Rule | Scope |
|---|---|---|---|
| an import of `plugin` | the import | `[Plugin]` | the package, `10kpm/x/ext` |
| an import of `text/template` or `html/template` | the import | `[Templates]` | the package |
| a test that reaches `Skip`, `Skipf` or `SkipNow`, in its body or in the code it is followed into; every other skip written in the code a test's binary holds | the skip | `[Skip]` | the function, method or var it lies in, `10kpm/x/store.requireGit` |
| a `fallthrough` | the statement | `[Fallthrough]` | the function, method or var it lies in, `10kpm/x/lex.Lexer.next` |
| a `return` without results in a function or literal with named results | the return | `[NakedReturn]` | the function, method or var it lies in |
| a `goto` outside a test, whose own the test shape refuses | the statement | `[Goto]` | the function, method or var it lies in |
| a package-level var of a non-test file but a sentinel error, a compiled regexp and an embed target, and every one of a test file (GO-09); never the blank identifier | the var | `[PackageVar]` | the var, `10kpm/x/load.cache` |
| a `func init`, test files included (GO-10) | its name | `[Init]` | the package's init functions, `10kpm/x/ext.init` |
| an exported name of a non-test file, but in a package `main`, without a doc comment whose first word is its name (GO-24): a function, a method of an exported type, a type, after an optional A, An or The, a const, a var, a parenthesised group's doc comment standing for its members without one | its name | `[DocComment]` | the declaration, `10kpm/x/api.Config`, a method `10kpm/x/api.Server.Start` |
| a file whose `//go:build` line is `ignore` alone and that no declared configuration builds, a generator script (above) | its first line | `[Unbuilt]`, opted out of as `Ignored` | the file, `10kpm/x/tool/gen.go` |
| an import of `unsafe` (above), for a raw system call no wrapper offers (spec ADR-0020) | the import | `[Unsafe]` | the file, `10kpm/x/sys/proc_darwin.go` |

`ssca.OptOut(rule, scope, reason)` takes one of them off for one scope, with the reason that allows
it, and every other refusal of the rule stands:

```go
code, err := ssca.Load(ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "spec ADR-0004"))
```

An external test package is named by its path, the directory's with `_test`. An opt-out that
leaves out no refusal fails the `Load` as stale, and so does one whose scope names no package of
the module, so that no exception outlives what it excuses; a module that does not type-check is
judged by no default, and no opt-out of it is stale. A `Default` that names none of the
constants, an empty reason, a scope malformed for its rule, and two opt-outs of one rule and scope
fail the `Load` before it reads anything. A fixed default has no constant, so an opt-out of one
does not compile. An opt-out of `Unsafe` names one file, as one of `Ignored` does: every other
file's import of `unsafe` stays refused, and the file opted out is still read by every other rule. Opt-outs are no part of what the module is cached by: it is judged once per
process and configuration, and each `Load` leaves out what its own opt-outs name.

- **What a skip is reached through.** `[Skip]` follows a test into the functions of every
  package of its module that the load holds, through calls and through functions taken as values,
  and into the value a package-level var of the module is declared with
  (`var RequireTool = requireTool` in an `export_test.go`). A skip method of any interface is a
  skip, and a call through an interface value, whatever the interface (one the module declares or
  one of another package, such as `io.Closer`), is followed into every method of that name the
  module declares. It does not follow a function stored in a field, a parameter or a var by code
  the test does not reach, or assigned to a var after its declaration, a method the standard
  library calls through an interface (`fmt.Sprint(s)` calling `s.String`), or anything into a
  required module. So it does not rest on what it follows: every skip written in the code a
  test's binary holds that no test is followed into is refused once as well, by the declaration
  it lies in, and an opt-out names it by that name. A skip in a required module stays out of its
  reach.

A selection starts on the `Code` and steps down, never up: `Packages()`, then `Files()`, then
`Funcs()`, `Types()` or `Tests()`, any step skippable, each holding every unit inside the
selection, test files' included (`core.Funcs().NonTest()` for product code alone). Selectors keep
part of it, and two selections of one kind and one load combine with `a.Or(b)`, `a.And(b)` and
`a.Except(b)`:

```go
cmds := code.Packages().Inside("10kpm/rtm/cmd")
core.Or(cmds).Files().NonTest().Must().NotImport("net/...").Check(t)
code.Packages().Except(core).Tests().NameStartsWith("Fuzz").Must().MatchName(`^Fuzz_`).Check(t)
```

`Check(t)` reports one `t.Errorf` per violation, naming its `file:line:col`. A rule whose
selection matches nothing fails unless it says `AllowEmpty()` on the selection `Must()` ends: a
rule that matches nothing proves nothing. `At` and `Inside` also fail for each path that matches no
package, so a package renamed or removed fails the rule instead of falling out of it; the name
selectors are filters and fail nothing. The
test above is a much shortened form of one in the 10kpm repository, which applies ssca's rules to
every module there, what its core packages may import being an allowlist.

What it offers today:

| Units | Steps down to | Selected by | Conditions |
|---|---|---|---|
| `Packages()` | `Files()`, `Funcs()`, `Types()`, `Tests()` | `At`, `Inside` | `NotImport`, `OnlyImport`, `NotBeImportedBy`, `OnlyBeImportedBy`, `NotCall`, `NotReference`, `MatchName`, `ExportExactly` |
| `Files()` | `Funcs()`, `Types()`, `Tests()` | `Test`, `NonTest` | `NotImport`, `OnlyImport`, `NotCall`, `NotReference`, `MatchName` |
| `Funcs()` | — | `Test`, `NonTest`, `Exported`, `Unexported` | `NotCall`, `NotReference`, `BeInside`, `MatchName` |
| `Types()` | — | `Test`, `NonTest`, `Exported`, `Unexported`, `Implementing`, `NotImplementing`, `Embedding`, `NotEmbedding`, `Interfaces`, `NonInterfaces` | `Implement`, `NotImplement`, `BeInside`, `MatchName` |
| `Tests()` | — | — | `MatchName` |

Areas and their surfaces are built on the `Code` (`Area`, with `Surface`) and checked by one
rule, `code.Areas(...).Check(t)`.

Every selection also has the name selectors `NameStartsWith`, `NameEndsWith`, `NameContains` and
`NameMatches`, which read a unit's identifier (a package's name, a file's base name, a method's own
name), the set operations `Or`, `And` and `Except`, and `AllowEmpty`.

The rules ArchUnit makes standard read as one chain each (spec ADR-0015):

```go
domain := code.Packages().At("10kpm/x/domain")
domain.Must().NotBeImportedBy(code.Packages().Inside("10kpm/x/http")).Check(t)
domain.Must().OnlyBeImportedBy(code.Packages().Inside("10kpm/x/app")).Check(t)
code.Packages().Inside("10kpm/x/core").Must().NotReference("os.Args", "net/http.Request.Header").Check(t)
code.Funcs().NonTest().NameStartsWith("Must").Must().NotCall("panic").Check(t)
code.Types().NameEndsWith("Handler").Must().BeInside("10kpm/x/http").Check(t)
code.Packages().Inside("10kpm/x/persistence").Types().NonInterfaces().
	Must().Implement("10kpm/x/domain.Repository").Check(t)
```

- **Who imports.** `NotBeImportedBy(pkgs)` reports each import of a selected package by a
  package of `pkgs`, `OnlyBeImportedBy(pkgs)` each by any other package of the load, one of the
  selection included; both at the import, as `NotImport` reports one. An importer is a package's
  non-test files: a test file is none, nor is an external test package. The argument is a
  selection of the same load holding a package; an unmatched `At` or `Inside` in it fails the
  rule, and `AllowEmpty` on it is an invalid argument.
- **What code references.** `NotReference(names...)` reports every use of a declaration, read or
  written, called or not: what `NotCall` names, a package-level var, const or type
  (`"os.Args"`, `"time.Duration"`) and a struct field by its type
  (`"net/http.Request.Header"`), a promoted one included. Names resolve as `NotCall`'s do, by
  type and whether the code imports their packages or not: a local of the same name is no use,
  and a name written in another form is quoted in the form its uses have (a promoted field by the
  type that declares it). On functions, `NotCall` and `NotReference` read a selected function's
  declaration alone, its signature, body and function literals.
- **Where units lie.** `BeInside(paths...)` on functions and types reports each one outside the
  paths, read as `Inside` reads them; a unit lies in the package of its file's directory, an
  external test file's included, and a path that matches no package of the module fails the rule.
- **What types are.** `Implementing(iface)` keeps the types that implement an interface, by value
  or through their pointer, and `Implement`/`NotImplement` judge the same; `Embedding(type)` keeps
  the struct types that embed the type or a pointer to it as a field of their own and the
  interface types that embed it; `Interfaces()` keeps the interface types, constraints included.
  Each selector has its negation, and the two partition the types. A type is named by its
  package's path and its name (`"io.Reader"`), a predeclared one by its name (`"error"`); a generic
  type is judged as instantiated with its own type parameters.

### Areas and surfaces

Architecture is stated as areas and their surfaces, ports and adapters with nesting (spec
ADR-0016). An area is a named selection of packages; areas nest as a tree, read from their
packages. A surface is a named part of an area, a port: one that others use, granted to them by
name with `For`, or `Public()` for every area. A reference that crosses into an area needs a
surface of it granted to the referrer; references within one area's packages are free. Every
package of the module lies in an area, `main` in one of its own. Areas and surfaces are values
(spec ADR-0016), each built in one expression:

```go
repo := code.Packages().At("shop/domain/repo")
domain := code.Area("domain", code.Packages().Inside("shop/domain"),
	ssca.Surface("usecases", code.Packages().At("shop/domain").Types().Exported()).For("http", "cmd"),
	ssca.Surface("wiring", code.Packages().At("shop/domain").Funcs().NameStartsWith("New")).For("cmd"),
	ssca.Surface("repository", repo).For("persistence", "cmd"),
	ssca.Surface("port", repo.Types().Interfaces()).For("persistence", "cmd").ImplementedBy("persistence"),
)
persistence := code.Area("persistence", code.Packages().At("shop/persistence"),
	ssca.Surface("store", code.Packages().At("shop/persistence")).For("cmd"))
http := code.Area("http", code.Packages().At("shop/http"),
	ssca.Surface("handlers", code.Packages().At("shop/http")).For("cmd"))
cmd := code.Area("cmd", code.Packages().Inside("shop/cmd"))
code.Areas(domain, persistence, http, cmd).Check(t)
```

- **What a surface holds.** A `Packages` selection holds every exported declaration of its
  packages' non-test files, the exported fields and methods of their exported types included;
  `Types` each type with its exported fields and methods, an interface's own methods among them;
  `Funcs` each function or method; `SurfaceNames("shop/domain/repo.MaxRecords")` single vars and
  consts, which no chain selects. A declaration may lie in several surfaces, and a reference
  passes when any surface holding it is granted to the referrer.
- **What a reference is.** The use of an identifier, resolved by type, in every file, test files
  included, and in every build configuration: a call or a value, a type, a selected field or
  method, a type argument, a conversion, an assertion, a literal's key. A member promoted from an
  embedded type is referenced where it is declared, so an unexported embedded type's members need a
  surface of their own. A blank import references its package, which a surface holds through a
  `Packages` selection. A field of an unnamed struct is reached through its struct.
- **Nesting.** A reference that enters several areas needs a surface of each, granted to the
  referrer; a grant to an area covers the areas nested in it, and a reference from a nested area
  into its parent is within the parent.
- **Every package in an area.** A package of the module in no area of the rule is refused at its
  first file, `package shop/report is in no area [Areas]`, its external test package with it, and
  its references are not judged; a catch-all area, `code.Packages().Except(...)`, may hold what no
  other area does. No name exists for the packages in no area.
- **Closed surfaces.** Every type a surface's declarations reach, through a signature, a
  receiver, a constraint, a var's or field's type or what a type is defined as, lies outside the
  area, in the surface, or in a surface open to every user of it: `func New() *impl` on a surface
  without `impl` is refused at `New`.
- **Driven ports.** `ImplementedBy("persistence")` on the port requires each interface of the surface
  to have a type of `persistence`'s non-test files implementing it, by value or through its
  pointer (`[ImplementedBy]`); the surface must hold interfaces alone.
- **`internal/`.** A surface whose package lies under an `internal` directory one of its users
  cannot import is refused, a contradiction of Go's own rule.
- **Cycles.** No two sibling areas, nested directly in one area or in none, may reach each other
  by the references that pass through their surfaces; a cycle is reported once, naming its areas
  and each edge at its first reference. `code.Areas(...).AllowCycle(core, cmd, "decision …")`
  leaves the references between two siblings out, and fails as stale once they form no cycle.
- **Values.** `For`, `Public` and `ImplementedBy` return a new surface and leave the receiver as
  it was, so one surface given to two areas is a copy in each; `AllowCycle` takes the areas
  themselves, matched by name.
- **Invalid arguments.** Two areas of the same packages or of one name, two that overlap without
  nesting, an area or surface without a name or of nothing, the zero `Area` or `AreaSurface`, a
  surface with neither `For` nor `Public` or with both, a grant or `ImplementedBy` naming no area
  given to the rule, a surface holding a declaration outside its area, and a parent's surface
  holding a nested area's declaration off that area's surfaces fail the rule.

The package documentation (`go doc d9s.ch/golang-stack/ssca`) describes each.

## Inside

- `ssca` (the public package) holds the API alone, delegating to `internal/engine`: `chain` (the
  rule chains), `rules` (the conditions, the defaults and the test shape) and `arch` (areas and
  surfaces), areas that ssca holds itself to with its own `Areas` (spec ADR-0019).
  `internal/model` is the plain model of loaded code; `internal/load` is the only part that reads
  files.
- Loading uses only the standard library: `go/build` picks the files for each build
  configuration (cgo off), `go/parser` parses them and `go/types` type-checks them, the standard
  library from Go's own source. The targets a `Build` may name are those `go tool dist list`
  lists for the dev shell's Go, kept as data, since ssca runs no program.
- Every condition is tested on a pair of small fixture modules under `testdata/conditions/`: one
  that keeps the rule and one that breaks it, each keeping every default so that it loads and
  only the condition fires. A default is tested on a fixture module that breaks it, whose
  `LoadError` the test compares line by line, beside one that loads. A checker that is only shown
  good code proves nothing.
- A test's id in its name is not one of ssca's rules: this repository pairs its own tests with
  its spec by `make paired`.

## Spec

ssca's requirements, acceptance criteria and decisions are in [`spec/`](spec/main.typ), written
in Typst: the source of truth for its behaviour, API and design. `make spec` renders its diagrams
and compiles `spec/ssca-spec.pdf`. Each criterion has an id, and every test is named
`Test_<id>_Name` after the one criterion it verifies. The `spec ADR-NNNN` this file cites are the
spec's decision records. How to work in this repository, from spec to code, is in
[AGENTS.md](AGENTS.md). The records of the 10kpm repository that ssca was built under, with the
map from their ids to the spec's, are kept as history in [`docs/10kpm-rtm/`](docs/10kpm-rtm/).

## Limits

- **Dependencies are opaque.** A package of a module that `go.mod` requires is not read
  (spec ADR-0003): the module's code loads, and every rule judges it, but what it takes from
  a dependency carries no type, so no condition can name a dependency's function or see a call of
  one. The members a type gains from a dependency's type it embeds carry no type either: a
  selector naming one, or the type's use as an interface value, loads unjudged, even where
  `go build` would find the member missing. So does every undefined name in a file that
  dot-imports a dependency, which may declare it. An import of a dependency that its file uses
  nothing of fails the load, as `go build` fails it. A file that imports a module `go.mod` does
  not require fails the load.
- **What `go build` rejects is matched, not run.** Load runs no program, so it makes `go build`'s
  own checks itself: malformed import paths, by the rules of `golang.org/x/mod`; imports of a
  program; functions without a body, but one a `//go:wasmimport` directive imports, since the
  assembly and the `//go:linkname` that could supply one are refused; import paths that differ
  only in case, told from the paths loaded, as `go` tells them.
- **The standard library and the loaded modules stay in memory.** The standard library is
  type-checked once per test process and build configuration, and each module once per
  configuration while its files are unchanged, and both are shared by every `Load` (spec
  ADR-0004): the one package-level var of ssca besides
  sentinel errors and regexps, by the owner's choice. The `[PackageVar]` default refuses it like
  any other var; every `Load` of ssca opts out of it where it is written, with
  `OptOut(PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "spec ADR-0004")`.
- **A change is told by size, mode and modification time.** Every `Load` walks the module and
  reads those of each file; a rewrite that keeps all three, within the file system's granularity,
  gets the earlier load. So does a change to a package in a directory the walk skips (`_x`,
  `testdata`) that a walked package imports.
- **A broken package fails the whole module.** A package anywhere in the module that does not
  parse or type-check fails every `Load` of it, also for a rule that judges other packages.
- **What a configuration builds is go/build's reading of it.** A declared target other than the
  host's takes the experiments Go enables by default for it and no architecture feature level
  (`amd64.v3` and the like), which `go/build` gives only for the host. cgo is off in every
  configuration, so a file that imports `C` is never built: it is read and refused instead.
- **What reaches code through reflect is read by type.** A use of one of the refused methods is
  told by the type that declares it, so an alias, a method value, a method expression and a
  method promoted from an embedded `reflect.Value` are refused; so is a method of an interface or
  constraint with the same name and signature, which a reflect value can stand behind. A reflect
  value passed on through a method of another name, or into a required module, which stays
  opaque, is not followed.
