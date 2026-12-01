#import "lib.typ": ac, acref, adr

== ADR-0013 · The test shape is a fixed default, reported once per body <adr-0013>
#strong[Status:] accepted; its markers a choice of the Load since #adr("0021"), which keeps
`// Arrange`, `// Act` and `// Assert` as the default. Decided by the owner on 2026-11-18; the
single report of a body whose markers are wrong was settled the same day.

#strong[Context.] A test must have a shape a reader and a program can check: its phases marked
`// Arrange`, `// Act` and `// Assert`, each once and in order, in its body or, for a test that
runs cases, in each case; one operation in the Act; and an Assert that can fail the test. A test
that skips, returns early or fails nothing passes without proving anything. Applied as conditions
of a rule one at a time, each could be left out, and each had to refuse a body without markers on
its own.

#strong[Decision.] The Arrange, Act and Assert rules (the markers, one Act, an Assert that can
fail) are defaults with no opt-out (#adr("0011")): they hold every test `Tests()` selects in the
module, under every configuration, to the test shape: its markers (`[AAAMarkers]`), its one Act
(`[OneAct]`), and an Assert that can fail through its own testing value, with no return before it,
no `goto`, no `recover` a test can defer and no write of a testing value (`[Assertion]`). They are
no conditions of `TestRule`: `HaveAAAMarkers`, `HaveOneAct` and `HaveAssertion` leave it. A skip a
test reaches is refused by the `Skip` default, which a Load can opt out of.

A body whose markers are wrong is refused as `[AAAMarkers]` alone: `[OneAct]` and `[Assertion]`,
which always run beside it, judge only the bodies whose markers they judge.

#strong[Consequences.]
- The three refusals are named `AAAMarkers`, `OneAct` and `Assertion`, after the conditions they
  replace, each a name of its own as a fixed default's is (`Cgo`, `Unsafe`). One test out of
  shape, in any package, fails every Load of its module.
- The default is judged once with each configuration's module and kept with it in the module
  cache, so that a Load pays for it once per process (#adr("0004")). A test of a package of a
  required module is not judged, the package being opaque (#adr("0003")).
- The skip default follows the test into the functions of every package of its module that the
  load holds, called or taken as a value, and into the value a package-level var of the module is
  declared with, as the test shape follows case literals into helpers, since a helper's skip skips
  its caller. A skip method of any interface is a skip, and a call through an interface value is
  followed into every method of that name the module declares. It does not follow a function
  stored in a field, parameter or var by code the test does not reach, or assigned to a var after
  its declaration, a method the standard library calls through an interface, nor a required
  module. So it does not rest on what it follows: every skip written in the code a test's binary
  holds that no test is followed into is refused once as well, by the declaration it lies in.
- The reading is syntactic: a guard that never lets the failing call run (`if false && ...`)
  passes.
- Where a refusal is only about what a value can reach, the construct is refused where it stands
  rather than traced: a `goto` in a test, a `recover` a test can defer, a write of a testing value.

Its criteria are in #link(<req-shape>)[A rule checks the shape of tests].
