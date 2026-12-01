#import "lib.typ": ac, acref, adr

= Glossary <glossary>

#table(
  columns: (auto, 1fr),
  table.header([*Term*], [*Meaning*]),
  [AAA], [Arrange, Act, Assert: the three marked phases of every test body, each marker once and
    in order (#adr("0013")); the default convention of markers.],
  [convention], [The words that mark a test's phases, which a Load selects with
    `Markers(convention)`: `ArrangeActAssert` by default, or `GivenWhenThen` (#adr("0021")).],
  [area], [A named selection of packages of a load (`Code.Area`), nesting as a tree
    (#adr("0016")). Avoid layer, slice, component, and module, which is a Go module.],
  [build configuration], [A target (`GOOS/GOARCH`) with its tags, declared on `Load` by
    `Build(target, tags...)`; the host's when none is declared (#adr("0008")). Avoid platform and
    build.],
  [criterion], [One observable behaviour, decided pass or fail by the tests that carry its id
    (#adr("0018")).],
  [default], [A rule `Load` applies to every load, either fixed or opt-out-able (#adr("0011")).
    Avoid tier, pack, standard rule set and mandatory rule.],
  [fixed], [A default that has no opt-out.],
  [fixture], [A small input made for a test; for ssca, a module `good` and a module `bad` per
    condition, and a module that breaks a default (#adr("0017")).],
  [opaque package], [A package of a module that `go.mod` requires: loaded empty, what the module
    takes from it carries no type (#adr("0003")).],
  [opt-out], [An `Option` of `Load` (`OptOut(default, scope, reason)`) that takes one opt-out-able
    default off for a scope, with a reason (#adr("0011")). Avoid exemption, allowance and
    exception.],
  [opt-out-able], [A default that an opt-out can take off, named by a `Default` constant.],
  [outsider], [Code outside a given area.],
  [port, adapter], [A port is a surface, one others use or one an area implements; an adapter is
    an area that uses or implements another's surfaces. They explain area and surface; they do not
    replace them.],
  [refuse, refusal], [What a default does to what it finds; the result is a refusal, a problem of
    `Load`'s error. Avoid violation for it, which stays the word for what `Check` reports.],
  [selection], [The units a chain holds before `Must()` (`code.Packages().Inside("m/core")`).],
  [set operation], [`a.Or(b)`, `a.And(b)` or `a.Except(b)` on two selections of one kind and one
    load.],
  [step down], [From a selection to the units inside it, `Packages` to `Files` to `Funcs`, `Types`
    or `Tests`, any step skippable and none back up (`core.Files()`). Avoid narrow for a step
    down.],
  [structure test], [A test whose subject is the code's shape (imports, calls, names, markers),
    written with ssca.],
  [surface], [A named, addressable part of an area that others may use (`For`, `Public`) or that
    an area implements (`ImplementedBy`) (#adr("0016")).],
  [test], [One test function or fuzz target, named `Test_<id>_Name` or `Fuzz_<id>_Name` after the
    one criterion it verifies (#adr("0018")).],
  [the module's own area], [The packages of a load in no declared area; the area rule refuses each
    such package, so it holds none and has no name.],
  [violation], [What `Check` reports: one `t.Errorf` per violation, at `file:line:col`
    (#adr("0005")).],
)
