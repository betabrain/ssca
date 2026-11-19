# Further good-practice defaults
- **State:** open
- **Tags:** idea, gap
- **Raised:** 2026-11-18

## Problem
ssca's defaults refuse what could circumvent its rules (ADR-0012), tests out of shape
(ADR-0013) and some good practice a Load opts out of by name (ADR-0011: `Plugin`, `Templates`,
`Skip`, `Fallthrough`, `NakedReturn`, `Goto`, `PackageVar`, `Init`, `DocComment`). Other rules of
good practice are not defaults: a dropped error, `any`, `panic` and `recover` in product code,
printing outside `main`, and others. Every project that uses ssca writes such rules by hand, leans
on a linter that a `//nolint` silences at the site, or goes without. Which of them become defaults,
fixed or opt-out-able, is not decided.

## Notes
- Moved from the 10kpm repository's backlog on 2026-11-19, from its entry on ssca's standard rule
  set, where it was the last step of ssca's redesign; the other steps are in the spec (ADR-0007 to
  ADR-0016).
- Origin, the survey of 2026-11-18 of the owner's earlier libraries:
  - pacta's Go checker (`pacta/code/checkers/go`), the most complete set: 13 built-in rules,
    always on, each excepted only by a checked site marker with a reason, because each "hides
    possibly broken behaviour from the checks";
  - auna/gossa: a mandatory tier inside `Load` and opt-in named rulesets;
  - rah.run's idssca: a mandatory set that cannot be switched off.
- The survey ranked what ssca lacked. In the spec since: files no build sees (ADR-0008),
  `unsafe`, `//go:linkname`, cgo, assembly and calls through `reflect` by name (ADR-0012), `goto`
  outside tests, package-level vars, `init`, `plugin` and the template packages (ADR-0011). Still
  missing, the candidates of this entry:
  - an error dropped with `_ =` (a type-aware condition, or errcheck's `check-blank`);
  - `any` and `interface{}`;
  - `recover` in product code: expressible as a rule today
    (`Funcs().NonTest().Must().NotCall("recover")`), not applied by default; in tests the test
    shape already refuses a `recover` that can end a test early;
  - `fmt` and `log` printing outside `main`, expressible with `Except` (ADR-0009);
  - a `context.Context` in a struct;
  - a `go` statement in a test;
  - an import of `encoding/gob`, which reaches fields by reflection as the templates reach methods.
- ArchUnit's general coding presets, from its user guide (2026-11-18): no access to the standard
  streams, no generic exceptions, no logging package. ADR-0015 took ArchUnit's standard rules into
  the chains and left these presets here.
- pacta's code-hygiene rules, candidates since 2026-11-19 (decision below): no-swallowed-errors
  (`_ = err`, an empty `if err != nil {}`), panic-in-product, unfinished-code, debug-output
  (`fmt.Print*`, `log.Print*`, `println` outside `main` and tests), unused.
- ssca's own `.golangci.yml` already holds some of them for ssca alone: forbidigo refuses `panic`,
  `print` and `println`; `unused` is in the standard set. Lint is a second line: a `//nolint`
  silences it at the site, while an `OptOut` names its reason and fails the Load when it turns
  stale (ADR-0011).
- Each new default refuses code somewhere: a command that prints to the standard streams by design
  (the 10kpm repository's rtm command does) needs an opt-out, so each candidate is first checked
  against the modules that use ssca.

## Cases
- (to be settled with the rounds)

## Decisions
- 2026-11-18: opt-out is preferred over opt-in: good-practice rules (`goto`, for example) are on
  by default, and a project opts out — owner.
- 2026-11-18: further good-practice defaults (the survey's ranking, ArchUnit's presets) go to an
  entry of their own, settled once the opt-out mechanism has landed and each rule can be checked
  against every module — owner. The opt-outs have landed (ADR-0011).
- 2026-11-19: pacta's Go checker's code-hygiene rules may join ssca now, as candidates of this
  entry — owner. They refuse:
  - an error discarded, or caught by an empty `if`;
  - `panic` in product code, or standing in for unfinished code;
  - debug printing outside `main` and tests;
  - unused unexported code.
- 2026-11-19: four rules of the owner's other libraries are not ssca's: they are topics of pacta
  and rtm, whose relation is still being decided — owner. The four:
  - pacta's ablation (each node replaced by a panic, to show that some test needs it);
  - gossa's reachability from `main` (`BeReachableFromMain`);
  - gossa's run-by-tests (`BeRunBy`);
  - gossca's Markdown document rules.

## Open Points
- Which candidates become defaults, each fixed or opt-out-able, with the scope its opt-out names?
  *hinge*, once the facts below are in. The candidates:
  - an error dropped: `_ =` of an error, an error caught by an empty `if`;
  - `any` and `interface{}`;
  - `panic` in product code, or standing in for unfinished code;
  - `recover` in product code;
  - printing outside `main` and tests: `fmt.Print*`, `log.Print*`, `print`, `println`; with
    ArchUnit's presets, any use of the standard streams and of a logging package;
  - generic errors (ArchUnit's preset);
  - a `context.Context` in a struct;
  - a `go` statement in a test;
  - an import of `encoding/gob`;
  - unused unexported code.
  - Where does each refuse code in the modules that use ssca (ssca itself and its fixtures, the
    10kpm repository's modules, mina's), and what opt-outs would each need? *fact*.
  - What do pacta's unfinished-code rule and ArchUnit's generic-exceptions preset refuse, read in
    Go's terms? *fact*.
  - A candidate that a linter already holds becomes a default all the same. *follows*: a default
    does not rest on lint, which a `//nolint` silences at the site.

## Outcome
- (open)
