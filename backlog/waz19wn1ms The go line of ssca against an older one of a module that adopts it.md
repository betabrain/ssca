# The go line of ssca against an older one of a module that adopts it
- **State:** open
- **Tags:** question
- **Raised:** 2026-11-19

## Problem
ssca's `go.mod` says `go 1.27`. A module that requires ssca, even through a local `replace`, must
then say `go 1.27` itself: Go refuses to build it until `go mod tidy` raises its go line. mina's Go
module says `go 1.24`; for mina to adopt ssca in its tests, it would raise the Go version that
every user of mina needs, for the sake of its tests alone. mina is ssca's first user outside the
10kpm repository, and every module on an older Go meets the same.

## Notes
- Raised in conversation on 2026-11-19; no earlier record.
- Facts, 2026-11-19:
  - mina's module `mina` (`code/golang/go.mod` in mina's repository) says `go 1.24`, and so does
    its example module `mina/go-coder`.
  - Checked in a scratch module saying `go 1.24` that requires ssca by a `replace`, with go 1.27.3
    and `GOTOOLCHAIN=local`: `go vet ./...` fails with "updates to go.mod needed"; `go mod tidy`
    rewrites its go line to `go 1.27`, and the module then builds.
  - ssca type-checks a loaded module at that module's own go version: `internal/load/load.go`
    reads the go line of the loaded module's `go.mod` into `types.Config.GoVersion`. So ssca judges
    a `go 1.24` module as such; only the go line of the module that imports ssca is at stake.
  - `Module(dir)` loads another module than the test's (ADR-0007), so the tests that apply ssca
    can live in a module of their own that loads the module they judge, as the 10kpm repository's
    checks module does for its parts.

## Cases
- (to be settled)

## Decisions
- (none yet)

## Open Points
- How does a module on an older Go adopt ssca? *hinge*. The options:
  - (a) ssca keeps `go 1.27`; a module on an older Go raises its go line, or keeps its ssca tests
    in a module of their own that loads it with `Module(dir)`;
  - (b) ssca lowers its go line to the oldest Go its source and its tests build with, and its
    gates hold it there;
  - (c) ssca names a range of Go versions it supports, and its gates test each.
  - The oldest Go that ssca's source builds and passes its tests with? *fact*, for (b) and (c): a
    build and test run under each older toolchain, or a read of the language and library features
    it uses.
  - Why mina says `go 1.24`, and whether mina would raise it? *fact*, from mina's records; raising
    it is mina's decision, not ssca's.

## Outcome
- (open)
