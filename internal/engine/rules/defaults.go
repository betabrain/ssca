package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// The defaults a Load can opt out of (spec ADR-0011), judged with the fixed test-shape default
// once per module and configuration, inside the load: each refusal names its rule, a Default, and
// its scope, so that each Load leaves out what its own opt-outs name from the refusals kept with
// the module.

// scoped is one refusal of an opt-out-able default: where it is, what it says, and the scope an
// opt-out names to leave it out.
type scoped struct {
	pos    token.Pos
	detail string
	scope  string
}

// refusals is the judge Load hands the loader: the refusals of the fixed test shape
// (shapeRefusals) under every convention of markers, each carrying the convention it holds under,
// so that each Load keeps its own convention's (spec ADR-0021), and those of every opt-out-able
// default over the packages the load walked, each file:line:col: detail [Rule], the file named as
// its syntax tree names it, by its absolute path.
func refusals[R LoaderRefusal](module model.Module) []R {
	var out []R
	for _, c := range conventions() {
		for _, text := range shapeRefusals(module, c) {
			out = append(out, R{Text: text, Markers: c.String()})
		}
	}
	units := chain.TestsOf(chain.FilesOf(module.Packages()))
	statements := statementRefusals(module)
	rules := []struct {
		rule  Default
		found []scoped
	}{
		{Plugin, importRefusals(module, "plugin", ", which loads code no rule reads")},
		{Templates, append(importRefusals(module, "text/template", ", whose templates reach methods by name"),
			importRefusals(module, "html/template", ", whose templates reach methods by name")...)},
		{Skip, skipRefusals(module, units)},
		{Fallthrough, statements[token.FALLTHROUGH]},
		{NakedReturn, statements[token.RETURN]},
		{Goto, statements[token.GOTO]},
		{PackageVar, varRefusals(module)},
		{Init, initRefusals(module)},
		{DocComment, docRefusals(module)},
	}
	for _, r := range rules {
		for _, s := range r.found {
			text := module.Fset().PositionFor(s.pos, false).String() + ": " + s.detail + " [" + r.rule.String() + "]"
			out = append(out, R{Text: text, Rule: r.rule.String(), Scope: s.scope})
		}
	}
	return out
}

// importRefusals refuses each import of path in the files of the packages, at its path, saying
// why, scoped to the package, by its import path.
func importRefusals(module model.Module, path, why string) []scoped {
	var found []scoped
	for _, pkg := range module.Packages() {
		for _, file := range pkg.Files() {
			for _, spec := range file.Syntax().Imports {
				if p, err := strconv.Unquote(spec.Path.Value); err == nil && p == path {
					found = append(found, scoped{spec.Path.Pos(), "package " + pkg.Path() + " imports " + path + why, pkg.Path()})
				}
			}
		}
	}
	return found
}

// statementRefusals refuses, in every file of the packages, each fallthrough statement
// (token.FALLTHROUGH), each return without results in a function or function literal with named
// results (token.RETURN), and each goto outside a test, whose own the test shape refuses
// (token.GOTO), each scoped to the declaration it lies in.
func statementRefusals(module model.Module) map[token.Token][]scoped {
	found := map[token.Token][]scoped{}
	for _, pkg := range module.Packages() {
		for _, file := range pkg.Files() {
			info := file.Info()
			var stack []ast.Node
			ast.Inspect(file.Syntax(), func(node ast.Node) bool {
				if node == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				stack = append(stack, node)
				in := func() string { return declaredIn(info, stack, node.Pos()) }
				switch n := node.(type) {
				case *ast.BranchStmt:
					switch {
					case n.Tok == token.FALLTHROUGH:
						found[token.FALLTHROUGH] = append(found[token.FALLTHROUGH], scoped{n.Pos(), "a fallthrough in " + in() + ", which runs the next case without its condition", in()})
					case n.Tok == token.GOTO && !inTest(file, stack):
						found[token.GOTO] = append(found[token.GOTO], scoped{n.Pos(), "a goto in " + in() + ", which jumps where the code's structure does not lead", in()})
					}
				case *ast.ReturnStmt:
					if len(n.Results) == 0 && namedResults(innermostFunc(stack)) {
						found[token.RETURN] = append(found[token.RETURN], scoped{n.Pos(), "a naked return in " + in() + ", which hides what it returns", in()})
					}
				}
				return true
			})
		}
	}
	return found
}

