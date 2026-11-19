#import "lib.typ": ac, acref, adr

== ADR-0008 · The test declares the build configurations it is judged under <adr-0008>
#strong[Status:] accepted. Decided by the owner on 2026-11-18.

#strong[Context.] Load type-checked the module for the host alone and left out what the host's
build excludes, so a file for another operating system, or behind a tag, was judged by no rule,
and the same test judged other code on another host.

#strong[Decision.] The test declares the build configurations on `Load`; ssca type-checks once
per configuration, judges the union, and refuses a file no declared configuration builds; the
host's is the default.
- `Build(target, tags...)` declares one build configuration: a GOOS/GOARCH target as
  `go tool dist list` lists it, with its build tags, cgo off. The configurations a Load declares
  replace the host's, which a Load without `Build` loads for alone.
- Each configuration is type-checked once, and a rule judges the union: a selection holds the
  units of every configuration, a unit two configurations build once in each, and a violation
  they share at one position is reported once.
- The first default, fixed, refuses a file that no declared configuration builds, by its
  `//go:build` line or its `_GOOS` or `_GOARCH` name (`[Unbuilt]`), but for a generator script
  (#adr("0014")).

#strong[Consequences.] Build takes one configuration per call. The declared configurations
replace the host's, so a test that declares them judges the same code on every host, and per-OS
code (`x_linux.go`, `x_darwin.go`) loads only with its configurations declared; a Load without
`Build` still judges what the host builds.
- A target is valid when the Go release lists it, held by ssca as data since it runs no tool: a
  target a newer release adds is refused until the list grows with the dev shell's Go.
- Selections of one kind combine configuration by configuration, and two Loads are one load when
  they share the file set and declare the same configurations, in any order. `ExportExactly` reads
  a package's surface as the union of the configurations' surfaces, so that a name exported for
  one target alone is listed once, and an opt-out is stale only when no configuration's refusals
  hold it.
- The host's configuration is `go/build`'s default context with cgo off; a declared target other
  than the host's takes the experiment tags (`goexperiment.*`) the Go release enables by default
  for it, held as data as the targets are, whatever `GOEXPERIMENT` says, and none of the
  architecture feature levels (`amd64.v1` and the like), which `go/build` gives for the host
  alone, so a file constrained to such a level is unbuilt there.
- A refusal is reported at the file's first line and column: a constraint excludes the file as a
  whole.

#strong[Rejected.] `Targets(...)` and `Tags(...)`, whose product would type-check combinations
nobody builds.

Its criteria are in #link(<crit-adr-0008>)[the acceptance criteria]; those of loading for a
configuration are in #link(<req-load>)[A test loads a whole module].
