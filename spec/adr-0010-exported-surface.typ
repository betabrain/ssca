#import "lib.typ": ac, acref, adr

== ADR-0010 · One condition pins a package's exported surface <adr-0010>
#strong[Status:] accepted

#strong[Context.] A decision that defines an interface states the exact set of names its package
exports. An unintended change to the surface should fail a test, and an intended one should
change the spec first.

#strong[Decision.] The exported surface of a package is pinned by one condition on packages,
`ExportExactly(names...)`, with one list per package: a top-level const, var, func or type by its
name (`Load`), and a member of an exported type qualified by the type (`Code.Packages`): its
methods, its struct's fields, its interface's methods, and the members it gains from the
unexported types it embeds. The exported members of an unexported type that the exported names
reach are qualified by that type's name (`impl.Do`), and the exported fields of the unnamed
struct type an exported var is declared with by the var's (`Config.Port`).

#strong[Consequences.] A package's surface reads as one list in one test, which a criterion of the
spec quotes; a new exported type, method or field fails it until the criterion lists it.
- Members promoted from an exported embedded type are not listed: they are pinned where they are
  declared, and so are the fields and promoted members of a type defined over an exported struct
  or interface type, or one of another package (`type T2 T1`).
- Members promoted from an unexported embedded type, of whatever kind, and those of an unexported
  type the surface reaches, a type-parameter constraint's included, are listed, since nothing else
  pins them and a caller can use them; the surface is then what a caller can use, not only the
  names declared exported.
- A type defined over an unexported type of its package names that type's fields and promoted
  members as its own (`T3.X`), since the list may not name them otherwise; where the surface also
  reaches that type, they are named twice, once by each name.
- A method's receiver is read by its type, so a receiver written by an alias names the aliased
  type.
- The fields of an unnamed struct type are listed only for an exported var declared with it
  (`Config.Port`): such a struct nested in a field, in a signature, in an element type or in a
  field of a type has its fields pinned by nothing, though the named types in it are reached; a
  name of three parts (`Config.DB.Host`) is not offered.
- A condition on packages judges their non-test files, so that a test may import and call what its
  package may not, and a method an in-package test file declares is no part of the surface.

#strong[Rejected.] A type-level `HaveExportedMethodsExactly`, which needs a selector picking types
by name and one rule per type, and lets a new exported type through unless a second rule also
lists the package's types.

Its criteria are in #link(<req-surface>)[A rule pins the exported surface of a package].
