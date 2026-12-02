#import "lib.typ": ac, acref, adr

= Overview <overview>

== Purpose
ssca (Structure and Source Code Analysis) is a Go testing library for tests about the shape of Go
code rather than its behaviour: "the core packages import nothing that does I/O", "no test calls
`time.Sleep`", "every test marks its Arrange, Act and Assert phases", "this package exports
exactly these names". An ordinary unit test loads a module's packages and states rules over its
packages, files, functions, types and tests, which fail the test where the code breaks them. Each
rule runs with every other test and fails the build like one.

Rules that say how code must be written so that it stays testable are soon broken when only a
reviewer remembers them. ssca turns such rules into tests, and it is held to them itself: its own
tests apply every rule it offers to its own code (#adr("0017")).

== Scope
- ssca is a normal testing library. Linking tests to requirements by an id in their names is not
  one of its rules; this repository pairs its own tests with this spec by `make paired`
  (#adr("0018")).
- It needs only the standard library and runs no program (#adr("0002")). The modules a module
  requires are opaque to it (#adr("0003")).
- It judges Go source, as `go test` builds it, for the build configurations a test declares
  (#adr("0008")).

== Requirements <requirements>
One functional requirement holds the library's behaviour; its parts are the sections of the
#link(<acceptance>)[acceptance criteria]. The quality requirements and constraints are met through
the decisions that govern them, whose criteria carry the tests.

#table(
  columns: (auto, 1fr, auto),
  table.header([*Requirement*], [*What must hold*], [*Met by*]),
  [Unit tests check the structure of Go code \ (functional)],
  [An ordinary unit test loads a module's packages and states rules over its packages, files,
    functions, types and tests, which fail the test where the code breaks them. Loading, the rule
    chain and every condition are parts of this requirement.],
  [its parts, #link(<acceptance>)[criteria]],
  [Failures are actionable and repeatable \ (quality)],
  [A failure names where the code breaks the rule, so that a reader can go there from the test
    output; the same code yields the same failures in the same order.],
  [#adr("0005"), #adr("0004")],
  [Rules are safe to compose \ (quality)],
  [A chain offers only the steps its grammar allows next, and deriving one rule from a selection
    never changes another derived from the same selection.],
  [#adr("0006")],
  [Rule evaluation is pure \ (quality)],
  [Only loading touches the file system; judging a loaded module is a function of the module.],
  [#adr("0001"), #adr("0019")],
  [ssca is cgo-free \ (constraint)],
  [It builds with `CGO_ENABLED=0`.],
  [#adr("0001"), #adr("0002")],
  [ssca needs only the standard library \ (constraint)],
  [No third-party module (`golang.org/x/tools` included) and no external program at run time.],
  [#adr("0002"), #adr("0003")],
  [ssca tests itself \ (constraint)],
  [ssca's own tests apply ssca's rules to ssca, and every condition is proven on fixtures where it
    must fire, since a self-check proves nothing if the checker is broken in the way it checks.],
  [#adr("0017")],
  [ssca is fetchable as a module \ (constraint)],
  [The go command builds a module zip of any of its tags, fetched through its public mirror: every
    path it tracks is a file path a zip accepts.],
  [#adr("0022")],
)

The parts of the functional requirement, each a section of the acceptance criteria:
#link(<req-load>)[loading a whole module], #link(<req-circumvent>)[refusing what could circumvent
the rules], #link(<req-shape>)[the shape of tests], #link(<req-practice>)[good practice by
default], #link(<req-vars>)[package-level variables], #link(<req-init>)[init functions],
#link(<req-docs>)[doc comments], #link(<req-select>)[selecting units], #link(<req-proves>)[failing
a rule that proves nothing], #link(<req-imports>)[imports], #link(<req-calls>)[calls and uses],
#link(<req-names>)[names], #link(<req-placement>)[where units lie and what types implement],
#link(<req-surface>)[the exported surface] and #link(<req-areas>)[areas and surfaces].

== Reading this spec
The spec is the source of truth for ssca's behaviour, API and design; the code follows it
(#adr("0018")). #link(<concepts>)[Concepts] explains how ssca works as a whole,
#link(<acceptance>)[the acceptance criteria] state each behaviour with its id, the
#link(<decisions>)[decision records] say why it is built as it is, and the
#link(<glossary>)[glossary] fixes the words.
