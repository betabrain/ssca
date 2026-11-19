# Load part of a module
- **State:** open
- **Tags:** question, idea
- **Raised:** 2026-11-19

## Problem
`Load` always loads a whole module, the one found through the nearest `go.mod` or the one
`Module(dir)` names, and its defaults judge every package of it. A package anywhere that does not
load, or any refusal anywhere, fails every Load of the module, a rule that judges only other
packages included. A project that adopts ssca a part at a time cannot check one part before the
rest: mina may want to check its `cordis` package before the rest of its module (`harness`,
`cmd`), and a refusal in those fails the Load of `cordis` too. mina meets it first, and so does any
large module adopting ssca gradually.

## Notes
- Raised in conversation on 2026-11-19; no earlier record.
- What the spec decides:
  - Load reads every package of the module, skipping `testdata`, directories starting with `.` or
    `_`, and nested modules (criterion y2bs1kbj27);
  - ADR-0007: "A package anywhere in the module that does not load fails every Load of the
    module, a rule that judges only other packages included"; what to read names the module alone,
    and the packages a rule judges are chosen by its selectors. Rejected there:
    `Load(pattern)`, whose pattern named both the module to read and the packages to judge;
  - ADR-0004: the loaded modules are type-checked once per process, cached by the module's root;
  - ADR-0011: an opt-out-able default is taken off for one scope at a time, with a reason, and an
    opt-out that excuses nothing fails the Load as stale; a fixed default (ADR-0012, ADR-0013)
    has no opt-out.
- mina's module `mina` holds the packages `cordis`, `harness` and `cmd/...` (`code/golang` in
  mina's repository, 2026-11-19).

## Cases
- (to be settled)

## Decisions
- (none yet)

## Open Points
- Does ssca offer a load of part of a module? *hinge*. The options:
  - (a) no: a module adopts ssca whole, opting out where an opt-out-able default refuses and
    fixing what a fixed default refuses before its first green Load; ADR-0007 stands as it is;
  - (b) an option that bounds what the defaults judge, not what is read: the whole module still
    loads, type-checks and is cached once, but the defaults refuse only inside the paths it
    names; a package that does not load still fails the Load;
  - (c) an option that bounds what is read: only the packages under the paths, and what they
    import from the module, are loaded, close to the `Load(pattern)` that ADR-0007 rejected, the
    cache keyed by it;
  - (d) nothing in ssca: the part becomes a module of its own (cordis with its own `go.mod`),
    skipped by its parent's Load and loaded by `Module(dir)`; mina's choice, not ssca's.
  - What a load of part of a module promises about the rest, and how a rule's selection outside
    the part behaves. *follows* the answer.

## Outcome
- (open)
