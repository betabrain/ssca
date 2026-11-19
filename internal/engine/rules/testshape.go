package rules

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// marker is a phase marker comment: // Arrange, // Act or // Assert, optionally followed by a note.
var marker = regexp.MustCompile(`^//\s*(Arrange|Act|Assert)\b`)

// shapeRefusals is the fixed test-shape default (spec ADR-0013), which Load hands the loader to
// judge each configuration's module with: every test Tests() selects in the module's packages, its
// markers ([AAAMarkers]), its Act ([OneAct]), and its Assert with what can end the test before it
// ([Assertion]). Each refusal is file:line:col: detail [Rule], the file named as its syntax tree
// names it, by its absolute path.
func shapeRefusals(module model.Module) []string {
	units := chain.TestsOf(chain.FilesOf(module.Packages()))
	rules := []struct {
		name  string
		found []chain.Finding
	}{
		{"AAAMarkers", aaaFindings(units)},
		{"OneAct", actFindings(units)},
		{"Assertion", append(assertFindings(units), escapeFindings(module, units)...)},
	}
	var refused []string
	for _, rule := range rules {
		for _, f := range rule.found {
			refused = append(refused, module.Fset().PositionFor(f.Pos, false).String()+": "+f.Detail+" ["+rule.name+"]")
		}
	}
	return refused
}

// phases returns the markers in the order a test holds them.
func phases() []string { return []string{"Arrange", "Act", "Assert"} }

// aaaFindings judges the markers of each test (GO-32): a test without a case literal holds each
// phase once and in order in its body; a test with case literals holds every marker inside them,
// each outermost literal each phase once and in order.
func aaaFindings(units []chain.TestUnit) []chain.Finding {
	var found []chain.Finding
	helpers := map[string]helpers{}
	for _, u := range units {
		h, ok := helpers[u.Pkg.Path()]
		if !ok {
			h = helpersOf(u.Pkg)
			helpers[u.Pkg.Path()] = h
		}
		found = append(found, aaaOf(u, h)...)
	}
	return found
}

// helpers are the functions and methods with a body that the files of a package declare, each
// with the type information of its file, so that a test's call can be followed into them. A helper
// is keyed by the position of its name: a test file's call names the function of its own package
// variant, which a non-test file declares in another, and both share the declaration.
type helpers map[token.Pos]helper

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
					h[obj.Pos()] = helper{decl: fn, info: file.Info()}
				}
			}
		}
	}
	return h
}

// parameter is one parameter of a helper, by its index, that runsCase was asked about; the helper
// is named by the position of its name, as helpers key it.
type parameter struct {
	fn    token.Pos
	index int
}

// runsCase reports whether the helper fn runs the function its index-th parameter receives as a
// case, on the case's own testing value: outside the function literals and go statements of its
// body, it passes the parameter itself to t.Run or f.Fuzz, passes them a literal one of whose own
// statements calls the parameter with that literal's testing parameters (t.Run(name, func(t
// *testing.T) { body(t) })), or hands the parameter on to a helper that runs it; and it writes
// neither the parameter nor, in that literal, a testing value. A helper that only names the
// parameter, calls it on a testing value of its own or in a literal it never runs, runs no case.
// Each parameter of a helper is asked about once, on its own, so that recursion ends and an answer
// about one parameter hides no other.
func (h helpers) runsCase(fn *types.Func, index int) bool {
	seen := map[parameter]bool{}
	var runs func(fn *types.Func, index int) bool
	runs = func(fn *types.Func, index int) bool {
		hp, ok := h[fn.Pos()]
		if !ok || seen[parameter{fn.Pos(), index}] {
			return false
		}
		seen[parameter{fn.Pos(), index}] = true
		var params []*ast.Ident
		for _, field := range hp.decl.Type.Params.List {
			params = append(params, field.Names...)
		}
		if index >= len(params) {
			return false
		}
		param := hp.info.Defs[params[index]]
		if param == nil || slices.ContainsFunc(writesIn(hp.info, hp.decl.Body), func(w write) bool { return w.v == param }) {
			return false
		}
		found := false
		ast.Inspect(hp.decl.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit, *ast.GoStmt:
				return false
			case *ast.CallExpr:
				if testingCall(hp.info, n) != "" {
					found = found || runsParam(hp.info, n.Args[len(n.Args)-1], param)
					return false
				}
				if callee := calledFunc(hp.info, n); callee != nil {
					for i, arg := range n.Args {
						if id, ok := ast.Unparen(arg).(*ast.Ident); ok && hp.info.Uses[id] == param && runs(callee, i) {
							found = true
						}
					}
				}
			}
			return !found
		})
		return found
	}
	return runs(fn, index)
}

// runsParam reports whether the function a call of t.Run or f.Fuzz is given in arg runs param: arg
// is param itself, or a function literal that writes no testing value and one of whose own
// statements calls param with the literal's testing parameters and no other testing value.
func runsParam(info *types.Info, arg ast.Expr, param types.Object) bool {
	switch a := ast.Unparen(arg).(type) {
	case *ast.Ident:
		return info.Uses[a] == param
	case *ast.FuncLit:
		own := map[types.Object]bool{}
		for _, field := range a.Type.Params.List {
			for _, name := range field.Names {
				if obj := info.Defs[name]; obj != nil && isTestingValue(obj.Type()) {
					own[obj] = true
				}
			}
		}
		if slices.ContainsFunc(writesIn(info, a.Body), func(w write) bool { return isTestingValue(w.v.Type()) }) {
			return false
		}
		return slices.ContainsFunc(a.Body.List, func(stmt ast.Stmt) bool { return callsWith(info, stmt, param, own) })
	default:
		return false
	}
}

