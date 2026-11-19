#import "lib.typ": ac, acref, adr

== ADR-0009 · Selections step down, combine, and select packages strictly <adr-0009>
#strong[Status:] accepted. Decided by the owner on 2026-11-18.

#strong[Context.] Each chain started from its own unit kind and filtered by package with a
selector of its own on every kind, the package-path selectors came in a lenient and a strict
form whose names did not say which one fails, and two selections could not be combined.

#strong[Decision.]
- Steps go down only, `Code`, `Packages`, `Files`, then `Funcs`, `Types` or `Tests`, and any step
  may be skipped: `Packages().Funcs()` holds what `Packages().Files().Funcs()` holds.
- A step holds every unit inside the selection, test files' included, so `Funcs()` and `Types()`
  hold the declarations of test files too and `NonTest()` narrows them to product code.
- The package selectors are one strict pair: `At(paths...)` keeps exactly the named packages,
  `Inside(paths...)` each named package and every package below it, and each argument that
  matches no package of the selection fails the rule, `AllowEmpty` or not.
- Selectors come in pairs, and a selector is named as one, not as a noun: `Test()` and
  `NonTest()` on `Files`, `Funcs` and `Types`; `Exported()` and `Unexported()` on `Funcs` and
  `Types`.
- Every selection has the name selectors `NameStartsWith`, `NameEndsWith`, `NameContains` and
  `NameMatches`, filters on a unit's identifier that fail nothing; each takes several strings,
  any of which matches.
- Two selections of one kind and one load combine: `a.Or(b)`, `a.And(b)`, `a.Except(b)`.
- `AllowEmpty` counts on the selection `Must()` ends.

#strong[Consequences.] `At` and `Inside` are strict and have no lenient form: every use names
packages that must exist, so a package renamed or removed fails the rule instead of falling out of
it; their unmatched arguments are a reason the rule proves less than it says, reported in place of
an empty selection, and `AllowEmpty` does not excuse them. They take paths, not patterns: the
`/...` syntax is gone from them, `Inside` saying what it said, while the conditions `NotImport`
and `OnlyImport` keep their patterns.
- A name selector is a filter: a string that matches nothing fails nothing, and the selection it
  leaves is judged as any other.
- A step down holds test files' units, so a rule that wants product code alone says `NonTest()`;
  a condition still reads its units as before, one on packages their non-test files.
- `AllowEmpty` written before a step down or on an operand of a set operation is an invalid
  argument, since it would excuse an empty selection the rule does not judge.
- The operands of a set operation must come from one load, told by its file set: two Loads that
  share a cached load combine (#adr("0004")), a load of another module or of a changed one does
  not, since a unit of one is never a unit of the other. A unit in both operands of `Or` is held
  once, so it is judged and reported once.

#strong[Rejected.] `That()`, which changed nothing. `InPackage` on every kind, which repeated a
package filter that a `Packages` selection stepped down from now states once. `HaveImportPath`
beside `HaveEachImportPath`, and `Path` and `EachPath`, names that do not say which one fails. A
step back up, since a selection of files or functions does not name its packages.

Its criteria are in #link(<req-select>)[A rule selects the units it judges] and
#link(<req-proves>)[A rule that cannot prove anything fails].
