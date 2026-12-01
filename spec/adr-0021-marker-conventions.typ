#import "lib.typ": ac, acref, adr

== ADR-0021 · A Load selects the test shape's markers, Arrange-Act-Assert by default <adr-0021>
#strong[Status:] accepted. Decided by the owner on 2026-12-01. It amends #adr("0013"), whose rules
stand; only the words that mark the phases become a choice of the Load.

#strong[Context.] #adr("0013") fixes the test shape and its markers with it: `// Arrange`,
`// Act` and `// Assert`. A module that adopts ssca writes its tests with given, when and then
instead, lower-case, and would otherwise have to rewrite every test's comments, or load nothing,
for a shape it already has: one phase that sets up, one statement that acts, and one phase that
can fail the test. What the rules judge does not depend on the words; only the markers they find
the phases by does.

#strong[Decision.] The convention of markers is an option of `Load`, the test shape staying a
fixed default (#adr("0011")).
- `Convention` is a type with one constant for each convention, named as Go source names it:
  `ArrangeActAssert`, the markers `// Arrange`, `// Act` and `// Assert`, and `GivenWhenThen`, the
  markers `// given`, `// when` and `// then`, lower-case. Its zero value is none of them.
- `Markers(convention)` is an option of `Load` (#adr("0007")) that selects one. A Load without it
  holds its tests to `ArrangeActAssert`, so that every module that adopted ssca before is judged as
  before, its refusals' texts included.
- The rules are those of #adr("0013") with the phases renamed: given is the Arrange, when the Act
  (`[OneAct]`, one statement), then the Assert (`[Assertion]`). The refusals keep their rule names
  `[AAAMarkers]`, `[OneAct]` and `[Assertion]`, so that a rule has one name whatever the convention;
  their details name the selected convention's own markers and phases (no \/\/ when marker, the when
  phase holds 2 statements, want one).
- Under `GivenWhenThen`, a marker of `ArrangeActAssert` in a test's body is refused at the marker
  (`[AAAMarkers]`), and the body it lies in is judged for its markers alone, as a body whose markers
  are out of shape: one module holds one convention, and a test half rewritten is not half judged.
  Under `ArrangeActAssert`, `// given`, `// when` and `// then` are no markers, refused or read:
  they are common words at the head of a comment (`// then, in turn on the one loader:` in a test of
  a module that adopted ssca), and refusing them would refuse tests that loaded before.
- A `Markers` whose `Convention` names none of the constants, and more than one `Markers` option,
  the same convention twice included, fail the Load, reading nothing, as more than one `Module`
  does: a Load holds its tests to one convention.
- The test shape is judged once with each configuration's module, under every convention, each
  refusal carrying the convention it holds under, and kept with the module in the cache
  (#adr("0004")); each Load keeps the refusals of its own convention, as it leaves out those its
  opt-outs name, so that Loads of one module under either convention share one load of it.

#strong[Consequences.] A module chooses its markers where it loads itself, once for every test it
holds, and every rule of the test shape holds as before. A Load pays for judging the test shape
under both conventions once per configuration and process, whichever it selects.
- The rule name `[AAAMarkers]` names Arrange-Act-Assert under `GivenWhenThen` too; the detail
  says which markers the Load wants.
- Under `GivenWhenThen` a comment in a test's body that starts with given, when or then, a word
  of prose as well, is a marker: it is the convention's own word, as `// Act on ...` is a marker
  under `ArrangeActAssert`.
- The exported surface grows by `Markers`, `Convention` with `String`, `ArrangeActAssert` and
  `GivenWhenThen`; the loader's `Refusal` gains the field `Markers`, the convention it holds under,
  empty for every refusal but the test shape's.

#strong[Rejected.]
- A fixed second convention beside the first, either accepted in any test: a module would hold two
  shapes, and a reader could not tell which one a test is meant to follow.
- Refusing the given-when-then words under `ArrangeActAssert` as well: it changes what a module
  that adopted ssca before loads, for comments it never meant as markers.
- Markers named by the Load as free words (`Markers("given", "when", "then")`): a typo becomes a
  convention, and a refusal's text could no longer be read without the call.
- Rule names of their own under `GivenWhenThen` (`[GWTMarkers]`): one rule would have two names,
  and a project would match its refusals by the convention.
- Judging the test shape under the selected convention alone, keyed into the cache: a module loaded
  under both conventions in one process would be loaded and type-checked twice.

Its criteria are in #link(<req-shape>)[A rule checks the shape of tests] (the markers of each
convention, the default, a module loaded under both) and in #link(<crit-adr-0021>)[the criteria of
ADR-0021] (invalid `Markers` options).
