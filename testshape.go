package ssca

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"

	"10kpm/ssca/internal/model"
)

// marker is a phase marker comment: // Arrange, // Act or // Assert, optionally followed by a note.
var marker = regexp.MustCompile(`^//\s*(Arrange|Act|Assert)\b`)

func (u testUnit) label() string { return "test " + u.decl.Name.Name }

// phases returns the markers in the order a test holds them.
func phases() []string { return []string{"Arrange", "Act", "Assert"} }

// aaaFindings judges the markers of each test (GO-32): a test without a case literal holds each
// phase once and in order in its body; a test with case literals holds every marker inside them,
// each outermost literal each phase once and in order.
func aaaFindings(units []testUnit) []finding {
	var found []finding
	helpers := map[string]helpers{}
	for _, u := range units {
		h, ok := helpers[u.pkg.Path()]
		if !ok {
			h = helpersOf(u.pkg)
			helpers[u.pkg.Path()] = h
		}
		found = append(found, aaaOf(u, h)...)
	}
	return found
}

// helpers are the functions and methods with a body that the files of a package declare, each
// with the type information of its file, so that a test's call can be followed into them.
type helpers map[*types.Func]helper

type helper struct {
	decl *ast.FuncDecl
	info *types.Info
}

func helpersOf(pkg model.Package) helpers {
	h := helpers{}
	for _, file := range pkg.Files() {
		for _, decl := range file.Syntax().Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				if obj, ok := file.Info().Defs[fn.Name].(*types.Func); ok {
					h[obj] = helper{decl: fn, info: file.Info()}
				}
			}
		}
	}
	return h
}

// parameter is one parameter of a helper, by its index, that runsCase was asked about.
type parameter struct {
	fn    *types.Func
	index int
}

// runsCase reports whether the helper fn runs the function its index-th parameter receives as a
// case: it passes the parameter to t.Run or f.Fuzz, uses it inside a literal it passes to them, or
// hands it on to a helper that runs it. seen holds the parameters already asked about, each of a
// helper on its own, so that recursion ends and an answer about one parameter hides no other.
func (h helpers) runsCase(fn *types.Func, index int, seen map[parameter]bool) bool {
	hp, ok := h[fn]
	if !ok || seen[parameter{fn, index}] {
		return false
	}
	seen[parameter{fn, index}] = true
	var params []*ast.Ident
	for _, field := range hp.decl.Type.Params.List {
		params = append(params, field.Names...)
	}
	if index >= len(params) {
		return false
	}
	param := hp.info.Defs[params[index]]
	runs := false
	ast.Inspect(hp.decl.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if runs || !ok {
			return !runs
		}
		if testingCall(hp.info, call) != "" {
			runs = refersTo(hp.info, call.Args[len(call.Args)-1], param)
			return !runs
		}
		if callee := calledFunc(hp.info, call); callee != nil {
			for i, arg := range call.Args {
				if id, ok := ast.Unparen(arg).(*ast.Ident); ok && hp.info.Uses[id] == param && h.runsCase(callee, i, seen) {
					runs = true
				}
			}
		}
		return !runs
	})
	return runs
}

// refersTo reports whether expr refers to obj anywhere in it.
func refersTo(info *types.Info, expr ast.Expr, obj types.Object) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && obj != nil && info.Uses[id] == obj {
			found = true
		}
		return !found
	})
	return found
}

// calledFunc is the function or method a call calls by its name, its generic origin for an
// instance; nil for a call of anything else.
func calledFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var name *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		name = f
	case *ast.SelectorExpr:
		name = f.Sel
	default:
		return nil
	}
	fn, ok := info.Uses[name].(*types.Func)
	if !ok {
		return nil
	}
	return fn.Origin()
}

// testingCall names a call of t.Run on a *testing.T or of f.Fuzz on a *testing.F with an
// argument, "t.Run" or "f.Fuzz"; "" for any other call.
func testingCall(info *types.Info, call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	recv := info.TypeOf(sel.X)
	switch {
	case sel.Sel.Name == "Run" && recv != nil && isTestingPointer(recv, "T"):
		return "t.Run"
	case sel.Sel.Name == "Fuzz" && recv != nil && isTestingPointer(recv, "F"):
		return "f.Fuzz"
	default:
		return ""
	}
}

