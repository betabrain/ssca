package ssca

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// The conditions shared by several unit kinds. Each takes the chain, the condition's arguments
// and how to reach what it judges from a unit: the files of a package or a file itself, the name
// of a package, file, function or type.

// withImports adds NotImport (allowed false) or OnlyImport (allowed true).
func withImports[U any](c chain[U], name string, raw []string, allowed bool, files func(U) []model.File) chain[U] {
	text := call(name, quoted(raw)...)
	patterns, err := parsePatterns(raw)
	if err != nil {
		return c.invalid(text, err.Error())
	}
	return c.withEach(text, name, func(module model.Module, units []U) []finding {
		var found []finding
		for _, unit := range units {
			for _, file := range files(unit) {
				for _, spec := range file.Syntax().Imports {
					found = append(found, judgeImport(module, spec, patterns, allowed)...)
				}
			}
		}
		return found
	})
}

func judgeImport(module model.Module, spec *ast.ImportSpec, patterns []pattern, allowed bool) []finding {
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return []finding{{spec.Pos(), fmt.Sprintf("import %s cannot be read: %v", spec.Path.Value, err)}}
	}
	hit := matchesAny(patterns, path, module.IsStandard(path))
	switch {
	case allowed && !hit:
		return []finding{{spec.Pos(), fmt.Sprintf("imports %q, which is not allowed", path)}}
	case !allowed && hit:
		return []finding{{spec.Pos(), fmt.Sprintf("imports %q, which is forbidden", path)}}
	default:
		return nil
	}
}

// withNotCall adds NotCall: every use of a named builtin, function or method, resolved by type, in
// the regions of each unit.
func withNotCall[U any](c chain[U], names []string, regions func(U) []region) chain[U] {
	text := call("NotCall", quoted(names)...)
	forbidden, problem := resolveNames(names, func(name string) (string, error) { return useName(c.imports, name) })
	if problem != "" {
		return c.invalid(text, problem)
	}
	return c.with(text, "NotCall", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			for _, r := range regions(unit) {
				found = append(found, usesIn(r, forbidden, usedName)...)
			}
		}
		return found
	})
}

// resolveNames resolves the names a condition forbids by resolve, which returns how a use of what
// a name names is named. It returns the set of the names, or the first thing wrong with them: no
// name, an empty one, one resolve fails on, or one written otherwise than its uses are named.
func resolveNames(names []string, resolve func(string) (string, error)) (map[string]bool, string) {
	if len(names) == 0 {
		return nil, "no name"
	}
	forbidden := map[string]bool{}
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return nil, "an empty name"
		}
		written, err := resolve(name)
		switch {
		case err != nil:
			return nil, fmt.Sprintf("invalid name %q: %v", name, err)
		case written != name:
			return nil, fmt.Sprintf("invalid name %q: a use of it is named %q", name, written)
		}
		forbidden[name] = true
	}
	return forbidden, ""
}

// region is a piece of code a condition reads uses in: a syntax node, a file or a declaration, and
// the type information of its file.
type region struct {
	node ast.Node
	info *types.Info
}

// fileRegions returns each file as a region.
func fileRegions(files []model.File) []region {
	regions := make([]region, 0, len(files))
	for _, file := range files {
		regions = append(regions, region{node: file.Syntax(), info: file.Info()})
	}
	return regions
}

// usesIn finds every use in a region of an object whose name, as nameOf names it, is forbidden,
// a qualified one at its qualifier.
func usesIn(r region, forbidden map[string]bool, nameOf func(types.Object) string) []finding {
	var found []finding
	selected := map[*ast.Ident]bool{}
	ast.Inspect(r.node, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			selected[n.Sel] = true
			if name := nameOf(r.info.Uses[n.Sel]); forbidden[name] {
				found = append(found, finding{n.Pos(), "uses " + name})
			}
		case *ast.Ident:
			if name := nameOf(r.info.Uses[n]); !selected[n] && forbidden[name] {
				found = append(found, finding{n.Pos(), "uses " + name})
			}
		}
		return true
	})
	return found
}

// usedName is how NotCall names a used object: a builtin by its name, one of package unsafe with
// its package ("unsafe.Sizeof"), a function or method by its full name ("time.Now",
// "(*strings.Builder).Reset", "(*sync/atomic.Pointer[T]).Load"); "" for anything else.
func usedName(obj types.Object) string {
	switch o := obj.(type) {
	case *types.Builtin:
		if o.Pkg() != nil {
			return o.Pkg().Path() + "." + o.Name()
		}
		return o.Name()
	case *types.Func:
		return o.Origin().FullName()
	default:
		return ""
	}
}