// callsWith reports whether stmt is a call of param whose testing arguments are each one of own,
// one at least.
func callsWith(info *types.Info, stmt ast.Stmt, param types.Object, own map[types.Object]bool) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
	if !ok {
		return false
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); !ok || info.Uses[id] != param {
		return false
	}
	given := 0
	for _, arg := range call.Args {
		if !isTestingValue(info.TypeOf(arg)) {
			continue
		}
		if id, ok := ast.Unparen(arg).(*ast.Ident); !ok || !own[info.Uses[id]] {
			return false
		}
		given++
	}
	return given > 0
}

// write is one write of a variable: an assignment to it, a range clause that assigns it, or its
// address taken, through which anything can write it; at is the identifier written, or the &.
type write struct {
	v  *types.Var
	at token.Pos
	// address tells that the write takes the variable's address.
	address bool
}

// writesIn returns the writes of variables in node, function literals included. A declaration that
// binds a new name writes nothing, as that name is a definition and no use; a short one that
// redeclares a name uses, and writes, it.
func writesIn(info *types.Info, node ast.Node) []write {
	var out []write
	add := func(expr ast.Expr, at token.Pos) {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok {
			return
		}
		if v, ok := info.Uses[id].(*types.Var); ok {
			out = append(out, write{v: v, at: cmp.Or(at, id.Pos()), address: at != token.NoPos})
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				add(lhs, token.NoPos)
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				add(n.Key, token.NoPos)
				add(n.Value, token.NoPos)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				add(n.X, n.Pos())
			}
		}
		return true
	})
	return out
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
	case sel.Sel.Name == "Run" && recv != nil && chain.IsTestingPointer(recv, "T"):
		return "t.Run"
	case sel.Sel.Name == "Fuzz" && recv != nil && chain.IsTestingPointer(recv, "F"):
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

func aaaOf(u chain.TestUnit, h helpers) []chain.Finding {
	marks := marksOf(u)
	cases := caseLiterals(u, h)
	if len(cases) == 0 {
		return judgePhases(u, marks, u.Decl.Name.Pos(), "")
	}
	var outside []chain.Finding
	for _, m := range marks {
		if !slices.ContainsFunc(cases, func(c caseLiteral) bool { return c.holds(m.pos) }) {
			outside = append(outside, chain.Finding{Pos: m.pos, Detail: u.Label() + ": // " + m.phase + " outside the " + cases[0].via + " literal"})
		}
	}
	if len(outside) > 0 {
		return outside
	}
	var found []chain.Finding
	for _, c := range cases {
		inside := slices.DeleteFunc(slices.Clone(marks), func(m mark) bool { return !c.holds(m.pos) })
		found = append(found, judgePhases(u, inside, c.lit.Pos(), " in the "+c.via+" literal")...)
	}
	return found
}

// marksOf returns the markers in a test's body, in source order.
func marksOf(u chain.TestUnit) []mark {
	body := u.Decl.Body
	var marks []mark
	for _, group := range u.File.Syntax().Comments {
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
func judgePhases(u chain.TestUnit, marks []mark, missingAt token.Pos, where string) []chain.Finding {
	at := map[string][]token.Pos{}
	for _, m := range marks {
		at[m.phase] = append(at[m.phase], m.pos)
	}
	var found []chain.Finding
	order := phases()
	for _, phase := range order {
		switch len(at[phase]) {
		case 0:
			found = append(found, chain.Finding{Pos: missingAt, Detail: u.Label() + ": no // " + phase + " marker" + where})
		case 1:
		default:
			found = append(found, chain.Finding{Pos: at[phase][1], Detail: u.Label() + ": // " + phase + " more than once"})
		}
	}
	if len(found) > 0 {
		return found
	}
	for i := range len(order) - 1 {
		earlier, later := order[i], order[i+1]
		if at[earlier][0] > at[later][0] {
			found = append(found, chain.Finding{Pos: at[earlier][0], Detail: u.Label() + ": // " + earlier + " after // " + later})
		}
	}
	return found
}

// caseLiterals finds the outermost function literals the test passes to t.Run (on a *testing.T) or
// f.Fuzz (on a *testing.F), or to a helper of its package that runs them as cases, in source
// order; a literal inside one of them belongs to it.
func caseLiterals(u chain.TestUnit, h helpers) []caseLiteral {
	info := u.File.Info()
	var cases []caseLiteral
	ast.Inspect(u.Decl.Body, func(node ast.Node) bool {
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
			if lit, ok := arg.(*ast.FuncLit); ok && h.runsCase(callee, i) {
				cases = append(cases, caseLiteral{lit: lit, via: callee.Name()})
			}
		}
		return len(cases) == before
	})
	return cases
}