// mark is one phase marker of a test: its phase and where it is.
type mark struct {
	phase string
	pos   token.Pos
}

// caseLiteral is a function literal a test passes to t.Run or f.Fuzz, with the call's name.
type caseLiteral struct {
	lit *ast.FuncLit
	via string
}

// holds reports whether pos lies inside the literal's body.
func (c caseLiteral) holds(pos token.Pos) bool {
	return pos > c.lit.Body.Lbrace && pos < c.lit.Body.Rbrace
}

func aaaOf(u testUnit, h helpers) []finding {
	marks := marksOf(u)
	cases := caseLiterals(u, h)
	if len(cases) == 0 {
		return judgePhases(u, marks, u.decl.Name.Pos(), "")
	}
	var outside []finding
	for _, m := range marks {
		if !slices.ContainsFunc(cases, func(c caseLiteral) bool { return c.holds(m.pos) }) {
			outside = append(outside, finding{m.pos, u.label() + ": // " + m.phase + " outside the " + cases[0].via + " literal"})
		}
	}
	if len(outside) > 0 {
		return outside
	}
	var found []finding
	for _, c := range cases {
		inside := slices.DeleteFunc(slices.Clone(marks), func(m mark) bool { return !c.holds(m.pos) })
		found = append(found, judgePhases(u, inside, c.lit.Pos(), " in the "+c.via+" literal")...)
	}
	return found
}

// marksOf returns the markers in a test's body, in source order.
func marksOf(u testUnit) []mark {
	body := u.decl.Body
	var marks []mark
	for _, group := range u.file.Syntax().Comments {
		for _, comment := range group.List {
			if comment.Pos() < body.Lbrace || comment.Pos() > body.Rbrace {
				continue
			}
			if m := marker.FindStringSubmatch(comment.Text); m != nil {
				marks = append(marks, mark{phase: m[1], pos: comment.Pos()})
			}
		}
	}
	return marks
}

// judgePhases judges the markers of one body: each phase once, then in order. A missing phase is
// reported at missingAt, its message ending in where.
func judgePhases(u testUnit, marks []mark, missingAt token.Pos, where string) []finding {
	at := map[string][]token.Pos{}
	for _, m := range marks {
		at[m.phase] = append(at[m.phase], m.pos)
	}
	var found []finding
	order := phases()
	for _, phase := range order {
		switch len(at[phase]) {
		case 0:
			found = append(found, finding{missingAt, u.label() + ": no // " + phase + " marker" + where})
		case 1:
		default:
			found = append(found, finding{at[phase][1], u.label() + ": // " + phase + " more than once"})
		}
	}
	if len(found) > 0 {
		return found
	}
	for i := range len(order) - 1 {
		earlier, later := order[i], order[i+1]
		if at[earlier][0] > at[later][0] {
			found = append(found, finding{at[earlier][0], u.label() + ": // " + earlier + " after // " + later})
		}
	}
	return found
}

// caseLiterals finds the outermost function literals the test passes to t.Run (on a *testing.T) or
// f.Fuzz (on a *testing.F), or to a helper of its package that runs them as cases, in source
// order; a literal inside one of them belongs to it.
func caseLiterals(u testUnit, h helpers) []caseLiteral {
	info := u.file.Info()
	var cases []caseLiteral
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if via := testingCall(info, call); via != "" {
			lit, ok := call.Args[len(call.Args)-1].(*ast.FuncLit)
			if !ok {
				return true
			}
			cases = append(cases, caseLiteral{lit: lit, via: via})
			return false
		}
		callee := calledFunc(info, call)
		if callee == nil {
			return true
		}
		before := len(cases)
		for i, arg := range call.Args {
			if lit, ok := arg.(*ast.FuncLit); ok && h.runsCase(callee, i, map[parameter]bool{}) {
				cases = append(cases, caseLiteral{lit: lit, via: callee.Name()})
			}
		}
		return len(cases) == before
	})
	return cases
}
