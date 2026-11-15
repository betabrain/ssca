package load

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode"
)

// A package of a module that go.mod requires is opaque: Load reads none of its files. An import of
// it type-checks as a package that declares nothing, under the name the import path suggests, so
// that the module's own code loads and every name it takes from the package is left without a type.
// A type of the module that embeds a type of such a package gains members the loader cannot see:
// the errors that follow from that, at a selector naming one and at the type's use as an interface
// value, are dropped too, and the selector is left without a type.

// errOpaque is what the loader answers an import of a required module with; go/types reports it at
// the import, and the loader drops that report.
var errOpaque = errors.New("a package of a required module, which ssca does not read")

// requiredModule reports whether path is a package of a module that go.mod requires.
func (l *loader) requiredModule(path string) bool {
	for _, module := range l.requires {
		if path == module || strings.HasPrefix(path, module+"/") {
			return true
		}
	}
	return false
}

// isOpaque reports whether an import of path resolves to an opaque package: path is neither of the
// module nor of the standard library, and a module that go.mod requires holds it.
func (l *loader) isOpaque(path string) bool {
	if l.inModule(path) || !l.requiredModule(path) {
		return false
	}
	_, standard := l.std.dirOf(path, false)
	return !standard
}

// markOpaque records the position of each import of file that resolves to an opaque package.
func (l *loader) markOpaque(file *ast.File) {
	for _, spec := range file.Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && l.isOpaque(path) {
			l.opaque[spec.Path.Pos()] = true
		}
	}
}

// record keeps an error of the type-checker that checked files into info, at its position as the
// file holds it, whatever //line directives say, but the errors an opaque package explains: the
// report of an import of one, and those of the members a type gains from an opaque type it embeds.
func (l *loader) record(err error, files []*ast.File, info *types.Info) {
	var typeErr types.Error
	if !errors.As(err, &typeErr) {
		l.errs = append(l.errs, err)
		return
	}
	if l.opaque[typeErr.Pos] || explainedByOpaque(typeErr, files, info) {
		return
	}
	l.errs = append(l.errs, fmt.Errorf("%s: %s", l.fset.PositionFor(typeErr.Pos, false), typeErr.Msg))
}

// explainedByOpaque reports whether a type error is one of the two that a type embedding an opaque
// type causes, the members it gains from it being unknown: a selector on a value of such a type
// that names no member it declares ("x.f undefined (type T has no field or method f)"), and the use
// of such a value, the outermost expression at the error's position, where an interface is wanted
// ("T does not implement I (missing method M)").
func explainedByOpaque(err types.Error, files []*ast.File, info *types.Info) bool {
	switch {
	case strings.Contains(err.Msg, "has no field or method"):
		sel := selectorAt(files, err.Pos)
		return sel != nil && embedsOpaque(info.TypeOf(sel.X), map[types.Type]bool{})
	case strings.Contains(err.Msg, "(missing method "):
		var outer ast.Expr
		for expr := range info.Types {
			if expr.Pos() == err.Pos && (outer == nil || expr.End() > outer.End()) {
				outer = expr
			}
		}
		return outer != nil && embedsOpaque(info.TypeOf(outer), map[types.Type]bool{})
	default:
		return false
	}
}

// selectorAt returns the selector expression of files whose selected name is at pos, or nil.
func selectorAt(files []*ast.File, pos token.Pos) *ast.SelectorExpr {
	var found *ast.SelectorExpr
	for _, file := range files {
		if pos < file.FileStart || pos > file.FileEnd {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Pos() == pos {
				found = sel
			}
			return found == nil && node != nil && node.Pos() <= pos && pos < node.End()
		})
	}
	return found
}

// embedsOpaque reports whether t, through a pointer, is a struct or an interface that embeds a type
// of an opaque package, which go/types leaves invalid, directly or through other embedded types.
func embedsOpaque(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	var embedded []types.Type
	switch under := t.Underlying().(type) {
	case *types.Struct:
		for field := range under.Fields() {
			if field.Embedded() {
				embedded = append(embedded, field.Type())
			}
		}
	case *types.Interface:
		for i := range under.NumEmbeddeds() {
			embedded = append(embedded, under.EmbeddedType(i))
		}
	}
	for _, e := range embedded {
		if e == types.Typ[types.Invalid] || embedsOpaque(e, seen) {
			return true
		}
	}
	return false
}

// opaquePackage is the package an import of path resolves to: empty, named as goimports assumes a
// package is named: the last element of the path that is not a major version (v2, v3, ...),
// without a go- prefix, cut at its first character that cannot be in an identifier.
func opaquePackage(path string) *types.Package {
	elements := strings.Split(path, "/")
	name := elements[len(elements)-1]
	if len(elements) > 1 && isMajorVersion(name) {
		name = elements[len(elements)-2]
	}
	name = strings.TrimPrefix(name, "go-")
	if i := strings.IndexFunc(name, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }); i >= 0 {
		name = name[:i]
	}
	return types.NewPackage(path, name)
}

// isMajorVersion reports whether a path element is a major version suffix: v and a number from 2.
func isMajorVersion(element string) bool {
	number, ok := strings.CutPrefix(element, "v")
	n, err := strconv.Atoi(number)
	return ok && err == nil && n >= 2 && strconv.Itoa(n) == number
}
