# A step from Types to their methods
- **State:** open
- **Tags:** idea
- **Raised:** 2026-11-19

## Problem
A rule cannot pick the methods of the types a selection holds. `Types()` selects types by kind,
name, what they implement or embed (ADR-0015), but no step goes from a type to its methods, and
`Funcs()` has no selector by receiver: it names a method by its own name, not `Type.Method`
(criterion nycwymx31r). So "the methods of every type that implements `Handler` call no
`os.Exit`" cannot be written, except by listing names that match methods of other types as well.
Whoever writes rules about the behaviour of a kind of type meets it.

## Notes
- Raised in conversation on 2026-11-19; no earlier record.
- ADR-0015 lists "a step from types to their methods" as not offered: "a type's methods are
  functions by their receiver". This entry asks whether to reopen that.
- What exists (the spec):
  - `Funcs()` on any selection holds the functions and the methods of the selected files
    (a19bzsrm8p, jd0sg179b4); `Exported()` counts a method exported when its name and its
    receiver's type are (y1z5j5g47n);
  - steps go down only, any one skippable (ADR-0009): `Code`, `Packages`, `Files`, then `Funcs`,
    `Types` or `Tests`, the last three side by side.

## Cases
- (to be settled)

## Decisions
- (none yet)

## Open Points
- Offer a way from a `Types` selection to its methods, against ADR-0015's "not offered"? *hinge*.
  The shapes:
  - (a) a step down, `Types().Methods()`, returning a `Funcs` of the selected types' methods:
    a type holds its methods as a file holds its functions, so the step goes down as ADR-0009
    has steps go;
  - (b) a selector on `Funcs` taking a selection, `Funcs().Of(types)`, as `NotBeImportedBy` takes
    a selection of packages (ADR-0015).
  - Which methods a type holds: those it declares, or also those promoted from what it embeds,
    and with a pointer receiver or not? *hinge*, after the shape.

## Outcome
- (open)
