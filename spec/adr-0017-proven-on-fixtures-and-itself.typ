#import "lib.typ": ac, acref, adr

== ADR-0017 · ssca is proven on fixture modules and on itself <adr-0017>
#strong[Status:] accepted

#strong[Context.] A checker that passes its own code proves nothing if it is broken in the way it
checks, so a checker is tested with invalid input. And ssca is to be held to its own rules.

#strong[Decision.] Each condition has a fixture directory `testdata/conditions/<name>/` holding a
module `good/`, where the condition must pass, and a module `bad/`, where it must fire; its tests
compare the exact failures. ssca's own tests then apply every condition ssca has to ssca itself,
each at its strictest setting: the imports of each package (a listed set for the core packages,
the standard library and the model for the loader, the standard library and the public package
for the tests), no I/O outside the loader, no clock, environment or global randomness anywhere, no
printing or exiting, `panic`, forbidden calls in test files, the exported surface of every
package, names, who imports the loader and the model, the arguments and standard streams no file
references, `recover` in no function, `go/build`'s default context read in one place, where the
constructors and the error types lie, and which types implement `error` and `fmt.Stringer`.

Its defaults, which Load applies to every load, are proven on ssca by one criterion, that
`ssca.Load` of ssca with its one opt-out (#adr("0004")) returns no error
(#acref("deqbvzemtf")), since one load cannot be split per default. A fixture of a default is a
module that breaks it, whose `LoadError` its test compares problem by problem, beside one that
loads; a fixture of a condition keeps every default, so that it loads and only the condition
fires. A test reads failures through a recording `testing.TB`.

The ids in test names are not among ssca's rules: they pair tests with this spec's criteria, which
`make paired` checks (#adr("0018")).

#strong[Consequences.] Every condition has a known-bad input; adding a condition means adding its
fixture pair. Fixture modules sit under `testdata`, so `go build`, `go vet` and the linters skip
them, but gofmt still checks them.

#strong[Meets.] ssca tests itself (#link(<requirements>)[Requirements]). Its criteria are in
#link(<crit-adr-0017>)[the acceptance criteria].
