package rules

import (
	"fmt"
	"go/types"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
)

// The selectors and conditions on what a type is: an interface, one that implements an
// interface, one that embeds a type. A type is named as NotReference names one, by its package's
// path and its name ("io.Reader"), or by its name alone when it is predeclared ("error").

// NamedType is a type an argument names, resolved: its object, as the load's importer resolves
// it, and its name, path.Name, or the name alone for a predeclared type.
type NamedType struct {
	Obj  *types.TypeName
	Name string
}

// resolveType resolves the name of a type, importing its package; iface requires an interface
// type. An empty name, a name no package declares as a type, and for iface a type that is no
// interface are what is wrong with it.
func resolveType(imports types.Importer, name string, iface bool) (NamedType, string) {
	if name == "" {
		return NamedType{}, "an empty name"
	}
	var obj *types.TypeName
	path, member, found := CutLastDot(name)
	if !found {
		universal, ok := types.Universe.Lookup(name).(*types.TypeName)
		if !ok {
			return NamedType{}, fmt.Sprintf("invalid name %q: %s is no predeclared type, and a type is named with its package's path", name, name)
		}
		obj = universal
	} else {
		pkg, err := imports.Import(path)
		if err != nil {
			return NamedType{}, fmt.Sprintf("invalid name %q: %v", name, err)
		}
		declared, ok := pkg.Scope().Lookup(member).(*types.TypeName)
		if !ok {
			return NamedType{}, fmt.Sprintf("invalid name %q: package %s declares no type %s", name, path, member)
		}
		obj = declared
	}
	if iface && !types.IsInterface(obj.Type()) {
		return NamedType{}, fmt.Sprintf("invalid name %q: %s is no interface type", name, name)
	}
	return NamedType{Obj: obj, Name: name}, ""
}

// Implementer tells whether a type implements an interface. The interface is the one the
// type's package sees: its own declaration, or the one of the package it imports, directly or
// not, by the interface's path, so that its methods' signatures name the types the type's own do;
// the load's otherwise, for a package that does not import it, whose type can still implement an
// interface whose methods name no type of it. It keeps what it found for each package.
type Implementer struct {
	iface NamedType
	seen  map[*types.Package]*types.Interface
}

// NewImplementer returns the reader of what implements the interface iface.
func NewImplementer(iface NamedType) Implementer {
	return Implementer{iface: iface, seen: map[*types.Package]*types.Interface{}}
}

// Implements reports whether the type unit u declares implements the interface, by value or
// through its pointer; a generic type as instantiated with its own type parameters.
func (m Implementer) Implements(u chain.TypeUnit) bool {
	obj := TypeObject(u)
	if obj == nil {
		return false
	}
	iface := m.interfaceFor(obj.Pkg())
	t := ownInstance(obj.Type())
	if types.Implements(t, iface) {
		return true
	}
	_, isPointer := t.Underlying().(*types.Pointer)
	return !types.IsInterface(t) && !isPointer && types.Implements(types.NewPointer(t), iface)
}

// interfaceFor returns the interface as the package pkg sees it.
func (m Implementer) interfaceFor(pkg *types.Package) *types.Interface {
	own, _ := m.iface.Obj.Type().Underlying().(*types.Interface)
	declaring := m.iface.Obj.Pkg()
	if declaring == nil || pkg == nil {
		return own
	}
	if iface, ok := m.seen[pkg]; ok {
		return iface
	}
	iface := own
	if seen := importedAs(pkg, declaring.Path(), map[*types.Package]bool{}); seen != nil {
		if obj, ok := seen.Scope().Lookup(m.iface.Obj.Name()).(*types.TypeName); ok {
			if found, ok := obj.Type().Underlying().(*types.Interface); ok {
				iface = found
			}
		}
	}
	m.seen[pkg] = iface
	return iface
}

// importedAs returns the package of import path path that pkg is or imports, directly or not;
// nil when it neither is nor imports one.
func importedAs(pkg *types.Package, path string, visited map[*types.Package]bool) *types.Package {
	if pkg.Path() == path {
		return pkg
	}
	visited[pkg] = true
	for _, imported := range pkg.Imports() {
		if visited[imported] {
			continue
		}
		if found := importedAs(imported, path, visited); found != nil {
			return found
		}
	}
	return nil
}

