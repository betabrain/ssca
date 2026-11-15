package ssca

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// NotSkip and its allowances: a skip in a test, or in a function of its package that the test
// calls, directly or not.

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

// skipCondition is NotSkip with the allowances written after it. It reports each skip a test
// reaches in a function no allowance names, and each allowance whose function no test reaches with
// a skip.
func skipCondition(allowances []skipAllowance) condition[testUnit] {
	return condition[testUnit]{
		name: "NotSkip",
		judge: func(units []testUnit) []finding {
			allowed := map[string]bool{}
			for _, a := range allowances {
				allowed[a.name] = true
			}
			seen := map[string]bool{}
			helpersFor := helperCache()
			var found []finding
			for _, u := range units {
				for _, s := range skipsOf(u, helpersFor(u)) {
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
			return skipCondition(append(slices.Clone(allowances), a))
		},
	}
}

// skip is one call of Skip, Skipf or SkipNow: where it is, and the function it is in, named as an
// allowance names it.
type skip struct {
	pos token.Pos
	in  string
}

// skipsOf returns the skips a test makes in its body or in the functions of its package it calls,
// directly or not, each function followed once.
func skipsOf(u testUnit, h helpers) []skip {
	test, _ := u.file.Info().Defs[u.decl.Name].(*types.Func)
	seen := map[*types.Func]bool{test: true}
	return skipsIn(u.decl.Body, u.file.Info(), funcName(test), h, seen)
}

func skipsIn(body ast.Node, info *types.Info, in string, h helpers, seen map[*types.Func]bool) []skip {
	var out []skip
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		fn := calledFunc(info, call)
		switch {
		case fn == nil:
		case fn.Pkg() != nil && fn.Pkg().Path() == "testing" && slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, fn.Name()):
			out = append(out, skip{pos: call.Pos(), in: in})
		case !seen[fn]:
			if hp, ok := h[fn]; ok {
				seen[fn] = true
				out = append(out, skipsIn(hp.decl.Body, hp.info, funcName(fn), h, seen)...)
			}
		}
		return true
	})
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
