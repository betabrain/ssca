#import "lib.typ": ac, acref, adr

== ADR-0007 · Load takes options and no test, and returns a LoadError <adr-0007>
#strong[Status:] accepted. Decided by the owner on 2026-11-18.

#strong[Context.] `Load` took the test and a pattern, failed the test itself, and named with one
pattern both the module to read and the packages to judge, so that every test that judged a
module loaded and parsed it again. The aim is to load and parse a module's source once per test
run: what to read names the module alone, and the packages a rule judges are chosen by its
selectors.

#strong[Decision.] `ssca.Load(options...)` loads a whole module and returns a `Code` and an
error.
- By default it loads the module the test runs in, found by walking up from the directory the
  test runs in to the nearest directory that holds a `go.mod`; with the option `Module(dir)`, the
  module whose root is `dir`. A plain `ssca.Load()` is the normal case: the module the test runs
  in, for the host's build, with every default and no opt-out; the directory, the build
  configurations and the opt-outs are optional.
- `Option` is a sealed interface whose variants `Module`, `Build` (#adr("0008")), `OptOut`
  (#adr("0011")) and `Markers` (#adr("0021")) build.
- Load takes no `testing.TB`, so that one loaded `Code` can serve every test that judges its
  module. It returns the `Code` and nil, or the zero `Code`, on which every selection is empty,
  and a `LoadError`, which `errors.As` matches and whose `Problems` lists every problem it found
  (#adr("0005")).
- The chain keeps one head per unit kind, each with its own selectors and conditions, so misuse
  still fails to compile; only loading changes.

#strong[Consequences.] Load leaves failing to its caller: a test writes
`code, err := ssca.Load()` and fails on `err` (`t.Fatal(err)`), so the failure is reported at the
test's line. A package anywhere in the module that does not load fails every Load of the module, a
rule that judges only other packages included. `Module` names a module's root, not any directory
in it: a directory below a root is an error naming the root above it, so that a module is named
one way, loaded once (#adr("0004")) and judged by its selectors.

#strong[Rejected.] `Load(pattern) (Code, error)`, the first step, whose pattern named both the
module to read and the packages to judge. A test-file var caching the loaded Codes (a
`sync.OnceValues`), which widened the rule against test-file vars. The text alone as Load's
error, which gives a test nothing to match by `errors.As`.

Its criteria are in #link(<crit-adr-0007>)[the acceptance criteria]; those of loading a module are
in #link(<req-load>)[A test loads a whole module].
