# NotCall on the Tests chain
- **State:** open
- **Tags:** idea
- **Raised:** 2026-11-19

## Problem
A rule on tests can only bound their names: `TestRule` has `MatchName` alone. "No test calls
`time.Sleep`" is written on files, `Files().Test().Must().NotCall(...)`, or on functions,
`Funcs().Test().Must().NotCall(...)`. Neither follows a test into the functions it calls in other
files or packages, as the `Skip` default does, and neither selects by what `Tests()` selects. So a
call that a test reaches through a helper elsewhere in the module is not reported. Whoever writes
rules about tests meets it.

## Notes
- Raised in conversation on 2026-11-19; no earlier record.
- ADR-0015 lists `NotCall` on tests as not offered: "a test's calls are judged on its file
  (`Files().Test()`)". This entry asks whether to reopen that.
- What exists (the spec):
  - `Files().Test().Must().NotCall` reports a use in a test's body, in a function literal the test
    passes to `t.Run`, and in a helper of the test file (criterion rqw24k1j72);
  - `Funcs().Must().NotCall` reports a use in a selected function's declaration, signature, body
    and function literals (x1nps6gtwd), and `Funcs().Test()` keeps the functions of test files
    (xhjz3hydpy);
  - `Tests()` selects what `go test` runs as a test or fuzz target (mynyc82743);
  - the `Skip` default follows a test into every function or method of the module it calls,
    directly or through others, in every package (dkb01nf83h). That reach is what `NotCall` on
    tests could add.

## Cases
- (to be settled)

## Decisions
- (none yet)

## Open Points
- Offer `NotCall` on `TestRule`, against ADR-0015's "not offered"? *hinge*.
  - What it judges: the test's own body and literals only, as `Funcs().Test()` does, or every call
    it reaches in the module, as the `Skip` default follows them? *hinge*; only the second adds
    what the chains cannot say today.
  - `NotReference` on `TestRule` alongside it. *follows* the answer, as ADR-0015 pairs the two on
    every other kind that has `NotCall`.

## Outcome
- (open)
