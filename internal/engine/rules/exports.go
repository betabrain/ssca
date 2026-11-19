package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// export is one name a package exports: a top-level name, or Type.Member.
type export struct {
	name string
	pos  token.Pos
}

// WithExports adds ExportExactly: the exports of each selected package, in the union of the
// configurations that build it, are exactly names.
func WithExports(c chain.Chain[model.Package], names []string) chain.Chain[model.Package] {
	text := chain.Call("ExportExactly", chain.Quoted(names)...)
	if len(names) == 0 {
		return c.Invalid(text, "no name")
	}
	listed := map[string]bool{}
	for _, name := range names {
		if !validExport(name) {
			return c.Invalid(text, fmt.Sprintf("invalid name %q: want an exported identifier, or an identifier and an exported one joined by a dot", name))
		}
		if listed[name] {
			return c.Invalid(text, fmt.Sprintf("%q listed twice", name))
		}
		listed[name] = true
	}
	return c.With(text, "ExportExactly", func(units []model.Package) []chain.Finding {
		var found []chain.Finding
		for _, variants := range byPath(units) {
			label := "package " + variants[0].Name() + ": "
			declared := map[string]bool{}
			for _, pkg := range variants {
				for _, e := range exportsOf(pkg) {
					declared[e.name] = true
					if !listed[e.name] {
						found = append(found, chain.Finding{Pos: e.pos, Detail: label + "exports " + e.name + ", which is not listed"})
					}
				}
			}
			for _, name := range names {
				if !declared[name] {
					found = append(found, chain.Finding{Pos: chain.PackagePos(variants[0]), Detail: label + "does not export " + name + ", which is listed"})
				}
			}
		}
		return found
	})
}

// byPath returns the packages by import path, in the order of their first, each path with the
// package of every configuration that builds it: their surface is the union of what each exports.
func byPath(pkgs []model.Package) [][]model.Package {
	var out [][]model.Package
	index := map[string]int{}
	for _, pkg := range pkgs {
		i, ok := index[pkg.Path()]
		if !ok {
			i = len(out)
			index[pkg.Path()] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], pkg)
	}
	return out
}

// validExport reports whether name is an exported identifier, or an identifier and an exported one
// joined by a dot: the type may be unexported when the exported names reach it.
func validExport(name string) bool {
	parts := strings.Split(name, ".")
	if len(parts) > 2 {
		return false
	}
	for _, part := range parts {
		if !token.IsIdentifier(part) {
			return false
		}
	}
	return token.IsExported(parts[len(parts)-1])
}

// exportsOf returns the names the non-test files of a package export, in declaration order: its
// exported top-level names, and the members of its exported types and of the unexported types
// those reach.
func exportsOf(pkg model.Package) []export {
	files := chain.NonTestFiles(pkg)
	reached := reachedTypes(files)
	var out []export
	for _, file := range files {
		for _, decl := range file.Syntax().Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				base := chain.ReceiverBase(file.Info(), d)
				switch {
				case base == "":
					out = exported(out, d.Name.Name, d.Name.Pos())
				case token.IsExported(base) || reached[base]:
					out = exported(out, base+"."+d.Name.Name, d.Name.Pos())
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					out = append(out, specExports(file.Info(), spec, reached)...)
				}
			}
		}
	}
	return out
}

// specExports returns the exported names of a const, var or type spec: an exported type's name,
// and the members of an exported or a reached type: its declared fields and interface methods,
// and the members promoted into it from unexported embedded types; an exported var's name, and the
// fields of the unnamed struct it is declared with.
func specExports(info *types.Info, spec ast.Spec, reached map[string]bool) []export {
	var out []export
	switch s := spec.(type) {
	case *ast.ValueSpec:
		for _, name := range s.Names {
			if !name.IsExported() {
				continue
			}
			out = exported(out, name.Name, name.Pos())
			for _, field := range structFields(info.Defs[name]) {
				out = exported(out, name.Name+"."+field.name, field.pos)
			}
		}
	case *ast.TypeSpec:
		if !s.Name.IsExported() && !reached[s.Name.Name] {
			return nil
		}
		out = exported(out, s.Name.Name, s.Name.Pos())
		for _, member := range members(s.Type) {
			out = exported(out, s.Name.Name+"."+member.Name, member.Pos())
		}
		for _, member := range promoted(info, s) {
			out = exported(out, s.Name.Name+"."+member.name, member.pos)
		}
	}
	return out
}

// structFields returns the exported fields of the unnamed struct type a var is declared with,
// directly or through a pointer, and the members the struct gains from the unexported types it
// embeds; none for a var of any other type, or for a const.
func structFields(obj types.Object) []member {
	v, ok := obj.(*types.Var)
	if !ok {
		return nil
	}
	t := types.Unalias(v.Type())
	if ptr, isPtr := t.(*types.Pointer); isPtr {
		t = types.Unalias(ptr.Elem())
	}
	st, isStruct := t.(*types.Struct)
	if !isStruct {
		return nil
	}
	return append(declaredFields(st), promotedFields(st, st, v.Pkg())...)
}

// exported appends the name to out when its last part is exported.
func exported(out []export, name string, pos token.Pos) []export {
	if last := name[strings.LastIndex(name, ".")+1:]; token.IsExported(last) {
		return append(out, export{name: name, pos: pos})
	}
	return out
}

// members returns the names a struct or interface type declares itself: its fields, an embedded
// field by its type's name, and its interface's methods; embedded interfaces declare none.
func members(expr ast.Expr) []*ast.Ident {
	var fields *ast.FieldList
	switch t := expr.(type) {
	case *ast.StructType:
		fields = t.Fields
	case *ast.InterfaceType:
		fields = t.Methods
	default:
		return nil
	}
	_, isStruct := expr.(*ast.StructType)
	var out []*ast.Ident
	for _, field := range fields.List {
		switch {
		case len(field.Names) > 0:
			out = append(out, field.Names...)
		case isStruct:
			if name := embeddedName(field.Type); name != nil {
				out = append(out, name)
			}
		}
	}
	return out
}

// embeddedName is the name of an embedded field: its type's name, without pointer, package or
// type arguments.
func embeddedName(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.SelectorExpr:
			return e.Sel
		case *ast.Ident:
			return e
		default:
			return nil
		}
	}
}
