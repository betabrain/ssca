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
// calls or takes as a value, directly or not.

// skipAllowance is one AllowingSkip: the function it allows by name, and the call as written.
type skipAllowance struct {
	name string
	text string
}

// withNotSkip adds NotSkip.
func withNotSkip(c chain[testUnit]) chain[testUnit] {
	c = c.add("NotSkip()", skipCondition(c.module, nil))
	c.afterSkip = true
	return c
}

// skipCondition is NotSkip over the tests of module with the allowances written after it. It
// reports each skip a test reaches in a function no allowance names, and each allowance whose
// function no test reaches with a skip.
func skipCondition(module model.Module, allowances []skipAllowance) condition[testUnit] {
	return condition[testUnit]{
		name: "NotSkip",
		judge: func(units []testUnit) []finding {
			allowed := map[string]bool{}
			for _, a := range allowances {
				allowed[a.name] = true
			}
			seen := map[string]bool{}
			bodies := bodiesOf(module)
			var found []finding
			for _, u := range units {
				for _, s := range skipsOf(u, bodies) {
					if allowed[s.in] {
						seen[s.in] = true
						continue
					}
					detail := u.label() + " skips"
					if s.in != u.pkg.Path()+"."+u.decl.Name.Name {
						detail += " in " + s.in
					}
					found = append(found, finding{s.pos, detail})
				}
			}
			for _, a := range allowances {
				if !seen[a.name] {
					found = append(found, finding{token.NoPos, a.text + ": stale: no test judged skips in " + a.name})
				}
			}
			return found
		},
		allowSkip: func(a skipAllowance) condition[testUnit] {
			return skipCondition(module, append(slices.Clone(allowances), a))
		},
	}
}

// bodies are the functions and methods with a body of every package of a module, the imported ones
// included, by the position of their name, each with the type information of its file. A position
// names one declaration whichever variant of its package type-checked the call that leads to it.
type bodies map[token.Pos]helper

func bodiesOf(module model.Module) bodies {
	b := bodies{}
	for _, pkg := range slices.Concat(module.Packages(), module.Imported()) {
		for _, file := range pkg.Files() {
			for _, decl := range file.Syntax().Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
					b[fn.Name.Pos()] = helper{decl: fn, info: file.Info()}
				}
			}
		}
	}
	return b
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
	return skipsIn(u.decl.Body, u.file.Info(), funcName(test), b, seen)
}

// skipsIn finds the skips in body: each use of Skip, Skipf or SkipNow of package testing, called or
// taken as a value, and those of each function of the module it uses, called or taken as a value.
func skipsIn(body ast.Node, info *types.Info, in string, b bodies, seen map[token.Pos]bool) []skip {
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
		fn, ok := info.Uses[name].(*types.Func)
		if !ok {
			return false
		}
		fn = fn.Origin()
		switch {
		case fn.Pkg() != nil && fn.Pkg().Path() == "testing" && slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, fn.Name()):
			out = append(out, skip{pos: node.Pos(), in: in})
		case !seen[fn.Pos()]:
			if hp, ok := b[fn.Pos()]; ok {
				seen[fn.Pos()] = true
				out = append(out, skipsIn(hp.decl.Body, hp.info, funcName(fn), b, seen)...)
			}
		}
		return false
	}
	ast.Inspect(body, visit)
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
