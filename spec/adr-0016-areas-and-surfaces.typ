#import "lib.typ": ac, acref, adr

== ADR-0016 · Areas and surfaces: ports and adapters with nesting, as values <adr-0016>
#strong[Status:] accepted. Decided by the owner on 2026-11-18, the areas as values the same day.

#strong[Context.] Architecture rules written one import at a time say little about a system's
shape. Layers order packages but say nothing about which parts of a layer others may use. Go's
export is per package, and a part of a system spans packages that must export to each other, so
exported cannot say what the rest of the system may use.

#strong[Decision.] No layers: architecture is stated as areas and their surfaces, ports and
adapters with nesting. An area is a hexagon and may hold hexagons; a surface is a port, one that
others use (`For`, a driving port such as use cases) or one an area implements (`ImplementedBy`, a
driven port such as a repository); an adapter is an area that uses or implements another's
surfaces. Area and surface stay the terms; port and adapter explain them.
- `Code.Area(name, pkgs, surfaces...)` builds an area, a named selection of packages, with its
  named surfaces, each built by `Surface(name, selections...)` and holding what its selections
  hold. A `Selection` is `Packages` (every exported declaration of their non-test files, the
  exported fields and methods of their exported types included), `Types` (each type with its
  exported fields, its methods and an interface's own methods), `Funcs` (each function or method)
  or `SurfaceNames(names...)` (single package-level vars and consts by `path.Name`, which no chain
  selects).
- Areas and surfaces are values: `For(names...)`, `Public()` and `ImplementedBy(name)` return a
  new surface. A surface states who may use it, `For(names...)`, naming areas by name, or
  `Public()`, every area of the rule; a surface with neither is an invalid argument. A grant to an
  area covers the areas nested in it, and a name no area given to the rule has is an invalid
  argument.
- Areas nest as a tree read from their packages, and partial overlap is refused. Every package of
  the module lies in one; a package in none is reported as in no area, so a `main` package is an
  area of its own.
- `Code.Areas(areas...)` starts the rule, `Areas`, whose `Check(t)` judges every reference of the
  module, test files included, in every configuration: a reference that crosses into an area
  needs, at every area it enters, a surface of it granted to the referrer that holds what it
  references; references within one area's packages are free. A reference is an identifier's use,
  resolved by type, a promoted member by the type that declares it, a type argument, a conversion
  and an assertion among them; a blank import references its package. Its reports are named
  `[Areas]`.
- A surface is closed: every type its declarations' signatures and types reach is in that
  surface, outside its area, or in a surface open to every user of it, a public one or one granted
  to each area it is granted to or to an area holding it.
- `ImplementedBy(name)` makes a surface a driven port: each interface it holds needs a type of the
  area's non-test files that is no interface and implements it, by value or through its pointer
  (a pointer receiver counts), reported as `[ImplementedBy]`; the surface must hold interfaces
  alone.
- A surface whose package lies under an `internal` directory one of its users cannot import is
  refused as a contradiction.
- No cycle between sibling areas, by default: a reference from inside one sibling into another,
  passing through a surface granted to it, is an edge, and siblings that reach each other by edges
  are refused once as a cycle. `Areas.AllowCycle(a, b, reason)`, on the rule and not an option of
  Load, leaves the references between `a` and `b` out of the cycle check, and is stale when the
  pair lies on no cycle.
- Surfaces are the places to test against: rules are written against surfaces; no per-surface
  test is required.

#strong[Consequences.] As every other step of ssca, areas and surfaces are values: an area is
built whole with its surfaces, and a surface given to two areas is a copy in each.
- Grants and `ImplementedBy` name areas by name, since a surface is built before the areas it
  names and cannot hold their values; the names resolve among the areas given to the rule.
  `AllowCycle` still takes the areas, written on the rule after them, and matches them by name.
- The surface's type is `AreaSurface`, since the function `Surface` takes its name. `SurfaceNames`
  stays a `Selection` passed to `Surface` beside `Packages`, `Types` and `Funcs`, so that a
  surface holds declarations one way. The rule's type is `Areas`, not `AreaRule`: it holds no
  condition, and the types whose names end in `Rule` are those that offer conditions.
- Every package of the module lies in an area, so a catch-all area may hold what no other does; a
  package in none is reported at its first file, its references unjudged, since no grant can name
  it, and `Public()` opens a surface to every area of the rule. No name exists for the packages in
  no area: the module's own area holds none.
- A member promoted from an embedded type is referenced where it is declared, so an unexported
  embedded type's promoted fields and methods need a surface of their own; a field of an unnamed
  struct is no declaration of its own and is reached through its struct. A declaration of an
  external test file lies in the package of its directory, as a reference made from one does.
- Two areas of the same packages are refused, as neither nests in the other, and so is a parent's
  surface that names a declaration of a nested area off that area's surfaces, since a reference
  entering both needs a surface of each.
- Closedness is reported at the declaration that reaches the hidden type, as a violation of the
  code, while the `internal/` contradiction and an `ImplementedBy` on a surface of anything but
  interfaces are invalid arguments, being contradictions of the declarations alone. Closedness
  reads what a user sees: a struct's exported fields, a method's receiver and a type parameter's
  constraint, never an unexported field; a type's methods are declarations of their own, held by
  `Types` and `Packages` selections.
- An implementing type is one of the area's non-test files and no interface, so a test's fake does
  not implement a port for its area.
- The `internal/` check reads the last `internal` element of the package's path, which binds the
  narrowest tree, and names the first user, sorted by path, that lies outside it.
- A refused reference makes no edge, since it is reported already and no grant allows it.
  `AllowCycle` takes a pair: it removes the edges between the two both ways, so a cycle of three
  through that pair passes too; allowing a cycle of three is one pair of it, named in the reason. A
  cycle is reported without a position, naming each edge at its first reference, so that it is
  named once however many references make it.

#strong[Rejected.] Layers. One surface per area. Handles that changed an area in place
(`area.Surface(...)`), and a module's own area that holds the packages in no area. References from
other modules, which a load does not hold, and runtime surfaces (routes, commands, tools), which
are no references.

Its criteria are in #link(<req-areas>)[A rule holds a module to its areas and their surfaces] and
#link(<req-proves>)[A rule that cannot prove anything fails] (invalid arguments).
