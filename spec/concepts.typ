#import "lib.typ": ac, acref, adr

= Concepts <concepts>
How ssca works as a whole. Each behaviour named here is stated exactly by a criterion of the
#link(<acceptance>)[acceptance criteria], and each choice is argued in a #link(<decisions>)[decision
record].

#figure(
  image("diagrams/chain.svg", width: 100%),
  caption: [Load with options and defaults; choose, select, step down and combine; state the
    conditions; check. Or declare areas and surfaces and check the references into them.],
)

== A rule, step by step
A test loads a whole module, selects the units to judge, states conditions and checks them:

```go
func Test_a1b2c3d4e5_CorePackagesArePure(t *testing.T) {
	t.Parallel()
	// Arrange: the core packages of a module beside this one
	code, err := ssca.Load(ssca.Module("../shop"))
	if err != nil {
		t.Fatal(err)
	}
	core := code.Packages().At("shop/domain", "shop/rules")

	// Act
	rule := core.Must().NotImport("os", "net/...").NotCall("time.Now")

	// Assert
	rule.Check(t)
}
```

- *Load* (#adr("0007")). `ssca.Load()` loads the module the test runs in, found by walking up
  from the test's directory to the nearest `go.mod`; `ssca.Load(ssca.Module(dir))` loads the
  module whose root is `dir`. Either way it loads every package of the module with its test files,
  and the rule's selection chooses what to judge. `Load` takes no test: it returns the `Code`, or
  the zero `Code`, on which every selection is empty, and a `LoadError` that lists every problem,
  each a line, for the test to fail on (`t.Fatal(err)`) or, in a test of a fixture that must not
  load, to match with `errors.As` and compare its `Problems()`.
- *Select* (#adr("0009")). A selection starts on the `Code` and steps down, never up:
  `Packages()`, then `Files()`, then `Funcs()`, `Types()` or `Tests()`, any step skippable, each
  holding every unit inside the selection, test files' included (`core.Funcs().NonTest()` for
  product code alone). Selectors keep part of it, and two selections of one kind and one load
  combine with `a.Or(b)`, `a.And(b)` and `a.Except(b)`.
- *Conditions* follow `Must()`, joined by and (#adr("0006")).
- *Check* reports one `t.Errorf` per violation, naming its `file:line:col` (#adr("0005")). A rule
  whose selection matches nothing fails unless it says `AllowEmpty()` on the selection `Must()`
  ends: a rule that matches nothing proves nothing. `At` and `Inside` also fail for each path that
  matches no package, so a package renamed or removed fails the rule instead of falling out of it;
  the name selectors are filters and fail nothing.

#figure(
  // At most the page's width and nearly its height: the sequence diagram is taller than wide.
  image("diagrams/load.svg", width: 100%, height: 23cm, fit: "contain"),
  caption: [How ssca loads a module and checks a rule.],
)

== What a load reads
Load type-checks the code the way `go test` builds it (#adr("0002")): each package, then with its
in-package test files, then its external test package against that. The module's own imports are
checked from source, with bodies; the standard library from GOROOT's source, without bodies, once
per test process and shared by every Load, as is each module while its files are unchanged
(#adr("0004")). A package of a module that `go.mod` requires resolves to an empty, opaque package:
the module's own code type-checks and every rule judges it, but what it takes from the dependency
carries no type (#adr("0003")).

A Load is for the host's build configuration, cgo off, unless the test declares the
configurations it is built for, one `Build(target, tags...)` each; they then replace the host's
(#adr("0008")):

```go
code, err := ssca.Load(ssca.Build("linux/amd64"), ssca.Build("darwin/arm64", "integration"))
```

Each configuration is type-checked once, and every rule judges the union: `x_linux.go` and
`x_darwin.go` are both judged, and a violation in a file both build is reported once.

== Defaults
A default is a rule `Load` applies to every load (#adr("0011")). Its refusals are problems of the
`LoadError`, `file:line:col: detail [Rule]`, sorted with the load errors by file, line and column.

The fixed defaults have no opt-out. A file that no declared configuration builds, by its
`//go:build` line or its `_GOOS` or `_GOARCH` name, is refused (`[Unbuilt]`), but for a generator
script (#adr("0014")). What would give a function code no Go file shows, or reach a declaration by
no reference a rule can see, is refused in non-test and test files alike (#adr("0012")), with no
opt-out but for an import of `unsafe`, which `OptOut(Unsafe, file, reason)` takes off for one file,
named as `Ignored` names one (#adr("0020")):

#table(
  columns: (1fr, auto, auto),
  table.header([*Refuses*], [*Where*], [*Rule*]),
  [a file that imports `C`, read though cgo is off, not type-checked], [the import], [`[Cgo]`],
  [assembly: `.s`, `.S`, `.sx`, whatever the constraints say of it], [the file's first line],
  [`[Assembly]`],
  [another source `go build` hands to a tool: C, C++, Objective-C, headers, Fortran, SWIG,
    `.syso`], [the file's first line], [`[OtherSource]`],
  [a `//go:linkname` directive], [the directive], [`[Linkname]`],
  [an import of `unsafe`, blank and dot imports included, but in a file an opt-out of `Unsafe`
    names (#adr("0020"))], [the import], [`[Unsafe]`],
  [a use of `reflect.Value`'s `Call`, `CallSlice`, `Method` or `MethodByName`, or `reflect.Type`'s
    `Method` or `MethodByName`, or of an interface's or constraint's method of the same name and
    signature], [the method's name], [`[ReflectByName]`],
)

Every test of the module, as `Tests()` selects it, in every package and under every declared
configuration, is held to the shape of a test by fixed defaults as well (#adr("0013")): one test
out of shape fails every Load of its module.

#table(
  columns: (1fr, auto, auto),
  table.header([*Refuses*], [*Where*], [*Rule*]),
  [a marker `// Arrange`, `// Act` or `// Assert` missing, twice or out of order, in the test's
    body or, for a test that runs cases, in an outermost literal it passes to `t.Run`, `f.Fuzz`
    or a helper that runs it as a case; a marker outside those literals],
  [the marker, or the body that lacks it], [`[AAAMarkers]`],
  [an Act that is not one assignment, var declaration or call, in the body's own block beside the
    Assert, calling no function literal], [the Act], [`[OneAct]`],
  [an Assert with no statement that can fail the test through its own testing value; a `return`
    before it; a `goto`; a deferred `recover`, or any other that a test can defer; a write of a
    testing value], [the statement], [`[Assertion]`],
)

A body whose markers are out of shape is refused for its markers alone: its Act and its Assert
are not judged, so one problem is reported once.

The markers are a convention the Load selects (#adr("0021")): `// Arrange`, `// Act` and
`// Assert` by default, or, with `Markers(GivenWhenThen)`, `// given`, `// when` and `// then`,
lower-case, the when phase judged as the Act and the then phase as the Assert, under the same rule
names. Under `GivenWhenThen`, a marker of `ArrangeActAssert` in a test's body is refused as
`[AAAMarkers]`; under the default, given, when and then are no markers.

The defaults a Load can opt out of refuse what good practice rules out, in non-test and test files
alike unless the table says otherwise, each refusal naming its `Default` constant as its rule and
the scope an opt-out of it names:

#table(
  columns: (2fr, auto, auto, 1.4fr),
  table.header([*Refuses*], [*Where*], [*Rule*], [*Scope*]),
  [an import of `plugin`], [the import], [`[Plugin]`], [the package, `m/ext`],
  [an import of `text/template` or `html/template`], [the import], [`[Templates]`], [the package],
  [a test that reaches `Skip`, `Skipf` or `SkipNow`; every other skip written in the code a
    test's binary holds], [the skip], [`[Skip]`], [the function, method or var it lies in,
    `m/store.requireGit`],
  [a `fallthrough`], [the statement], [`[Fallthrough]`], [the function, method or var,
    `m/lex.Lexer.next`],
  [a `return` without results in a function or literal with named results], [the return],
  [`[NakedReturn]`], [the function, method or var],
  [a `goto` outside a test, whose own the test shape refuses], [the statement], [`[Goto]`],
  [the function, method or var],
  [a package-level var of a non-test file but a sentinel error, a compiled regexp and an embed
    target, and every one of a test file; never the blank identifier], [the var],
  [`[PackageVar]`], [the var, `m/load.cache`],
  [a `func init`, test files included], [its name], [`[Init]`], [the package's init functions,
    `m/ext.init`],
  [an exported name of a non-test file, but in a package `main`, without a doc comment whose
    first word is its name], [its name], [`[DocComment]`], [the declaration, `m/api.Config`,
    `m/api.Server.Start`],
  [a file whose `//go:build` line is `ignore` alone and that no declared configuration builds],
  [its first line], [`[Unbuilt]`, opted out of as `Ignored`], [the file, `m/tool/gen.go`],
)

`ssca.OptOut(rule, scope, reason)` takes one of them off for one scope, with the reason that
allows it, and every other refusal of the rule stands:

```go
code, err := ssca.Load(ssca.OptOut(ssca.PackageVar,
	"d9s.ch/golang-stack/ssca/internal/load.stdlibs", "spec ADR-0004"))
```

An opt-out that leaves out no refusal fails the Load as stale, and so does one whose scope names
no package of the module, so that no exception outlives what it excuses.

== Conditions
#table(
  columns: (auto, auto, 1fr, 1fr),
  table.header([*Units*], [*Steps down to*], [*Selected by*], [*Conditions*]),
  [`Packages()`], [`Files()`, `Funcs()`, `Types()`, `Tests()`], [`At`, `Inside`],
  [`NotImport`, `OnlyImport`, `NotBeImportedBy`, `OnlyBeImportedBy`, `NotCall`, `NotReference`,
    `MatchName`, `ExportExactly`],
  [`Files()`], [`Funcs()`, `Types()`, `Tests()`], [`Test`, `NonTest`],
  [`NotImport`, `OnlyImport`, `NotCall`, `NotReference`, `MatchName`],
  [`Funcs()`], [--], [`Test`, `NonTest`, `Exported`, `Unexported`],
  [`NotCall`, `NotReference`, `BeInside`, `MatchName`],
  [`Types()`], [--], [`Test`, `NonTest`, `Exported`, `Unexported`, `Implementing`,
    `NotImplementing`, `Embedding`, `NotEmbedding`, `Interfaces`, `NonInterfaces`],
  [`Implement`, `NotImplement`, `BeInside`, `MatchName`],
  [`Tests()`], [--], [--], [`MatchName`],
)

Every selection also has the name selectors `NameStartsWith`, `NameEndsWith`, `NameContains` and
`NameMatches`, which read a unit's identifier (a package's name, a file's base name, a method's own
name), the set operations `Or`, `And` and `Except`, and `AllowEmpty`. The rules ArchUnit makes
standard read as one chain each (#adr("0015")):

```go
domain := code.Packages().At("m/domain")
domain.Must().NotBeImportedBy(code.Packages().Inside("m/http")).Check(t)
code.Funcs().NonTest().NameStartsWith("Must").Must().NotCall("panic").Check(t)
code.Types().NameEndsWith("Handler").Must().BeInside("m/http").Check(t)
```

== Areas and surfaces
Architecture is stated as areas and their surfaces, ports and adapters with nesting
(#adr("0016")). An area is a named selection of packages; areas nest as a tree, read from their
packages. A surface is a named part of an area, a port: one that others use, granted to them by
name with `For`, or `Public()` for every area. A reference that crosses into an area needs a
surface of it granted to the referrer; references within one area's packages are free. Every
package of the module lies in an area, `main` in one of its own.

```go
repo := code.Packages().At("shop/domain/repo")
domain := code.Area("domain", code.Packages().Inside("shop/domain"),
	ssca.Surface("usecases", code.Packages().At("shop/domain").Types().Exported()).For("http", "cmd"),
	ssca.Surface("port", repo.Types().Interfaces()).For("persistence", "cmd").ImplementedBy("persistence"),
)
persistence := code.Area("persistence", code.Packages().At("shop/persistence"),
	ssca.Surface("store", code.Packages().At("shop/persistence")).For("cmd"))
http := code.Area("http", code.Packages().At("shop/http"),
	ssca.Surface("handlers", code.Packages().At("shop/http")).For("cmd"))
cmd := code.Area("cmd", code.Packages().Inside("shop/cmd"))
code.Areas(domain, persistence, http, cmd).Check(t)
```

A surface is closed: the types its declarations reach lie outside its area or in a surface open to
its users. `ImplementedBy` makes a surface a driven port that the named area must implement. No
two sibling areas may reach each other, unless the rule allows that pair with `AllowCycle`.

== Limits
- *Dependencies are opaque* (#adr("0003")). A package of a module that `go.mod` requires is not
  read: what the module takes from it carries no type, so no condition can name a dependency's
  function or see a call of one. A file that imports a module `go.mod` does not require fails the
  load.
- *What `go build` rejects is matched, not run* (#adr("0002")). Load runs no program, so it makes
  `go build`'s own checks itself: malformed import paths, imports of a program, functions without
  a body but one a `//go:wasmimport` directive imports, import paths that differ only in case.
- *The standard library and the loaded modules stay in memory* (#adr("0004")), once per test
  process and build configuration, the one package-level var of ssca besides sentinel errors and
  regexps.
- *A change is told by size, mode and modification time* (#adr("0004")). A rewrite that keeps all
  three, within the file system's granularity, gets the earlier load; so does a change to a
  package in a directory the walk skips that a walked package imports.
- *A broken package fails the whole module* (#adr("0007")): a package anywhere in the module that
  does not parse or type-check fails every Load of it.
- *What a configuration builds is `go/build`'s reading of it* (#adr("0008")). A declared target
  other than the host's takes the experiments Go enables by default for it and no architecture
  feature level, which `go/build` gives only for the host.
- *What reaches code through reflect is read by type* (#adr("0012")). A reflect value passed on
  through a method of another name, or into a required module, is not followed.
