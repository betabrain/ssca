#import "lib.typ": ac, acref, adr

== ADR-0015 · The standard rules of ArchUnit join the chains <adr-0015>
#strong[Status:] accepted. Decided by the owner on 2026-11-18.

#strong[Context.] ssca covers the standard functionality of ArchUnit, the architecture test
library: who may import a package, what code may reference, where units of a kind lie, and which
types implement an interface.

#strong[Decision.] The conditions ArchUnit makes standard join the rules:
- `NotBeImportedBy(Packages)` and `OnlyBeImportedBy(Packages)` on packages, whose argument is a
  selection of the same load, judged from the importers' non-test files;
- `NotReference(names...)` on packages, files and functions: every use of a declaration, its
  names written and resolved as `NotCall`'s, a field by its struct type (`path.Type.Field`);
- `NotCall` and `BeInside(paths...)` on functions;
- `Implement(iface)`, `NotImplement(iface)` and `BeInside(paths...)` on types;
- and three more pairs of selectors on `Types`: `Implementing(iface)` and
  `NotImplementing(iface)`, `Embedding(type)` and `NotEmbedding(type)`, `Interfaces()` and
  `NonInterfaces()`.

#strong[Consequences.] The additions keep the chain's grammar (#adr("0006")): every one is
phrased positively or negatively by name, a selector with its negation, and a condition that names
packages takes a selection, not patterns, so that the importers of `NotBeImportedBy` are chosen
with the selectors and fail as an unmatched `At` fails.
- A name of `NotReference` is a declaration, never a package, a field one of a struct type its
  package declares: a field of an unnamed struct cannot be named, and a promoted field is named
  where it is declared, as a method is named by its receiver.
- A type is named by its path and name or, predeclared, by its name, and an interface is compared
  in the types the judged type's package sees, so that a module's interface whose methods name its
  types is implemented across build configurations and test variants; a generic type is judged as
  instantiated with its own type parameters.
- `Embedding` reads a type's own fields and embedded interfaces by the embedded type's name, so
  that a generic type's instances count as the type.
- `BeInside` places a unit in the package of its file's directory, an external test file's
  included, as `Packages().Files()` holds it.

#strong[Not offered.] `NotCall` on tests and a step from types to their methods: a test's calls
are judged on its file (`Files().Test()`), and a type's methods are functions by their receiver.

Its criteria are in #link(<req-imports>)[imports], #link(<req-calls>)[calls and uses],
#link(<req-placement>)[where units lie] and #link(<req-select>)[selections].
