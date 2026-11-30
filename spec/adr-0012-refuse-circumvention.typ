#import "lib.typ": ac, acref, adr

== ADR-0012 · Fixed defaults refuse what could circumvent the rules <adr-0012>
#strong[Status:] accepted; its refusal of `unsafe` superseded by #adr("0020"), which gives it an
opt-out. Decided by the owner on 2026-11-18.

#strong[Context.] ssca's rules read Go source. Code that no Go file shows, and a reference no rule
can see, would let a rule pass on code it never saw: a body written in C or assembly, a
declaration tied to code elsewhere by `//go:linkname`, memory reached past the types through
`unsafe`, and a method reached by its name through `reflect`.

#strong[Decision.] Always on, with no opt-out, in non-test and test files alike, Load refuses:
- a file that imports `C` (`[Cgo]`);
- in a package's directory, assembly (`[Assembly]`) and the other sources `go build` hands to
  another tool (`[OtherSource]`);
- a `//go:linkname` directive (`[Linkname]`);
- an import of `unsafe` (`[Unsafe]`), an opt-out of it scoped to one file since #adr("0020");
- a use of a `reflect` method that reaches code by name, `Value.Call`, `Value.CallSlice`,
  `Value.Method`, `Value.MethodByName`, `Type.Method` and `Type.MethodByName`, or of an
  interface method with the name and signature of one of them (`[ReflectByName]`).

#strong[Consequences.] A fixed default is named in its refusal by a rule name of its own, since it
has no opt-out constant to be named by: `Cgo`, `Assembly`, `OtherSource`, `Linkname`, `Unsafe`,
`ReflectByName`.
- A file that imports `C` is refused at that import and not type-checked, cgo being off; one that
  no configuration builds is unbuilt alone.
- Assembly and the other sources are refused by their names in every package's directory,
  whatever the configurations' constraints say of them, since a body for another target is still
  a body no rule reads; a directory without a `.go` file holds no package and is left alone.
- A `//go:linkname` is any line comment that starts with it, wherever it stands.
- The reflect refusal resolves the method by type, and widens to the methods of interfaces and
  type-parameter constraints of the same name and signature, which a `reflect.Value` or
  `reflect.Type` can stand behind; it does not follow a reflect value through a method of another
  name, nor into a required module, which stays opaque (#adr("0003")).
- A refusal is listed once whatever configurations read its file, and names none of them.
- With assembly and `//go:linkname` refused, a function without a body is no longer one written
  in assembly, so `go build`'s exceptions for a missing body are gone, but for `//go:wasmimport`
  (#adr("0002")).
- These defaults add no exported name.

Its criteria are in #link(<req-circumvent>)[Load refuses what could circumvent its rules].
