#import "lib.typ": ac, acref, adr

== ADR-0011 · Load applies defaults, and a Load opts out of one by name <adr-0011>
#strong[Status:] accepted. Decided by the owner on 2026-11-18.

#strong[Context.] Good-practice rules were conditions a project had to remember to apply, rule by
rule and module by module, and each exception was a step of the chain that applied the rule
(`AllowingVar`, `AllowingSkip`). A new module got none of them until someone wrote the rules. ssca
is a normal testing library: linking tests to criteria by the id in their names is out of its
scope.

#strong[Decision.] Opt-out is preferred over opt-in: good-practice rules are on by default, and a
project opts out.
- A default is a rule `Load` applies to every load. It refuses what it finds, each refusal a
  problem of the `LoadError` in the form `Check` reports a violation, `file:line:col: detail
  [Rule]` (#adr("0005")). A fixed default has no opt-out: the build configurations' `[Unbuilt]`
  (#adr("0008")), what could circumvent the rules (#adr("0012")), but `unsafe`, which has an
  opt-out since #adr("0020"), and the test shape (#adr("0013")).
- The defaults a Load can opt out of refuse, in non-test and test files alike: an import of
  `plugin` (`[Plugin]`) or of `text/template` or `html/template` (`[Templates]`, so that
  templating is not disabled outright); a skip a test reaches and every other skip in its binary
  (`[Skip]`); a `fallthrough` (`[Fallthrough]`); a naked return (`[NakedReturn]`); a `goto`
  outside tests (`[Goto]`); a package-level var but a sentinel error, a compiled regexp and a
  `//go:embed` target (`[PackageVar]`); a `func init` (`[Init]`); and an exported name of a
  non-test file, but in a package `main`, without a doc comment that starts with its name, as
  revive's `exported` rule reaches it: a function, a method of an exported type, a type after an
  optional A, An or The, a const and a var, a parenthesised group's doc comment standing for its
  members without one (`[DocComment]`). The refusal of a generator script behind
  `//go:build ignore` alone is opted out of as `Ignored` (#adr("0014")).
- `Default` is a type with one constant for each, the rule its refusals name; a fixed default has
  none, so an opt-out of one does not compile.
- `OptOut(rule, scope, reason)`, an option of `Load` (#adr("0007")), takes one off for one scope,
  the rule's own unit, not a package path for every rule, which would widen the allowances: a
  package by its import path for `Plugin` and `Templates`; a function, method or var by name
  (`path.name`, `path.Type.name`) for `Skip`, `Fallthrough`, `NakedReturn` and `Goto`; a var
  (`path.name`) for `PackageVar`; a package's init functions (`path.init`) for `Init`; a
  declaration by name (`path.Name`, `path.Type.Name`) for `DocComment`; and a file for `Ignored`
  (#adr("0014")).
- An opt-out that leaves out no refusal, stale, one whose scope names no package of the module,
  and one of `Ignored` whose scope names no file of a directory the walk lists, fail the Load; so,
  before it reads anything, do an unknown `Default`, an empty reason, a scope malformed for its
  rule and two opt-outs of one rule and scope.
- A condition that `Load` applies as a default leaves the chains: `NotSkip`, `AllowingSkip`,
  `HaveNoVarsExcept`, `AllowingVar`, `HaveNoInit` and `VarKind` go, and `HaveDocComment` leaves
  `FuncRule` and `TypeRule`. The chains keep the project's own rules.

#strong[Consequences.] An exception to a default is an option of Load rather than a step of a
chain: it is written where the module is loaded, narrow, one package or declaration in its rule's
own unit, and fails once it excuses nothing, so a new module gets every default without writing a
rule and every exception stays visible. Its cost is that an exception no longer sits beside a rule
that names it, and that each Load of a module writes its opt-outs again; the module is judged once
whatever they are, each Load leaving out what its own name (#adr("0004")). The opt-out of a cycle
between sibling areas is not an option of Load but sits on the area rule (#adr("0016")).

Its criteria are in #link(<crit-adr-0011>)[the acceptance criteria] and in the sections
#link(<req-practice>)[Load refuses what good practice rules out],
#link(<req-vars>)[package-level variables], #link(<req-init>)[init functions],
#link(<req-docs>)[doc comments] and #link(<req-shape>)[the shape of tests] (skips).
