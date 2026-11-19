# AGENTS.md

Rules for any agent (or human) working in this repository. ssca is a Go testing library for the
shape of Go code; [README.md](README.md) says what it does.

## Requirements and id links

- **The spec in [`spec/`](spec/main.typ) is the source of truth** for ssca's behaviour, API and
  design. It is written in Typst; `make spec` compiles it to `spec/ssca-spec.pdf`.
- **A criterion** is one observable behaviour, decided pass or fail, stated in
  `spec/acceptance.typ` as `#ac("<id>")[text]`, under the heading of its requirement or decision.
  Its id is ten characters, drawn by `make id`, never changed and never reused.
- **A test** is named `Test_<id>_Name` (or `Fuzz_<id>_Name`) after the one criterion it verifies.
  Each test carries exactly one criterion's id; several tests may share one. `TestMain` and the
  fixture modules under `testdata/` are not paired.
- **A decision** is a record `spec/adr-NNNN-<slug>.typ`: context, decision, consequences, what
  was rejected.
- `make paired` lists every criterion without a test, every test without exactly one valid id,
  and every test naming an id the spec does not define, and fails if there is any.

## Workflow

1. **Spec first.** During spec or design work, run `make id` and write the criterion in
   `spec/acceptance.typ`, and a decision record where the design needs deciding.
2. **Write the failing test**, named after the criterion: `Test_<id>_Name`.
3. **Write the implementation.**
4. **Check** with `make paired` and `make green`.

This is spec to code, never code to spec: a criterion is never derived from what the code or a
test happens to do. Story work is three commits, in order: the spec, the failing tests, the
implementation.

## Backlog

`spec/` is the decided side; `backlog/` is the undecided side: what is not yet clear
enough to specify.

- **An entry** is one file, `backlog/<id> <Title>.md`, one matter each, its id drawn by `make id`
  and never changed or reused. Its tags say what kind of matter it is: `idea`, `defect` (code
  contradicts a criterion, named), `gap` (the spec is silent on a case that occurs), `debt`,
  `risk`, `spike` (a question only a prototype answers) or `question`; free tags may be added.
- **Its format:** the title, then `State`, `Tags` and `Raised` (a date), and the sections Problem
  (one paragraph: what is wrong or worth doing, and for whom), Notes (facts, findings, options),
  Cases (what happens in each condition, as settled), Decisions, Open Points and Outcome.
- **States:** `open` → `ready` → `adopted`, or `dropped`. Ready: the problem, scope, cases, facts
  and terms are settled and the owner confirmed the shape. Adopted: written into `spec/` as
  criteria and ADRs, which its Outcome names; dropped: its Outcome says why. Adopted and dropped
  entries are locked; a matter raised about one is a new entry.
- **Facts are the agent's job, decisions the owner's.** What the spec, the code and the history
  say is looked up, never asked. A decision is recorded as it is made, rejected options included:
  `- YYYY-MM-DD: <decision and why> — owner.`
- **Open Points** are a nested list, nesting meaning "depends on", each node marked: *settled*
  (by the owner, a verified fact or a spike), *fact* (to be looked up), *follows* (from its
  parent's recommended answer, open to veto), *hinge* (the owner's call), *spike* (a prototype
  running) or *withdrawn* (moot, kept with the reason).
- **Spec to code.** An entry turns into criteria and ADRs only once it is ready and the owner has
  confirmed it; the Workflow above then runs from its first step, and the commit that writes the
  spec sets the entry `adopted`.

## Commit protocol

1. Messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). They
   record the intent, why, the decisions taken and their trade-offs, for a reader who was not
   there.
2. The message mentions no assistant, tool or person, and carries no trailers such as
   `Co-Authored-By`.
3. One concern per commit.
4. Commit only when `make green` passes, run inside the dev shell (`nix develop -c make green`).
   Stage new files first: `make green` fails on untracked files. Never commit with `--no-verify`;
   `make hooks` once per clone.
5. Work lands on `main` only. Sync on every commit: `git pull --rebase`, then push. Never
   force-push, and never rewrite history that has been pushed.

## Memory protocol

1. Agent memory, scratch notes and discussion records live in `.notes/` in this repository, and
   nowhere else.
2. They are committed separately from other changes.
3. Every memory or scratch file is committed or deleted before a turn ends.
