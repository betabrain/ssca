#import "lib.typ": ac, acref, adr

== ADR-0001 · One public package over a loading edge and a plain model <adr-0001>
#strong[Status:] accepted; the public package's layout is refined by #adr("0019").

#strong[Context.] Effects belong at the edge of a program and its core stays pure. A testing
library that reads source files still has to judge them without I/O, so that its rules are
deterministic and testable.

#strong[Decision.] The module `d9s.ch/golang-stack/ssca` has three parts.
- `d9s.ch/golang-stack/ssca` is the whole public API: `Load`, `Code`, the selections, the rules
  and their conditions. Its implementation, which evaluates rules over the model, lies in the
  packages of `internal/engine`, nested areas the API delegates to (#adr("0019")). Neither imports
  a file-system package. They are core packages.
- `d9s.ch/golang-stack/ssca/internal/load` is the only package that touches the file system: it
  finds the module's root, reads `go.mod`, walks the module's directories, picks files with
  `go/build`, parses and type-checks. It is the edge.
- `d9s.ch/golang-stack/ssca/internal/model` holds the loaded module as plain values with
  accessors. It is a core package.

Every package is pure Go.

#strong[Consequences.] Users import one package; the internal ones can change freely. The public
package calls the loader and hands what it loaded to the engine, so it is pure in what it imports and evaluates, not in the call graph
of `Load`. `NotCall` checks its names against the packages they name (#acref("g5zbxd0sak")),
through the importer the Load leaves with the `Code`: a package the loaded code does not import is
then type-checked, from the standard-library cache or the module's directory, so building a rule
can read what a Load would have read, and nothing else. A second consumer of the model would need
the model exported later.

#strong[Meets.] Rule evaluation is pure; ssca is cgo-free (#link(<requirements>)[Requirements]).
Its criteria are in #link(<crit-adr-0001>)[the acceptance criteria].
