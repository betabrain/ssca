# An extension point for a project's own conditions
- **State:** open
- **Tags:** idea
- **Raised:** 2026-11-15

## Problem
A project can state rules only out of the conditions ssca offers. A rule ssca does not have (a
check on struct tags, a project's own naming of receivers, a bound on a function's length) needs
ssca itself changed, or a test of its own that walks the syntax outside the chain, with its own
loading and reports in another form. Every project with one rule beyond ssca's meets it.

## Notes
- Moved from the 10kpm repository's backlog on 2026-11-19, from its entry on the findings of
  ssca's reviews: a fresh review of 2026-11-15 named, among its design items, "no extension point
  (`Satisfy`)". It is the one design item of that review still open: the negating selector is
  `Except` (ADR-0009), and Load's options are `Module`, `Build` and `OptOut` (ADR-0007). The
  review proposed no shape.
- What the spec says that bears on it:
  - ADR-0001: the loaded module is a plain model in `internal/model`, behind the one public
    package; "a second consumer of the model would need the model exported later". A condition a
    project writes would be such a consumer;
  - ADR-0006: the chain's grammar is held by its phase types, and arguments are checked at
    `Check`, never by panicking;
  - ADR-0005: `Check` reports each violation by position, in a fixed order;
  - ADR-0017: every condition is proven on fixture modules where it must fire, which ssca cannot
    do for a condition a project writes.

## Cases
- (to be settled)

## Decisions
- (none yet)

## Open Points
- Does ssca offer an extension point for conditions a project writes? *hinge*.
  - Its shape: a condition taking a function over a unit (`Satisfy(func(Func) error)`, say),
    which needs the model's units exported; or no extension point, and each needed rule added to
    ssca as a criterion first? *hinge*, after the first.
  - What of the model a project's condition may read, and whether that becomes part of the
    exported surface (criterion bbf3vc2wkv). *follows* the shape.

## Outcome
- (open)
