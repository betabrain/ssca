#import "lib.typ": ac, acref, adr

== ADR-0006 · A rule is a chain of phase types: start, select, Must, Check <adr-0006>
#strong[Status:] accepted

#strong[Context.] Every functional criterion is tested through an interface, and ssca's is its Go
API. Structure rules read best as sentences, and a misused chain should not compile.

#strong[Decision.] `ssca.Load(options...)` loads a whole module and returns a `Code`
(#adr("0007")). A Load holds every package of the module; a rule selects the units it judges.
- A rule is a chain: a start on the `Code` (`Packages`, `Files`, `Funcs`, `Types`, `Tests`), then
  selectors, steps down and set operations (#adr("0009")), an optional `AllowEmpty()`, `Must()`,
  one or more conditions, `Check(t)`.
- Each unit kind has two phase types: the selection (`Packages`, `Files`, `Funcs`, `Types`,
  `Tests`), which offers selectors, steps down, set operations, `AllowEmpty` and `Must`; and the
  rule (`PackageRule`, `FileRule`, `FuncRule`, `TypeRule`, `TestRule`), which offers conditions
  and `Check`.
- Every step returns a new value; conditions after `Must()` are joined by and.
- Arguments are checked at `Check`, never by panicking.
- Architecture is a rule of its own, `Code.Areas(...)`, whose type is `Areas` (#adr("0016")).

#strong[Consequences.] `Check` cannot be called before `Must`, nor a selector after it: the
compiler holds the grammar. Ten phase types instead of one generic type, because Go methods
cannot be added per instantiation; one unexported generic chain carries what they share. No
`Not()`: every condition is phrased positively or negatively by name (`NotImport`, `OnlyImport`).
`NameMatches(re)` selects and `MatchName(re)` judges: the two differ in word order only, and the
phase types keep them apart. The package's exported surface is stated by one criterion of this
decision (#acref("bbf3vc2wkv")), so that a change to it changes the spec first (#adr("0010")).

#strong[Meets.] Rules are safe to compose (#link(<requirements>)[Requirements]). Its criteria are
in #link(<crit-adr-0006>)[the acceptance criteria].
