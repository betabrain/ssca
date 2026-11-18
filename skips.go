package ssca

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"10kpm/ssca/internal/model"
)

// NotSkip and its allowances: a skip in a test, or in a function of its module that the test
// calls or takes as a value, directly or not, or in the value a package-level var of the module it
// uses is declared with; and every other skip written in the code the tests' binaries hold.

// skipAllowance is one AllowingSkip: the function it allows by name, and the call as written.
type skipAllowance struct {
	name string
	text string
}

// withNotSkip adds NotSkip.
func withNotSkip(c chain[testUnit]) chain[testUnit] {
	c = c.add("NotSkip()", skipCondition(nil))
	c.afterSkip = true
	return c
}

// skipCondition is NotSkip with the allowances written after it, over the tests of each build
// configuration's module. It reports each skip a test reaches in a function no allowance names, and
// each allowance whose function no test of any configuration reaches with a skip.
func skipCondition(allowances []skipAllowance) condition[testUnit] {
	return condition[testUnit]{
		name: "NotSkip",
		judge: func(groups []group[testUnit]) []finding {
			allowed := map[string]bool{}
			for _, a := range allowances {
				allowed[a.name] = true
			}
			seen := map[string]bool{}
			var found []finding
			for _, g := range groups {
				found = append(found, skipFindings(g.module, g.units, allowed, seen)...)
			}
			for _, a := range allowances {
				if !seen[a.name] {
					found = append(found, finding{token.NoPos, a.text + ": stale: no test judged skips in " + a.name})
				}
			}
			return found
		},
		allowSkip: func(a skipAllowance) condition[testUnit] {
			return skipCondition(append(slices.Clone(allowances), a))
		},
	}
}

// skipFindings reports, over the tests of one configuration's module, each skip a test reaches in
// a function allowed does not name, and every other skip written in the code their binaries hold;
// it records in seen each allowed function a test reaches with a skip.
func skipFindings(module model.Module, units []testUnit, allowed, seen map[string]bool) []finding {
	reached := map[token.Pos]bool{}
	bodies := bodiesOf(module)
	var found []finding
	for _, u := range units {
		test, _ := u.file.Info().Defs[u.decl.Name].(*types.Func)
		for _, s := range skipsOf(u, bodies) {
			reached[s.pos] = true
			if allowed[s.in] {
				seen[s.in] = true
				continue
			}
			detail := u.label() + " skips"
			if s.in != funcName(test) {
				detail += " in " + s.in
			}
			found = append(found, finding{s.pos, detail})
		}
	}
	for _, s := range skipsWritten(binaryFiles(module, units)) {
		if !reached[s.pos] && !allowed[s.in] {
			found = append(found, finding{s.pos, "a skip in " + s.in + " that no judged test is followed into: a call that is not followed, such as one the standard library makes through an interface, can reach it"})
		}
	}
	return found
}

// bodies are the functions and methods with a body of every package of a module, the imported ones
// included, and the values its package-level vars are declared with, each by the position of its
// name and with the type information of its file. A position names one declaration whichever
// variant of its package type-checked the use that leads to it.
type bodies struct {
	funcs map[token.Pos]helper
	vars  map[token.Pos]declared
}

// declared is the value a package-level var is declared with: the expression of its name, or the
// one call that gives several names their values.
type declared struct {
	value ast.Expr
	info  *types.Info
}

func bodiesOf(module model.Module) bodies {
	b := bodies{funcs: map[token.Pos]helper{}, vars: map[token.Pos]declared{}}
	for _, pkg := range slices.Concat(module.Packages(), module.Imported()) {
		for _, file := range pkg.Files() {
			for _, decl := range file.Syntax().Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Body != nil {
						b.funcs[d.Name.Pos()] = helper{decl: d, info: file.Info()}
					}
				case *ast.GenDecl:
					b.addVars(d, file.Info())
				}
			}
		}
	}
	return b
}

// addVars records the values of the vars a declaration declares.
func (b bodies) addVars(gen *ast.GenDecl, info *types.Info) {
	if gen.Tok != token.VAR {
		return
	}
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for i, name := range value.Names {
			switch len(value.Values) {
			case len(value.Names):
				b.vars[name.Pos()] = declared{value: value.Values[i], info: info}
			case 1:
				b.vars[name.Pos()] = declared{value: value.Values[0], info: info}
			}
		}
	}
}

// skip is one use of Skip, Skipf or SkipNow, a call or a method value: where it is, and the
// function it is in, named as an allowance names it.
type skip struct {
	pos token.Pos
	in  string
}

