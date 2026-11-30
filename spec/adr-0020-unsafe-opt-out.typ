#import "lib.typ": ac, acref, adr

== ADR-0020 · An import of `unsafe` has an opt-out, scoped to one file <adr-0020>
#strong[Status:] accepted. Decided by the owner on 2026-11-30. It supersedes the refusal of
`unsafe` in #adr("0012"); every other refusal there stays fixed.

#strong[Context.] #adr("0012") refuses an import of `unsafe` always, with no opt-out, since memory
reached past the types is a reference no rule can see. A module that adopts ssca met the one use
the rule cannot spare: a system call that the Go standard library and `golang.org/x/sys` wrap for
no platform, made raw with `Syscall6`, which takes the address of a buffer as a `uintptr`, and only
`unsafe.Pointer` gives it (the process information call of darwin, `proc_info`, which reads a
process's working directory, resident memory and CPU times). With cgo ruled out, there is no other
way to make it. A fixed refusal then left the module two choices, both worse than a visible
exception: to load nothing at all, losing every rule over the module for one line, or to hide the
access where the rule does not look, behind `reflect.Value.Pointer` or in a module of its own,
which ssca reads as opaque (#adr("0003")).

#strong[Decision.] The refusal of an import of `unsafe` becomes a default a Load can opt out of
(#adr("0011")): `OptOut(Unsafe, scope, reason)` leaves out the `[Unsafe]` refusals of the one file
its scope names, by the import path of its directory's package joined with the file's name by a
slash, as an opt-out of `Ignored` names a file (#adr("0014")).
- Its reason is required, as every opt-out's is, and the opt-out fails the Load where it leaves out
  no refusal, stale, and where its scope names no file of a directory the module's walk lists, as
  an opt-out of `Ignored` does: an exception lives exactly as long as the import it excuses.
- `Default` gains the constant `Unsafe`, after `Ignored`; the refusal keeps its text and its rule
  name, `[Unsafe]`, and now carries the file as its scope.
- The other refusals of #adr("0012") keep no opt-out: `[Cgo]`, `[Assembly]`, `[OtherSource]`,
  `[Linkname]` and `[ReflectByName]`.

#strong[Consequences.] An exception to `unsafe` is written where the module is loaded, with its
reason, and no wider than the one file that needs it: a new import of `unsafe` in another file, of
the same package or another, is refused as before, and the exception ends with the import.
- The file opted out is still parsed, type-checked and judged by every other rule; what no rule
  sees is the memory its code reaches through `unsafe`, which the reason has to justify. That is
  what sets `unsafe` apart from the refusals that stay fixed: they hide code (a body in C or
  assembly, one tied by `//go:linkname`) or a reference (a method reached by name) from every
  rule, whereas a file that imports `unsafe` is Go the rules read.
- A file of a directory the walk skips, which a walked package imports, cannot be opted out of,
  as for `Ignored`: its scope names no file of a directory the walk lists.
- The exported surface grows by one constant, and `Default`'s values stay as they were, `Unsafe`
  the next.

#strong[Rejected.]
- Keeping the refusal fixed: the module adopting ssca loads nothing, or hides the access from the
  rule where an exception would show it.
- An opt-out scoped to a package: an import of `unsafe` added later to another file of the package
  would pass unseen, while the platform code that needs one is a file of its own.
- An opt-out scoped to a declaration: the import is what the rule refuses, and it belongs to a file,
  whose declarations may use it in several places.
- An opt-out of every fixed default of #adr("0012"): code in C, assembly or tied by
  `//go:linkname`, and a method reached by name, are hidden from every rule, not only their memory.

Its criteria are in #link(<req-circumvent>)[Load refuses what could circumvent its rules] (the
opt-out, a stale one, a scope that names no file) and in #link(<crit-adr-0011>)[the criteria of
ADR-0011] (malformed scopes).
