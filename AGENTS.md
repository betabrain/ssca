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
