package ssca

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"10kpm/ssca/internal/model"
)

// export is one name a package exports: a top-level name, or Type.Member.
type export struct {
	name string
	pos  token.Pos
}

// withExports adds ExportExactly: the exports of each selected package are exactly names.
func withExports(c chain[model.Package], names []string) chain[model.Package] {
	text := call("ExportExactly", quoted(names)...)
	if len(names) == 0 {
		return c.invalid(text, "no name")
	}
	listed := map[string]bool{}
	for _, name := range names {
		if !validExport(name) {
			return c.invalid(text, fmt.Sprintf("invalid name %q: want an exported identifier, or two joined by a dot", name))
		}
		if listed[name] {
			return c.invalid(text, fmt.Sprintf("%q listed twice", name))
		}
		listed[name] = true
	}
	return c.with(text, "ExportExactly", func(units []model.Package) []finding {
		var found []finding
		for _, pkg := range units {
			label := "package " + pkg.Name() + ": "
			declared := map[string]bool{}
			for _, e := range exportsOf(pkg) {
				declared[e.name] = true
				if !listed[e.name] {
					found = append(found, finding{e.pos, label + "exports " + e.name + ", which is not listed"})
				}
			}
			for _, name := range names {
				if !declared[name] {
					found = append(found, finding{packagePos(pkg), label + "does not export " + name + ", which is listed"})
				}
			}
		}
		return found
	})
}

// validExport reports whether name is an exported identifier, or two joined by a dot.
func validExport(name string) bool {
	parts := strings.Split(name, ".")
	if len(parts) > 2 {
		return false
	}
	for _, part := range parts {
		if !token.IsIdentifier(part) || !token.IsExported(part) {
			return false
		}
	}
	return true
}

// exportsOf returns the names the non-test files of a package export, in declaration order.
func exportsOf(pkg model.Package) []export {
	var out []export
	for _, file := range nonTestFiles(pkg) {
		for _, decl := range file.Syntax().Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				base := receiverBase(d)
				switch {
				case base == "":
					out = exported(out, d.Name.Name, d.Name.Pos())
				case token.IsExported(base):
					out = exported(out, base+"."+d.Name.Name, d.Name.Pos())
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					out = append(out, specExports(spec)...)
				}
			}
		}
	}
	return out
}

// specExports returns the exported names of a const, var or type spec, an exported type's
// declared fields and interface methods included.
func specExports(spec ast.Spec) []export {
	var out []export
	switch s := spec.(type) {
	case *ast.ValueSpec:
		for _, name := range s.Names {
			out = exported(out, name.Name, name.Pos())
		}
	case *ast.TypeSpec:
		if !s.Name.IsExported() {
			return nil
		}
		out = exported(out, s.Name.Name, s.Name.Pos())
		for _, member := range members(s.Type) {
			out = exported(out, s.Name.Name+"."+member.Name, member.Pos())
		}
	}
	return out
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