// useName resolves a name given to NotCall, importing its package, and returns how a use of what it
// names is named, or why no use can ever match it. Besides the names usedName gives, it reads a
// method written in another receiver form, as Type.Method or without its type parameters, so that
// the caller can quote the right name.
func useName(imports types.Importer, name string) (string, error) {
	if strings.HasPrefix(name, "(") {
		end := strings.LastIndex(name, ").")
		if end < 0 {
			return "", errors.New("a method is named (path.Type).Method or (*path.Type).Method")
		}
		receiver := strings.TrimPrefix(name[1:end], "*")
		receiver, _, _ = strings.Cut(receiver, "[")
		path, typeName, _ := cutLastDot(receiver)
		return methodName(imports, path, typeName, name[end+2:])
	}
	path, member, found := cutLastDot(name)
	if !found {
		if _, ok := types.Universe.Lookup(name).(*types.Builtin); ok {
			return name, nil
		}
		return "", fmt.Errorf("%s is no builtin, and a function or method is named with its package's path", name)
	}
	pkg, err := imports.Import(path)
	if err != nil {
		if outer, typeName, ok := cutLastDot(path); ok && declaresType(imports, outer, typeName) {
			return methodName(imports, outer, typeName, member)
		}
		return "", err
	}
	switch obj := pkg.Scope().Lookup(member).(type) {
	case *types.Func, *types.Builtin:
		return usedName(obj), nil
	default:
		return "", fmt.Errorf("package %s declares no function %s", path, member)
	}
}

// methodName is the name of a use of the method of the type typeName of package path.
func methodName(imports types.Importer, path, typeName, method string) (string, error) {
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
	found, _, _ := types.LookupFieldOrMethod(recv, false, pkg, method)
	fn, ok := found.(*types.Func)
	if !ok {
		return "", fmt.Errorf("type %s.%s has no method %s", path, typeName, method)
	}
	return usedName(fn), nil
}

// declaresType reports whether the package path, as imports resolves it, declares a type typeName.
func declaresType(imports types.Importer, path, typeName string) bool {
	pkg, err := imports.Import(path)
	if err != nil {
		return false
	}
	_, ok := pkg.Scope().Lookup(typeName).(*types.TypeName)
	return ok
}

// cutLastDot splits a qualified name at its last dot after the last slash: "math/rand.Int" into
// "math/rand" and "Int".
func cutLastDot(name string) (before, after string, found bool) {
	i := strings.LastIndex(name, ".")
	if i < 0 || strings.Contains(name[i:], "/") {
		return name, "", false
	}
	return name[:i], name[i+1:], true
}

// qualifiedVar is a package-level var by its package's import path and its name.
type qualifiedVar struct{ path, name string }

// parseVarName reads a var named as path.name: an import path, none of whose elements is empty,
// "." or "..", and a Go identifier other than the blank one.
func parseVarName(name string) (qualifiedVar, bool) {
	path, ident, found := cutLastDot(name)
	if !found || !validPath(path) || !token.IsIdentifier(ident) || ident == "_" {
		return qualifiedVar{}, false
	}
	return qualifiedVar{path: path, name: ident}, true
}

// validPath reports whether path is an import path: not empty, and none of its elements empty, "."
// or "..", or holding a character that may not appear in one.
func validPath(path string) bool {
	if path == "" {
		return false
	}
	for _, elem := range strings.Split(path, "/") {
		if elem == "" || elem == "." || elem == ".." || strings.ContainsFunc(elem, notPathRune) {
			return false
		}
	}
	return true
}

// notPathRune reports whether r may not appear in an element of an import path.
func notPathRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-._~+", r)
}

// embedTargets returns the var specs of a file that a //go:embed directive precedes as go build
// reads it: nothing but blank lines and comments lie between the directive and the spec. The
// comments before a var declaration count for its spec when it holds one, grouped or not, and those
// inside a group before a spec, after the one before it, for that spec.
func embedTargets(file *ast.File) map[*ast.ValueSpec]bool {
	targets := map[*ast.ValueSpec]bool{}
	after := file.Name.End()
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			if len(gen.Specs) == 1 && embedBetween(file, after, gen.Pos()) {
				if value, ok := gen.Specs[0].(*ast.ValueSpec); ok {
					targets[value] = true
				}
			}
			from := gen.Lparen
			for _, spec := range gen.Specs {
				if value, ok := spec.(*ast.ValueSpec); ok && from.IsValid() && embedBetween(file, from, spec.Pos()) {
					targets[value] = true
				}
				from = spec.End()
			}
		}
		after = decl.End()
	}
	return targets
}

// embedBetween reports whether a //go:embed directive lies in a file between the positions from
// and to.
func embedBetween(file *ast.File, from, to token.Pos) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if comment.Pos() > from && comment.End() <= to && strings.HasPrefix(comment.Text, "//go:embed ") {
				return true
			}
		}
	}
	return false
}

// withMatchName adds MatchName; named returns a unit's label, name and position.
func withMatchName[U any](c chain[U], expr string, named func(U) (label, name string, pos token.Pos)) chain[U] {
	text := call("MatchName", quoted([]string{expr})...)
	re, err := regexp.Compile(expr)
	if err != nil {
		return c.invalid(text, "invalid regexp: "+err.Error())
	}
	return c.with(text, "MatchName", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			label, name, pos := named(unit)
			if !re.MatchString(name) {
				found = append(found, finding{pos, label + ": name does not match " + expr})
			}
		}
		return found
	})
}
