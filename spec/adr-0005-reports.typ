#import "lib.typ": ac, acref, adr

== ADR-0005 · Check reports each violation by position, and Load returns one LoadError <adr-0005>
#strong[Status:] accepted

#strong[Context.] A failure must lead to the code, and repeated runs must agree, or a red run
cannot be compared.

#strong[Decision.] `Check(t testing.TB)` calls `t.Helper()` and then `t.Errorf` once per
violation, as `ssca: file:line:col: detail [Condition]`, the file relative to the directory the
test runs in, sorted by file, line, column and text. A rule that proves nothing (an empty
selection, no condition, an invalid argument) is one `Errorf` per problem naming the chain as
written.

Load returns every load error and every refusal of its defaults in one `LoadError`, each once,
sorted by the file it names, then line and column, those that name no position first. Its text
is `ssca: `, the call as written (`Load(Module("testdata/x"))`), `: ` and the errors, one a line,
each naming its file relative to the directory the test runs in. A test fails on it itself, so
Load calls no `Helper`. A refusal reads as a violation does, `file:line:col: detail [Rule]`, the
default named in brackets. With several build configurations declared, each error of parsing or
type-checking names after it the configurations that found it,
`(in darwin/arm64; linux/amd64)` (#adr("0008")). A refusal is listed once, whatever
configurations read its file, and names none of them (#adr("0012")).

#strong[Consequences.] Output is greppable and clickable in editors; the order no longer follows
the order of the conditions in the chain. A test that wants to read the failures passes a
`testing.TB` that embeds the real one and records `Errorf`. A load error keeps the `ssca:` prefix
of every other report of ssca, so `t.Fatal(err)` reads as a report of Check does, and a
`LoadError`'s `Problems` are its lines, for a test to compare. Sorting the problems rather than
keeping the order found makes one module's error read the same however its packages were
type-checked, and puts a refusal beside the load errors of its directory.

#strong[Meets.] Failures are actionable and repeatable (#link(<requirements>)[Requirements]). Its
criteria are in #link(<crit-adr-0005>)[the acceptance criteria].
