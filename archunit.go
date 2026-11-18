package ssca

// The ArchUnit additions (backlog tt2yn3n9), declared: each selector keeps every type, and each
// condition finds nothing, until the implementation.

// NotReference reports each use, in a non-test file, of one of the named declarations.
func (r PackageRule) NotReference(names ...string) PackageRule {
	return PackageRule{findsNothing(r.c, call("NotReference", quoted(names)...), "NotReference")}
}

// NotBeImportedBy reports each import of a selected package by a non-test file of a package
// importers holds.
func (r PackageRule) NotBeImportedBy(importers Packages) PackageRule {
	return PackageRule{findsNothing(r.c, "NotBeImportedBy("+importers.c.text+")", "NotBeImportedBy")}
}

// OnlyBeImportedBy reports each import of a selected package by a non-test file of a package of
// the load that importers does not hold.
func (r PackageRule) OnlyBeImportedBy(importers Packages) PackageRule {
	return PackageRule{findsNothing(r.c, "OnlyBeImportedBy("+importers.c.text+")", "OnlyBeImportedBy")}
}

// NotReference reports each use of one of the named declarations.
func (r FileRule) NotReference(names ...string) FileRule {
	return FileRule{findsNothing(r.c, call("NotReference", quoted(names)...), "NotReference")}
}

// NotCall reports each use of one of the named functions in a selected function's declaration.
func (r FuncRule) NotCall(names ...string) FuncRule {
	return FuncRule{findsNothing(r.c, call("NotCall", quoted(names)...), "NotCall")}
}

// NotReference reports each use of one of the named declarations in a selected function's
// declaration.
func (r FuncRule) NotReference(names ...string) FuncRule {
	return FuncRule{findsNothing(r.c, call("NotReference", quoted(names)...), "NotReference")}
}

// BeInside reports each function and method that lies outside the packages the paths name.
func (r FuncRule) BeInside(paths ...string) FuncRule {
	return FuncRule{findsNothing(r.c, call("BeInside", quoted(paths)...), "BeInside")}
}

// Implementing keeps the types that implement the interface iface.
func (s Types) Implementing(iface string) Types {
	return Types{s.c.narrow(call("Implementing", quoted([]string{iface})...), keepAll)}
}

// NotImplementing keeps the types Implementing does not keep.
func (s Types) NotImplementing(iface string) Types {
	return Types{s.c.narrow(call("NotImplementing", quoted([]string{iface})...), keepAll)}
}

// Embedding keeps the types that embed the named type.
func (s Types) Embedding(name string) Types {
	return Types{s.c.narrow(call("Embedding", quoted([]string{name})...), keepAll)}
}

// NotEmbedding keeps the types Embedding does not keep.
func (s Types) NotEmbedding(name string) Types {
	return Types{s.c.narrow(call("NotEmbedding", quoted([]string{name})...), keepAll)}
}

// Interfaces keeps the interface types.
func (s Types) Interfaces() Types { return Types{s.c.narrow("Interfaces()", keepAll)} }

// NonInterfaces keeps the types that are not interface types.
func (s Types) NonInterfaces() Types { return Types{s.c.narrow("NonInterfaces()", keepAll)} }

// Implement reports each type that does not implement the interface iface.
func (r TypeRule) Implement(iface string) TypeRule {
	return TypeRule{findsNothing(r.c, call("Implement", quoted([]string{iface})...), "Implement")}
}

// NotImplement reports each type that implements the interface iface.
func (r TypeRule) NotImplement(iface string) TypeRule {
	return TypeRule{findsNothing(r.c, call("NotImplement", quoted([]string{iface})...), "NotImplement")}
}

// BeInside reports each type that lies outside the packages the paths name.
func (r TypeRule) BeInside(paths ...string) TypeRule {
	return TypeRule{findsNothing(r.c, call("BeInside", quoted(paths)...), "BeInside")}
}

// findsNothing adds a condition that finds nothing.
func findsNothing[U any](c chain[U], text, name string) chain[U] {
	return c.with(text, name, func([]U) []finding { return nil })
}

// keepAll keeps every type.
func keepAll(typeUnit) bool { return true }
