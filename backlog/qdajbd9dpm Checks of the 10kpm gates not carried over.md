# Checks of the 10kpm gates not carried over
- **State:** open
- **Tags:** gap
- **Raised:** 2026-11-19

## Problem
In the 10kpm repository, where ssca was built, the repository's own checks module held ssca to
more than ssca's tests and gates hold it to here. Five of those checks have no equivalent in this
repository, so what they caught (a new lint exemption, a condition never applied to ssca, an
unlisted skip, a drifted `Makefile`, code hidden from the gates) now passes unseen, or only review
catches it. Which of them to bring over, and in what form, is not decided.

## Notes
- **The `//nolint` allowlist.** 10kpm named every `//nolint` directive by its file and the code
  text it sits on, each entry matching exactly one directive, so a new directive or a stale entry
  failed. ssca has three, all in `internal/load`: `gochecknoglobals` on the standard-library cache
  (`stdlib.go`, spec ADR-0004) and `gosec` on two `os.ReadFile` calls (`load.go`). Only nolintlint
  holds them today (`require-specific`, `require-explanation` in `.golangci.yml`): a new directive
  that names its linter and gives a reason passes.
- **Every condition applied to ssca.** 10kpm's milestone test listed every condition ssca offers
  and failed for each one no test applied to ssca. ADR-0017 decides that ssca's own tests apply
  every condition to ssca; `self_test.go` applies many, but nothing lists the conditions and asks
  that each is applied, so a new condition can land unapplied.
- **The skip allowlist.** 10kpm held each module's permitted skips as data in its checks module,
  and failed on a skip not listed. Here the `Skip` default (ADR-0011) refuses a skip on every Load,
  ssca's own included, and a Load opts out of one by name with a reason, failing when the opt-out
  turns stale; the list is then the opt-outs in the test that loads, not a separate file.
- **Tests of the `Makefile`.** 10kpm ran `make green` with stand-ins for go, gofmt and
  golangci-lint, and held what it ran to the decided commands, flags and environment, that it
  fails when any command fails, and that make refuses the flags and variables that would change
  the gate. Here the `Makefile` keeps those rules, and its own comment says review alone holds it
  to them.
- **Directories go skips, and `ignore` directives.** 10kpm checked that no Go file lies in a
  directory go skips (a name starting with `_` or `.`) and that `go.mod`'s `ignore` directives
  name nothing but `testdata`. ssca's loader skips both as go does (criterion c1b6rwxc1z), but
  nothing checks ssca's own tree: a Go file in `_x/`, or an `ignore` line in `go.mod`, would hide
  code from go's `./...`, the linters and ssca alike.

## Cases
- (to be settled)

## Decisions

## Open Points
- Which of the five checks come to this repository? Each is the owner's call:
  - the `//nolint` allowlist. *hinge*;
  - a check that every condition ssca offers is applied to ssca. *hinge*;
  - the skip allowlist, beside the `Skip` default and its opt-outs. *hinge*;
  - tests of the `Makefile`, with stand-ins for go, gofmt and golangci-lint. *hinge*;
  - the checks of directories go skips and of `ignore` directives. *hinge*.
  - For each one brought over: a criterion in the spec and a test, or a `make` gate. *follows*
    the choice.

## Outcome
- (open)