// ownInstance returns a generic type instantiated with its own type parameters, whose method set
// go/types can judge; any other type as it is.
func ownInstance(t types.Type) types.Type {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeParams().Len() == 0 || named.TypeArgs().Len() > 0 {
		return t
	}
	args := make([]types.Type, named.TypeParams().Len())
	for i := range args {
		args[i] = named.TypeParams().At(i)
	}
	instance, err := types.Instantiate(nil, named, args, false)
	if err != nil {
		return t
	}
	return instance
}

// TypeObject returns the object a type unit declares; nil where its file holds no type
// information for it.
func TypeObject(u chain.TypeUnit) *types.TypeName {
	obj, _ := u.File.Info().Defs[u.Spec.Name].(*types.TypeName)
	return obj
}

// IsInterface reports whether a type unit declares an interface type, a constraint included.
func IsInterface(u chain.TypeUnit) bool {
	obj := TypeObject(u)
	return obj != nil && types.IsInterface(obj.Type())
}

// embeds reports whether a type unit declares a struct type with an embedded field of the type
// named key, or a pointer to it, or an interface type that embeds it; a field promoted from
// another embedded type does not count. A type is told by its name, path.Name or a predeclared
// type's name alone, so that a generic type's instances count as the type.
func embeds(u chain.TypeUnit, key string) bool {
	obj := TypeObject(u)
	if obj == nil {
		return false
	}
	switch t := obj.Type().Underlying().(type) {
	case *types.Struct:
		for i := range t.NumFields() {
			if field := t.Field(i); field.Embedded() && embeddedKey(field.Type()) == key {
				return true
			}
		}
	case *types.Interface:
		for i := range t.NumEmbeddeds() {
			if embeddedKey(t.EmbeddedType(i)) == key {
				return true
			}
		}
	}
	return false
}

// embeddedKey names a type, or the type a pointer points to, as an argument names it: a defined
// type by its package's path and its name, a predeclared one by its name; "" for any other.
func embeddedKey(t types.Type) string {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	switch n := types.Unalias(t).(type) {
	case *types.Named:
		if n.Obj().Pkg() == nil {
			return n.Obj().Name()
		}
		return n.Obj().Pkg().Path() + "." + n.Obj().Name()
	case *types.Basic:
		return n.Name()
	default:
		return ""
	}
}

// WithImplementing adds Implementing (keep true) or NotImplementing (keep false).
func WithImplementing(c chain.Chain[chain.TypeUnit], method, name string, keep bool) chain.Chain[chain.TypeUnit] {
	text := chain.Call(method, chain.Quoted([]string{name})...)
	iface, problem := resolveType(c.Imports, name, true)
	if problem != "" {
		return c.Invalid(text, problem)
	}
	m := NewImplementer(iface)
	return c.Narrow(text, func(u chain.TypeUnit) bool { return m.Implements(u) == keep })
}

// WithEmbedding adds Embedding (keep true) or NotEmbedding (keep false).
func WithEmbedding(c chain.Chain[chain.TypeUnit], method, name string, keep bool) chain.Chain[chain.TypeUnit] {
	text := chain.Call(method, chain.Quoted([]string{name})...)
	embedded, problem := resolveType(c.Imports, name, false)
	if problem != "" {
		return c.Invalid(text, problem)
	}
	key := embeddedKey(embedded.Obj.Type())
	return c.Narrow(text, func(u chain.TypeUnit) bool { return embeds(u, key) == keep })
}

// WithImplement adds Implement (want true) or NotImplement (want false): each type that does not
// implement the interface, or, for NotImplement, that does.
func WithImplement(c chain.Chain[chain.TypeUnit], method, name string, want bool) chain.Chain[chain.TypeUnit] {
	text := chain.Call(method, chain.Quoted([]string{name})...)
	iface, problem := resolveType(c.Imports, name, true)
	if problem != "" {
		return c.Invalid(text, problem)
	}
	return c.With(text, method, func(units []chain.TypeUnit) []chain.Finding {
		m := NewImplementer(iface)
		var found []chain.Finding
		for _, u := range units {
			switch implements := m.Implements(u); {
			case want && !implements:
				found = append(found, chain.Finding{Pos: u.Spec.Name.Pos(), Detail: "type " + u.Spec.Name.Name + ": does not implement " + name})
			case !want && implements:
				found = append(found, chain.Finding{Pos: u.Spec.Name.Pos(), Detail: "type " + u.Spec.Name.Name + ": implements " + name})
			}
		}
		return found
	})
}
