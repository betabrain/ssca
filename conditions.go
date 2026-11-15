package ssca

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"10kpm/ssca/internal/model"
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
	module := c.module
	return c.with(text, name, func(units []U) []finding {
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

// withNotCall adds NotCall: every use of a named builtin, function or method, resolved by type.
func withNotCall[U any](c chain[U], names []string, files func(U) []model.File) chain[U] {
	text := call("NotCall", quoted(names)...)
	if len(names) == 0 {
		return c.invalid(text, "no name")
	}
	forbidden := map[string]bool{}
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return c.invalid(text, "an empty name")
		}
		written, err := useName(c.imports, name)
		switch {
		case err != nil:
			return c.invalid(text, fmt.Sprintf("invalid name %q: %v", name, err))
		case written != name:
			return c.invalid(text, fmt.Sprintf("invalid name %q: a use of it is named %q", name, written))
		}
		forbidden[name] = true
	}
	return c.with(text, "NotCall", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			for _, file := range files(unit) {
				found = append(found, uses(file, forbidden)...)
			}
		}
		return found
	})
}

// uses finds every use of a forbidden function in a file, a qualified one at its qualifier.
func uses(file model.File, forbidden map[string]bool) []finding {
	info := file.Info()
	var found []finding
	selected := map[*ast.Ident]bool{}
	ast.Inspect(file.Syntax(), func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			selected[n.Sel] = true
			if name := usedName(info.Uses[n.Sel]); forbidden[name] {
				found = append(found, finding{n.Pos(), "uses " + name})
			}
		case *ast.Ident:
			if name := usedName(info.Uses[n]); !selected[n] && forbidden[name] {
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

// withVars adds HaveNoVarsExcept.
func withVars[U any](c chain[U], kinds []VarKind, files func(U) []model.File) chain[U] {
	args := make([]string, len(kinds))
	for i, kind := range kinds {
		args[i] = kind.String()
	}
	text := call("HaveNoVarsExcept", args...)
	allowed := map[VarKind]bool{}
	for _, kind := range kinds {
		if !kind.valid() {
			return c.invalid(text, "unknown var kind "+kind.String())
		}
		allowed[kind] = true
	}
	return c.with(text, "HaveNoVarsExcept", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			for _, file := range files(unit) {
				found = append(found, vars(file, allowed)...)
			}
		}
		return found
	})
}

// withAllowance adds AllowingVar to the HaveNoVarsExcept before it.
func withAllowance[U any](c chain[U], name, reason string) chain[U] {
	return c.invalid(call("AllowingVar", quoted([]string{name, reason})...), "not implemented")
}

// vars finds every package-level var of a file that is not blank, not of an allowed kind and not
// ssca's own standard-library cache.
func vars(file model.File, allowed map[VarKind]bool) []finding {
	var found []finding
	for _, decl := range file.Syntax().Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if name.Name == "_" || isStdlibCache(file.Info(), name) {
					continue
				}
				kind, known := varKind(file.Info(), gen, value, i)
				if !known || !allowed[kind] {
					found = append(found, finding{name.Pos(), "var " + name.Name + ": not of an allowed kind"})
				}
			}
		}
	}
	return found
}

// isStdlibCache reports whether name declares ssca's standard-library cache, the var stdlibs of
// package 10kpm/ssca/internal/load. It is the one exception to ssca's rule against package-level
// state, by the owner's choice (decision nehegqjq), and it is named here, by its name and its
// package's path, so that every rule applied to ssca sees it as allowed and nothing else as allowed
// with it.
func isStdlibCache(info *types.Info, name *ast.Ident) bool {
	if info == nil {
		return false
	}
	obj := info.Defs[name]
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "10kpm/ssca/internal/load" && obj.Name() == "stdlibs"
}

// varKind tells the kind of the i-th var of a spec, if it is one.
func varKind(info *types.Info, gen *ast.GenDecl, spec *ast.ValueSpec, i int) (VarKind, bool) {
	if hasEmbed(docOf(gen, spec.Doc)) {
		return Embedded, true
	}
	if len(spec.Values) != len(spec.Names) {
		return 0, false
	}
	init, ok := ast.Unparen(spec.Values[i]).(*ast.CallExpr)
	if !ok {
		return 0, false
	}
	var callee *ast.Ident
	switch fun := ast.Unparen(init.Fun).(type) {
	case *ast.SelectorExpr:
		callee = fun.Sel
	case *ast.Ident:
		callee = fun
	default:
		return 0, false
	}
	switch usedName(info.Uses[callee]) {
	case "errors.New", "fmt.Errorf":
		return SentinelError, true
	case "regexp.MustCompile":
		return CompiledRegexp, true
	default:
		return 0, false
	}
}

// docOf is the doc comment of a spec: its own, or its declaration's when the declaration is not a
// parenthesized group.
func docOf(gen *ast.GenDecl, own *ast.CommentGroup) *ast.CommentGroup {
	if own == nil && !gen.Lparen.IsValid() {
		return gen.Doc
	}
	return own
}

func hasEmbed(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:embed ") {
			return true
		}
	}
	return false
}

// withNoInit adds HaveNoInit.
func withNoInit[U any](c chain[U], files func(U) []model.File) chain[U] {
	return c.with("HaveNoInit()", "HaveNoInit", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			for _, file := range files(unit) {
				found = append(found, inits(file)...)
			}
		}
		return found
	})
}

// inits finds every init function of a file: a top-level func named init without a receiver.
func inits(file model.File) []finding {
	var found []finding
	for _, decl := range file.Syntax().Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
			found = append(found, finding{fn.Name.Pos(), "declares func init"})
		}
	}
	return found
}

// withNameMatching adds HaveNameMatching; named returns a unit's label, name and position.
func withNameMatching[U any](c chain[U], expr string, named func(U) (label, name string, pos token.Pos)) chain[U] {
	text := call("HaveNameMatching", quoted([]string{expr})...)
	re, err := regexp.Compile(expr)
	if err != nil {
		return c.invalid(text, "invalid regexp: "+err.Error())
	}
	return c.with(text, "HaveNameMatching", func(units []U) []finding {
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

// errNoDoc and errDocStart are what a doc comment can lack.
var (
	errNoDoc    = errors.New("no doc comment")
	errDocStart = errors.New("doc comment does not start with")
)

// judgeDoc checks that doc starts with name, after one of the articles when any are given and name
// is not that article itself.
func judgeDoc(doc *ast.CommentGroup, name string, articles ...string) error {
	if doc == nil {
		return errNoDoc
	}
	words := strings.Fields(doc.Text())
	if len(words) == 0 {
		return errNoDoc
	}
	if words[0] != name && len(words) > 1 && slices.Contains(articles, words[0]) {
		words = words[1:]
	}
	if words[0] != name {
		return fmt.Errorf("%w %s", errDocStart, name)
	}
	return nil
}