// skipsOf returns the skips a test makes in its body or in the functions of its module it calls or
// takes as a value, directly or not, each function followed once.
func skipsOf(u testUnit, b bodies) []skip {
	test, _ := u.file.Info().Defs[u.decl.Name].(*types.Func)
	seen := map[token.Pos]bool{u.decl.Name.Pos(): true}
	// skipsIn finds the skips in body: each use of Skip, Skipf or SkipNow of package testing or of
	// any interface, called or taken as a value; those of each function of the module it uses,
	// called or taken as a value, a method of an interface followed into the module's methods of its
	// name; and those of the value each package-level var of the module it uses is declared with.
	var skipsIn func(body ast.Node, info *types.Info, in string) []skip
	skipsIn = func(body ast.Node, info *types.Info, in string) []skip {
		var out []skip
		var visit func(node ast.Node) bool
		visit = func(node ast.Node) bool {
			var name *ast.Ident
			switch n := node.(type) {
			case *ast.SelectorExpr:
				name = n.Sel
				ast.Inspect(n.X, visit)
			case *ast.Ident:
				name = n
			default:
				return true
			}
			if v, ok := info.Uses[name].(*types.Var); ok {
				if d, ok := b.vars[v.Pos()]; ok && !seen[v.Pos()] {
					seen[v.Pos()] = true
					out = append(out, skipsIn(d.value, d.info, v.Pkg().Path()+"."+v.Name())...)
				}
				return false
			}
			fn, ok := info.Uses[name].(*types.Func)
			if !ok {
				return false
			}
			fn = fn.Origin()
			switch {
			case isSkip(fn):
				out = append(out, skip{pos: node.Pos(), in: in})
			case !seen[fn.Pos()]:
				if hp, ok := b.funcs[fn.Pos()]; ok {
					seen[fn.Pos()] = true
					out = append(out, skipsIn(hp.decl.Body, hp.info, funcName(fn))...)
				}
				for _, hp := range dispatched(fn, b.funcs) {
					if !seen[hp.decl.Name.Pos()] {
						seen[hp.decl.Name.Pos()] = true
						method, _ := hp.info.Defs[hp.decl.Name].(*types.Func)
						out = append(out, skipsIn(hp.decl.Body, hp.info, funcName(method))...)
					}
				}
			}
			return false
		}
		ast.Inspect(body, visit)
		return out
	}
	return skipsIn(u.decl.Body, u.file.Info(), funcName(test))
}

// skipsWritten returns every use of Skip, Skipf or SkipNow of package testing or of any interface
// that files hold, called, taken as a method value or written as a method expression, each named by
// the declaration it lies in, as skipsIn reports one: a skip is refused wherever it is written,
// since no reading follows every call that can reach it.
func skipsWritten(files []model.File) []skip {
	var out []skip
	for _, file := range files {
		info := file.Info()
		var stack []ast.Node
		ast.Inspect(file.Syntax(), func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, node)
			// A method is named by a selector alone, its receiver's or its type's.
			if sel, ok := node.(*ast.SelectorExpr); ok {
				if fn, ok := info.Uses[sel.Sel].(*types.Func); ok && isSkip(fn.Origin()) {
					out = append(out, skip{pos: sel.Pos(), in: declaredIn(info, stack, sel.Pos())})
				}
			}
			return true
		})
	}
	return out
}

// funcName names a function as AllowingSkip does: its package's path and its name, a method's with
// its receiver's type between them.
func funcName(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	name := fn.Pkg().Path() + "."
	if recv := fn.Signature().Recv(); recv != nil {
		t := recv.Type()
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if named, ok := types.Unalias(t).(*types.Named); ok {
			name += named.Obj().Name() + "."
		}
	}
	return name + fn.Name()
}

// withSkipAllowance adds AllowingSkip to the NotSkip right before it.
func withSkipAllowance(c chain[testUnit], name, reason string) chain[testUnit] {
	text := call("AllowingSkip", quoted([]string{name, reason})...)
	if !c.afterSkip {
		return c.invalid(text, "follows no NotSkip; an allowance qualifies the one right before it")
	}
	switch {
	case !validFuncName(name):
		c = c.invalid(text, "invalid name \""+name+"\": a function is named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name")
	case strings.TrimSpace(reason) == "":
		c = c.invalid(text, "an empty reason")
	default:
		c.text += "." + text
		if last := len(c.conditions) - 1; len(c.problems) == 0 && last >= 0 && c.conditions[last].allowSkip != nil {
			c.conditions = slices.Clone(c.conditions)
			c.conditions[last] = c.conditions[last].allowSkip(skipAllowance{name: name, text: text})
		}
	}
	c.afterSkip = true
	return c
}

// validFuncName reports whether name is an import path followed by a dot and an identifier, with
// at most one more identifier, a receiver's type, between them.
func validFuncName(name string) bool {
	path, ident, found := cutLastDot(name)
	if !found || !token.IsIdentifier(ident) || ident == "_" {
		return false
	}
	if outer, typeName, ok := cutLastDot(path); ok && token.IsIdentifier(typeName) {
		path = outer
	}
	_, ok := parseVarName(path + ".x")
	return ok
}
