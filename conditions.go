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
	"unicode"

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
			c = c.invalid(text, "unknown var kind "+kind.String())
			c.afterVars = true
			return c
		}
		allowed[kind] = true
	}
	c = c.add(text, varsCondition(allowed, nil, files))
	c.afterVars = true
	return c
}

// varAllowance is one AllowingVar: the var it allows, and the call as written.
type varAllowance struct {
	v    qualifiedVar
	text string
}

// qualifiedVar is a package-level var by its package's import path and its name.
type qualifiedVar struct{ path, name string }

// varsCondition is HaveNoVarsExcept with the kinds it allows and the allowances written after it.
// It reports each var that neither allows, and each allowance whose var no judged file of any
// configuration declares.
func varsCondition[U any](allowed map[VarKind]bool, allowances []varAllowance, files func(U) []model.File) condition[U] {
	return condition[U]{
		name: "HaveNoVarsExcept",
		judge: func(groups []group[U]) []finding {
			var units []U
			for _, g := range groups {
				units = append(units, g.units...)
			}
			byName := map[qualifiedVar]bool{}
			for _, a := range allowances {
				byName[a.v] = true
			}
			seen := map[qualifiedVar]bool{}
			var found []finding
			for _, unit := range units {
				for _, file := range files(unit) {
					more, named := vars(file, allowed, byName)
					found = append(found, more...)
					for _, v := range named {
						seen[v] = true
					}
				}
			}
			for _, a := range allowances {
				if !seen[a.v] {
					found = append(found, finding{token.NoPos, a.text + ": stale: the files judged declare no var " + a.v.name + " of package " + a.v.path})
				}
			}
			return found
		},
		allow: func(a varAllowance) condition[U] {
			return varsCondition(allowed, append(slices.Clone(allowances), a), files)
		},
	}
}

// withAllowance adds AllowingVar to the HaveNoVarsExcept right before it.
func withAllowance[U any](c chain[U], name, reason string) chain[U] {
	text := call("AllowingVar", quoted([]string{name, reason})...)
	if !c.afterVars {
		return c.invalid(text, "follows no HaveNoVarsExcept; an allowance qualifies the one right before it")
	}
	v, ok := parseVarName(name)
	switch {
	case !ok:
		c = c.invalid(text, fmt.Sprintf("invalid name %q: a var is named by its package's import path and its name joined by a dot, path.name", name))
	case strings.TrimSpace(reason) == "":
		c = c.invalid(text, "an empty reason")
	default:
		c.text += "." + text
		// With no problem so far, the step before was a valid HaveNoVarsExcept, the last condition;
		// with one, Check judges nothing.
		if last := len(c.conditions) - 1; len(c.problems) == 0 && last >= 0 && c.conditions[last].allow != nil {
			c.conditions = slices.Clone(c.conditions)
			c.conditions[last] = c.conditions[last].allow(varAllowance{v: v, text: text})
		}
	}
	c.afterVars = true
	return c
}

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

// vars finds every package-level var of a file that is not blank, not of an allowed kind and not
// allowed by name; it returns them with each var allowed by name that the file declares.
func vars(file model.File, allowed map[VarKind]bool, byName map[qualifiedVar]bool) ([]finding, []qualifiedVar) {
	var found []finding
	var named []qualifiedVar
	embeds := embedTargets(file.Syntax())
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
				if name.Name == "_" {
					continue
				}
				if v, ok := declaredVar(file.Info(), name); ok && byName[v] {
					named = append(named, v)
					continue
				}
				kind, known := varKind(file.Info(), value, i, embeds[value])
				if !known || !allowed[kind] {
					found = append(found, finding{name.Pos(), "var " + name.Name + ": not of an allowed kind"})
				}
			}
		}
	}
	return found, named
}

// declaredVar names the package-level var that name declares, by its package's path and its name.
func declaredVar(info *types.Info, name *ast.Ident) (qualifiedVar, bool) {
	if info == nil {
		return qualifiedVar{}, false
	}
	obj := info.Defs[name]
	if obj == nil || obj.Pkg() == nil {
		return qualifiedVar{}, false
	}
	return qualifiedVar{path: obj.Pkg().Path(), name: obj.Name()}, true
}

// varKind tells the kind of the i-th var of a spec, if it is one; embedded tells that a //go:embed
// directive precedes the spec.
func varKind(info *types.Info, spec *ast.ValueSpec, i int, embedded bool) (VarKind, bool) {
	if embedded {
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
