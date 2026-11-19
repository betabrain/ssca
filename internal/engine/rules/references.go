package rules

import (
	"fmt"
	"go/types"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
)

// NotReference forbids every use of a declaration, called or not: NotCall's names, and a
// package-level var, const or type, or a struct field by its type. Its names resolve as NotCall's
// do, against the module's packages and the standard library whether the loaded code imports
// them or not, and a use is told by the object go/types records for it, so that an alias does not
// hide it and a local of the same name is not one.

// WithNotReference adds NotReference: every use of a named declaration, resolved by type, in the
// regions of each unit.
func WithNotReference[U any](c chain.Chain[U], names []string, regions func(U) []Region) chain.Chain[U] {
	text := chain.Call("NotReference", chain.Quoted(names)...)
	forbidden, problem := resolveNames(names, func(name string) (string, error) { return referenceName(c.Imports, name) })
	if problem != "" {
		return c.Invalid(text, problem)
	}
	fields := map[string]bool{}
	for name := range forbidden {
		if _, last, found := CutLastDot(name); found {
			fields[last] = true
		}
	}
	return c.With(text, "NotReference", func(units []U) []chain.Finding {
		namer := referenceNamer{fields: fields, owners: map[*types.Var]string{}}
		var found []chain.Finding
		for _, unit := range units {
			for _, r := range regions(unit) {
				found = append(found, usesIn(r, forbidden, namer.name)...)
			}
		}
		return found
	})
}

// referenceNamer names the objects uses refer to as NotReference names them. Naming a field means
// finding the struct type that declares it, so it names only the fields whose name is the last
// element of a forbidden name, and keeps what it found.
type referenceNamer struct {
	fields map[string]bool
	owners map[*types.Var]string
}

// name is how NotReference names a used object: as NotCall names a builtin, function or method; a
// package-level var, const or type by its package's path and its name ("os.Args"); a field of a
// struct type its package declares by the type ("net/http.Request.Header"); "" for anything else, a
// local, a label, a package or a field of an unnamed struct among them.
func (n referenceNamer) name(obj types.Object) string {
	switch o := obj.(type) {
	case *types.Builtin, *types.Func:
		return UsedName(obj)
	case *types.Var:
		if !o.IsField() {
			return PackageLevelName(o)
		}
		if !n.fields[o.Name()] {
			return ""
		}
		owner, known := n.owners[o]
		if !known {
			owner = FieldName(o)
			n.owners[o] = owner
		}
		return owner
	case *types.Const, *types.TypeName:
		return PackageLevelName(obj)
	default:
		return ""
	}
}

// PackageLevelName names a declaration of a package's scope by the package's path and its name;
// "" for one of a narrower scope or of the universe.
func PackageLevelName(obj types.Object) string {
	if obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return ""
	}
	return obj.Pkg().Path() + "." + obj.Name()
}

// FieldName names a field by the struct type of its package's scope that declares it, the generic
// type for a field of an instance ("10kpm/x.List.Head"); "" when no such type declares it.
func FieldName(field *types.Var) string {
	field = field.Origin()
	pkg := field.Pkg()
	if pkg == nil {
		return ""
	}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || typeName.IsAlias() {
			continue
		}
		fields, ok := typeName.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		for i := range fields.NumFields() {
			if fields.Field(i) == field {
				return pkg.Path() + "." + typeName.Name() + "." + field.Name()
			}
		}
	}
	return ""
}

// referenceName resolves a name given to NotReference, importing its package, and returns how a use
// of what it names is named, or why no use can ever match it: a builtin by its name, a method as
// NotCall names one, a declaration of a package's scope by the package's path and its name, and a
// field or method of a type by the type's (path.Type.Member), a method then named as NotCall names
// it and a promoted field by the type that declares it, so that the caller can quote the right
// name.
func referenceName(imports types.Importer, name string) (string, error) {
	if strings.HasPrefix(name, "(") {
		return useName(imports, name)
	}
	path, member, found := CutLastDot(name)
	if !found {
		if _, ok := types.Universe.Lookup(name).(*types.Builtin); ok {
			return name, nil
		}
		return "", fmt.Errorf("%s is no builtin, and a declaration is named with its package's path", name)
	}
	pkg, err := imports.Import(path)
	if err != nil {
		if outer, typeName, ok := CutLastDot(path); ok && declaresType(imports, outer, typeName) {
			return memberName(imports, outer, typeName, member)
		}
		return "", err
	}
	obj := pkg.Scope().Lookup(member)
	switch obj.(type) {
	case *types.Builtin, *types.Func:
		return UsedName(obj), nil
	case *types.Var, *types.Const, *types.TypeName:
		return PackageLevelName(obj), nil
	default:
		return "", fmt.Errorf("package %s declares no %s", path, member)
	}
}

// memberName is the name of a use of the field or method member of the type typeName of package
// path: a method's as NotCall names it, a field's by the struct type that declares it.
func memberName(imports types.Importer, path, typeName, member string) (string, error) {
	pkg, err := imports.Import(path)
	if err != nil {
		return "", err
	}
	obj, ok := pkg.Scope().Lookup(typeName).(*types.TypeName)
	if !ok {
		return "", fmt.Errorf("package %s declares no type %s", path, typeName)
	}
	recv := obj.Type()
	if !types.IsInterface(recv) {
		recv = types.NewPointer(recv) // its method set holds the methods of both receivers
	}
	found, _, _ := types.LookupFieldOrMethod(recv, false, pkg, member)
	switch m := found.(type) {
	case *types.Func:
		return UsedName(m), nil
	case *types.Var:
		if name := FieldName(m); name != "" {
			return name, nil
		}
		return "", fmt.Errorf("field %s of type %s.%s is declared by an unnamed struct type", member, path, typeName)
	default:
		return "", fmt.Errorf("type %s.%s has no field or method %s", path, typeName, member)
	}
}