// inTest reports whether a path of nodes from a file down leads through a test go test runs.
func inTest(file model.File, stack []ast.Node) bool {
	for _, node := range stack {
		if fn, ok := node.(*ast.FuncDecl); ok {
			return file.IsTest() && chain.IsTest(file, fn)
		}
	}
	return false
}

// namedResults reports whether fn, a function declaration or literal, names its results.
func namedResults(fn ast.Node) bool {
	var typ *ast.FuncType
	switch f := fn.(type) {
	case *ast.FuncDecl:
		typ = f.Type
	case *ast.FuncLit:
		typ = f.Type
	default:
		return false
	}
	return typ.Results != nil && len(typ.Results.List) > 0 && len(typ.Results.List[0].Names) > 0
}

// varRefusals refuses each package-level var of the packages' files but the blank identifier: in
// a non-test file, one that is no sentinel error, compiled regexp or embed target (GO-09); in a test
// file, every one. Each is scoped to the var, path.name.
func varRefusals(module model.Module) []scoped {
	var found []scoped
	for _, pkg := range module.Packages() {
		for _, file := range pkg.Files() {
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
						scope := declaredVar(file.Info(), name, pkg.Path())
						switch {
						case file.IsTest():
							found = append(found, scoped{name.Pos(), "declares var " + scope + ", a package-level var of a test file", scope})
						case !embeds[value] && !allowedValue(file.Info(), value, i):
							found = append(found, scoped{name.Pos(), "declares var " + scope +
								", a package-level var other than a sentinel error, a compiled regexp or an embed target", scope})
						}
					}
				}
			}
		}
	}
	return found
}

// declaredVar names the package-level var that name declares, by its package's path and its name;
// by path, the package's, when the type information holds no object for it.
func declaredVar(info *types.Info, name *ast.Ident, path string) string {
	if obj := info.Defs[name]; obj != nil && obj.Pkg() != nil {
		path = obj.Pkg().Path()
	}
	return path + "." + name.Name
}

// allowedValue reports whether the i-th var of a spec is a sentinel error, made by errors.New or
// fmt.Errorf, or a compiled regexp, made by regexp.MustCompile.
func allowedValue(info *types.Info, spec *ast.ValueSpec, i int) bool {
	if len(spec.Values) != len(spec.Names) {
		return false
	}
	init, ok := ast.Unparen(spec.Values[i]).(*ast.CallExpr)
	if !ok {
		return false
	}
	var callee *ast.Ident
	switch fun := ast.Unparen(init.Fun).(type) {
	case *ast.SelectorExpr:
		callee = fun.Sel
	case *ast.Ident:
		callee = fun
	default:
		return false
	}
	switch UsedName(info.Uses[callee]) {
	case "errors.New", "fmt.Errorf", "regexp.MustCompile":
		return true
	default:
		return false
	}
}

// initRefusals refuses each func init declared at the top level of the packages' files, test files
// included; a method named init is none. Each is scoped to its package's init functions,
// path.init, an external test package's by its path with _test.
func initRefusals(module model.Module) []scoped {
	var found []scoped
	for _, pkg := range module.Packages() {
		for _, file := range pkg.Files() {
			for _, decl := range file.Syntax().Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || fn.Name.Name != "init" {
					continue
				}
				path := pkg.Path()
				if obj := file.Info().Defs[fn.Name]; obj != nil && obj.Pkg() != nil {
					path = obj.Pkg().Path()
				}
				scope := path + ".init"
				found = append(found, scoped{fn.Name.Pos(), "declares func " + scope + ", which runs before every test and main", scope})
			}
		}
	}
	return found
}
