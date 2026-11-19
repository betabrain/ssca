#import "lib.typ": ac, acref, adr

== ADR-0019 · The public package holds the API alone, over an engine of nested areas <adr-0019>
#strong[Status:] accepted. Decided by the owner on 2026-11-19. It refines the layout of
#adr("0001").

#strong[Context.] #adr("0001") made `d9s.ch/golang-stack/ssca` the whole public API and let it
hold its implementation as well: some thirty files, the chain of a rule beside the conditions, the
test shape, the doc comments, the exported surface, references, importers, areas, closed surfaces
and cycles. A reader of the API reads past the implementation to find it, and nothing states which
part of the implementation uses which. ssca offers areas and surfaces to state a system's shape
(#adr("0016")), and its own shape was stated by nothing.

#strong[Decision.] The public package holds the API and nothing else; the implementation lies in
`internal/engine`, split into nested areas now, and ssca checks its own areas and surfaces with its
own `Areas`.
- `d9s.ch/golang-stack/ssca` declares the exported types, `Load`, the options, the `Default`
  constants and `LoadError`, the methods of each a delegation to the engine, and the package
  documentation. The types stay in it, since Go declares a method with its type: each holds the
  engine's value in an unexported field. Everything with logic, and every helper the API needs,
  lies in the engine.
- The engine is three packages, each an area nested in the area `engine`:
  - `internal/engine/chain`: the loaded code a `Code` holds, the units of a rule, and the chain:
    selections, selectors, set operations, steps down and `Check`;
  - `internal/engine/rules`: the conditions on packages, files, functions, types and tests, the
    exported surface, references, importers, implementations, `BeInside`; the options of `Load`,
    the defaults and their opt-outs, the test shape among them;
  - `internal/engine/arch`: areas, surfaces, the references into areas, closed surfaces,
    `ImplementedBy` and cycles.
- ssca's areas, which its own test checks with `Areas`:

```go
const mod = "d9s.ch/golang-stack/ssca"
engine := mod + "/internal/engine"
api := code.Area("api", code.Packages().At(mod))
eng := code.Area("engine", code.Packages().Inside(engine),
	ssca.Surface("api", code.Packages().Inside(engine)).For("api"))
chain := code.Area("chain", code.Packages().At(engine+"/chain"),
	ssca.Surface("chain", code.Packages().At(engine+"/chain")).For("api", "rules", "arch"))
rules := code.Area("rules", code.Packages().At(engine+"/rules"),
	ssca.Surface("rules", code.Packages().At(engine+"/rules")).For("api", "arch"))
arch := code.Area("arch", code.Packages().At(engine+"/arch"),
	ssca.Surface("arch", code.Packages().At(engine+"/arch")).For("api"))
load := code.Area("load", code.Packages().At(mod+"/internal/load"),
	ssca.Surface("loader", code.Packages().At(mod+"/internal/load")).For("api"))
model := code.Area("model", code.Packages().At(mod+"/internal/model"),
	ssca.Surface("model", code.Packages().At(mod+"/internal/model")).Public())
code.Areas(api, eng, chain, rules, arch, load, model).Check(t)
```

- The grants form one direction: the API uses the engine and the loader, `rules` and `arch` use
  `chain`, `arch` uses `rules`, everything may use the model, and nothing points back up to the
  API. No cycle is allowed.
- The engine imports neither the loader nor the public package, so that the loader stays imported
  by the public package alone (#acref("es0jtr0b7g")) and the engine is a core package, as the model
  is. The public package hands the engine the loader's functions, `load.Load` and `load.NewConfig`,
  and the engine builds the loader's plain values, `Refusal` and `OptOut`, through type parameters
  whose constraint is their struct type.
- `Option` and `Selection` stay sealed by an unexported method. That method, and the one of `Area`
  and `AreaSurface`, is named `engine` and hands the engine the value its type holds; the public
  package declares no other unexported function or method.

#strong[Consequences.] A user's import does not change: the public package's exported surface
(#acref("bbf3vc2wkv")), its doc comments and the README's examples stay as they were, and the
engine can change freely.
- Delegation is no condition ssca offers, so what is checked of the public package is what it
  imports, the standard library's `testing` and ssca's own packages (#acref("sx7qd01vk4")), and
  that it declares no helper (#acref("q8n7z26703")). Its list of #acref("fsm97vxvz4") grows by the
  engine's packages, and the narrower list states what it imports.
- The engine's packages are held to ssca's defaults: each exported name has a doc comment, and no
  package-level var but a sentinel error or a compiled regexp. They import no file-system package
  (#acref("rpc6qdqykp")), so judging a loaded module stays a function of the module.
- `rules` serves `arch`: the naming of a declaration that a reference uses, as `NotReference` names
  it, and the reading of an interface that `Implement` and `ImplementedBy` share. A finer cut
  would put that in a fourth area, which the code does not need yet.
- The tests stay where they are: they exercise the API from the external test package, and none
  reaches into the engine.
- A change to the loader's `Refusal` or `OptOut` fails the build where the public package
  instantiates the engine's functions with them, not at run time.
- Each surface of the engine holds its whole package: what a package does not export, Go keeps
  from the others, so the grants say who may use whom.

#strong[Rejected.] One engine area, split later: the split is checked from the start. Aliases in
the public package for types declared in the engine: an alias's methods are declared with its
type, so the pinned surface would change (#adr("0010")), and `go doc` would show the engine's
names. An engine that imports the loader, which #acref("es0jtr0b7g") rules out. Keeping helpers in
the public package, which would hold logic again.

Its criteria are in #link(<crit-adr-0019>)[the acceptance criteria].
