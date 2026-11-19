#import "lib.typ": ac, acref, adr

== ADR-0014 · A generator script behind `//go:build ignore` has an opt-out <adr-0014>
#strong[Status:] accepted. Decided by the owner on 2026-11-18; the form of the scope was corrected
the same day.

#strong[Context.] Load refuses a file that no declared build configuration builds
(#adr("0008")), and a `//go:build ignore` file is refused under every configuration that does not
set the tag `ignore`. A generator script run with `go run gen.go` is the one legitimate file that
no build includes. A project with such a script could only load by declaring a configuration with
the tag `ignore`, which type-checks the script together with the package.

#strong[Decision.] A file whose `//go:build` line is `ignore` alone gets an opt-out,
`OptOut(Ignored, scope, reason)`, scoped to the file; every other unbuilt file stays refused
without one. The scope is the import path of the file's directory's package joined with the
file's name by a slash (`m/tool/gen.go` in module `m`, or `m/gen.go` for a script at the
module's root), as every other opt-out names packages by import path.

#strong[Consequences.] `Ignored` excuses `//go:build ignore` alone, not every unbuilt file: a
generator script is the one file no build includes on purpose, and declaring a configuration with
the tag `ignore` instead would type-check the script with the package, a package `main` among a
package's files failing the load; a file behind another constraint names a build the test can
declare, so it stays refused.
- Its refusal keeps the rule name `Unbuilt`, the opt-out naming it `Ignored`.
- The directory's path names the file, not its package clause, since the script is often a
  package `main` of its own beside another package.
- The opt-out is stale where a declared configuration builds the file, so that it ends with the
  need for it. The stale and refused messages name the scope as written.
- The file stays in no build, so no rule reads it.

#strong[Rejected.] The file's path relative to the module's root (`tool/gen.go`), which made one
`OptOut` read its scope two ways.

Its criteria are in #link(<req-load>)[A test loads a whole module] (the opt-out, a stale one, a
scope that names no file) and in #link(<crit-adr-0011>)[the criteria of ADR-0011] (malformed
scopes).
