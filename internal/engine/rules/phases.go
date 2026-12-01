package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
)

// The phases of a test body (GO-32): the statements between its markers. The test-shape default
// (shapeRefusals) judges the Act phase as [OneAct] and the Assert phase as [Assertion], both in
// the bodies whose markers it judges as [AAAMarkers]; a body whose markers it refuses has no phases,
// and its marker refusal alone is reported (spec ADR-0013).

// phaseBody is one body that holds the three markers: a test's own body, or that of one of its case
// literals. ok is false when its markers are not each once and in order, so it has no phases.
type phaseBody struct {
	body  *ast.BlockStmt
	marks map[string]token.Pos // the position of each marker, by phase, when ok
	where string               // "" or " in the t.Run literal", for reports
	ok    bool
}

// phaseBodies returns the bodies of a test whose markers the test-shape default judges under the
// convention c, with them; none is ok where the test holds a marker that c refuses.
func phaseBodies(u chain.TestUnit, h helpers, c Convention) []phaseBody {
	marks := marksOf(u, c)
	cases := caseLiterals(u, h)
	clean := len(foreignFindings(u, c)) == 0
	if len(cases) == 0 {
		body := newPhaseBody(u, u.Decl.Body, marks, u.Decl.Name.Pos(), "", c)
		body.ok = body.ok && clean
		return []phaseBody{body}
	}
	inside := func(m mark) bool {
		return slices.ContainsFunc(cases, func(c caseLiteral) bool { return c.holds(m.pos) })
	}
	allInside := !slices.ContainsFunc(marks, func(m mark) bool { return !inside(m) })
	bodies := make([]phaseBody, 0, len(cases))
	for _, lit := range cases {
		held := slices.DeleteFunc(slices.Clone(marks), func(m mark) bool { return !lit.holds(m.pos) })
		body := newPhaseBody(u, lit.lit.Body, held, lit.lit.Pos(), " in the "+lit.via+" literal", c)
		body.ok = body.ok && allInside && clean
		bodies = append(bodies, body)
	}
	return bodies
}

func newPhaseBody(u chain.TestUnit, body *ast.BlockStmt, marks []mark, at token.Pos, where string, c Convention) phaseBody {
	b := phaseBody{body: body, marks: map[string]token.Pos{}, where: where}
	b.ok = len(judgePhases(u, marks, at, where, c)) == 0
	for _, m := range marks {
		b.marks[m.phase] = m.pos
	}
	return b
}

// statementsAfter returns the statements of the innermost block or case clause of the body that
// holds the marker at from which start after it and, when to lies in that list, before to.
func (b phaseBody) statementsAfter(from, to token.Pos) []ast.Stmt {
	list := innermostList(b.body, from)
	end := list.end
	if to > list.start && to < list.end {
		end = to
	}
	var out []ast.Stmt
	for _, stmt := range list.stmts {
		if stmt.Pos() > from && stmt.Pos() < end {
			out = append(out, stmt)
		}
	}
	return out
}

// stmtList is a list of statements a marker can lie in: a block's, or a case clause's of a switch
// or select, which reaches from its colon to the next clause or the end of the block.
type stmtList struct {
	node       ast.Node
	stmts      []ast.Stmt
	start, end token.Pos // the list holds what lies between them
}

// innermostList returns the innermost block or case clause of root that holds pos, root itself
// when none inside it does.
func innermostList(root *ast.BlockStmt, pos token.Pos) stmtList {
	inner := stmtList{node: root, stmts: root.List, start: root.Lbrace, end: root.Rbrace}
	ast.Inspect(root, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if ok && pos > block.Lbrace && pos < block.Rbrace {
			inner = stmtList{node: block, stmts: block.List, start: block.Lbrace, end: block.Rbrace}
			for i, stmt := range block.List {
				end := block.Rbrace
				if i+1 < len(block.List) {
					end = block.List[i+1].Pos()
				}
				if body, colon, isClause := clause(stmt); isClause && pos > colon && pos < end {
					inner = stmtList{node: stmt, stmts: body, start: colon, end: end}
				}
			}
		}
		return node == nil || (pos >= node.Pos() && pos < node.End())
	})
	return inner
}

// clause returns the statements and the colon of a case clause of a switch or select.
func clause(stmt ast.Stmt) ([]ast.Stmt, token.Pos, bool) {
	switch c := stmt.(type) {
	case *ast.CaseClause:
		return c.Body, c.Colon, true
	case *ast.CommClause:
		return c.Body, c.Colon, true
	default:
		return nil, token.NoPos, false
	}
}

// inBody reports whether the marker at pos lies in the body's own block, not in a block or a case
// clause nested in it.
func (b phaseBody) inBody(pos token.Pos) bool { return innermostList(b.body, pos).node == b.body }

// actFindings judges the Act phase of each body under the convention c: its markers in the body's
// own block, and between them exactly one statement, an assignment, a var declaration or a call,
// that calls no function literal anywhere in it.
func actFindings(units []chain.TestUnit, c Convention) []chain.Finding {
	var found []chain.Finding
	helpersFor := helperCache()
	act, assert := c.act(), c.assert()
	for _, u := range units {
		for _, b := range phaseBodies(u, helpersFor(u), c) {
			if !b.ok {
				continue
			}
			stmts := b.statementsAfter(b.marks[act], b.marks[assert])
			switch {
			case !b.inBody(b.marks[act]):
				found = append(found, chain.Finding{Pos: b.marks[act], Detail: u.Label() + ": the // " + act + " marker" + b.where + " lies in a nested block, not in the body beside // " + assert})
			case !b.inBody(b.marks[assert]):
				found = append(found, chain.Finding{Pos: b.marks[assert], Detail: u.Label() + ": the // " + assert + " marker" + b.where + " lies in a nested block, not in the body beside // " + act})
			case len(stmts) != 1:
				found = append(found, chain.Finding{Pos: b.marks[act], Detail: fmt.Sprintf("%s: the %s phase%s holds %d statements, want one", u.Label(), act, b.where, len(stmts))})
			case !isOperation(stmts[0]):
				found = append(found, chain.Finding{Pos: stmts[0].Pos(), Detail: u.Label() + ": the " + act + b.where + " is no assignment, var declaration or call"})
			case callsLiteral(stmts[0]):
				found = append(found, chain.Finding{Pos: stmts[0].Pos(), Detail: u.Label() + ": the " + act + b.where + " calls a function literal"})
			}
		}
	}
	return found
}

// isOperation reports whether a statement is an assignment, a var declaration or a call.
func isOperation(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		return true
	case *ast.DeclStmt:
		gen, ok := s.Decl.(*ast.GenDecl)
		return ok && gen.Tok == token.VAR
	case *ast.ExprStmt:
		_, ok := ast.Unparen(s.X).(*ast.CallExpr)
		return ok
	default:
		return false
	}
}

// callsLiteral reports whether an operation calls a function literal anywhere in it: as its call,
// inside an argument, in a value it assigns or declares, or in an expression it assigns to. A call
// whose callee holds a literal anywhere in it calls one, whatever leads from the literal to the
// callee: a conversion (thunk(func() int { ... })()), a call that returns it, a method of the
// converted value, an index, a parenthesis.
func callsLiteral(stmt ast.Stmt) bool {
	var exprs []ast.Expr
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		exprs = slices.Concat(s.Lhs, s.Rhs)
	case *ast.DeclStmt:
		for _, spec := range s.Decl.(*ast.GenDecl).Specs {
			if value, ok := spec.(*ast.ValueSpec); ok {
				exprs = append(exprs, value.Values...)
			}
		}
	case *ast.ExprStmt:
		exprs = []ast.Expr{s.X}
	}
	calls := false
	for _, expr := range exprs {
		ast.Inspect(expr, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok && holdsLiteral(call.Fun) {
				calls = true
			}
			return !calls
		})
	}
	return calls
}

// holdsLiteral reports whether expr holds a function literal anywhere in it.
func holdsLiteral(expr ast.Expr) bool {
	holds := false
	ast.Inspect(expr, func(node ast.Node) bool {
		_, lit := node.(*ast.FuncLit)
		holds = holds || lit
		return !holds
	})
	return holds
}

// assertFindings judges the Assert phase of each body under the convention c: at least one
// statement that can fail the test, and no return that can end the test before it.
func assertFindings(units []chain.TestUnit, c Convention) []chain.Finding {
	var found []chain.Finding
	helpersFor := helperCache()
	assert := c.assert()
	for _, u := range units {
		h := helpersFor(u)
		own := ownValuesOf(u, h)
		bodies := phaseBodies(u, h, c)
		found = append(found, outerReturns(u, h, c)...)
		for _, b := range bodies {
			if !b.ok {
				continue
			}
			for _, ret := range returnsIn(b.body, b.marks[assert]) {
				found = append(found, chain.Finding{Pos: ret.Pos(), Detail: u.Label() + ": a return before the // " + assert + " marker" + b.where + " can end the test before its " + assert})
			}
			stmts := b.statementsAfter(b.marks[assert], token.NoPos)
			if !slices.ContainsFunc(stmts, func(stmt ast.Stmt) bool { return canFail(u.File.Info(), h, own, stmt) }) {
				found = append(found, chain.Finding{Pos: b.marks[assert], Detail: u.Label() + ": the " + assert + " phase" + b.where + " holds no statement that can fail the test"})
			}
		}
	}
	return found
}

// outerReturns reports each return of a test with case literals that lies in its own body, outside
// every function literal: a test returns nothing, so such a return ends it before the cases it has
// not run yet, or does nothing. Its detail names the Asserts as the convention c does.
func outerReturns(u chain.TestUnit, h helpers, c Convention) []chain.Finding {
	if len(caseLiterals(u, h)) == 0 {
		return nil
	}
	var found []chain.Finding
	for _, ret := range returnsIn(u.Decl.Body, token.NoPos) {
		found = append(found, chain.Finding{Pos: ret.Pos(), Detail: u.Label() + ": a return in the test's body, outside its case literals, can end the test before their " + c.asserts()})
	}
	return found
}

// returnsIn returns the return statements of a body that start before the position before, or
// anywhere in it when before is token.NoPos, leaving out those of the function literals inside it,
// which return from the literal alone.
func returnsIn(body *ast.BlockStmt, before token.Pos) []*ast.ReturnStmt {
	var rets []*ast.ReturnStmt
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if before == token.NoPos || n.Pos() < before {
				rets = append(rets, n)
			}
		}
		return true
	})
	return rets
}

// canFail reports whether a statement runs a call that can fail the test: a failing method of
// package testing, or a call given a testing value, each through one of the test's own testing
// values (ownValuesOf). The body of a function literal counts only
// where the statement runs it: called where it stands (func() { ... }(), deferred too), or passed
// to t.Run or f.Fuzz, or to a helper that runs it as a case, as the markers' default reads case literals.
// A literal that is assigned, discarded or handed to any other call may never run, and a name it
// is bound to is not followed; a go statement's call may run after the test has ended.
func canFail(info *types.Info, h helpers, own ownValues, stmt ast.Stmt) bool {
	fails := false
	runs := map[*ast.FuncLit]bool{}
	ast.Inspect(stmt, func(node ast.Node) bool {
		if fails {
			return false
		}
		switch n := node.(type) {
		case *ast.GoStmt:
			return false
		case *ast.FuncLit:
			return runs[n]
		case *ast.CallExpr:
			fails = callFails(info, own, n)
			for _, lit := range runLiterals(info, h, n) {
				runs[lit] = true
			}
		}
		return !fails
	})
	return fails
}

// callFails reports whether a call can fail the test by itself: it is a failing method of package
// testing called on one of the test's own testing values, or given one as a method expression's
// receiver ((*testing.T).Errorf(t, ...)), or it is given one of them. A conversion is no call.
func callFails(info *types.Info, own ownValues, call *ast.CallExpr) bool {
	if info.Types[call.Fun].IsType() {
		return false
	}
	if fn := calledFunc(info, call); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "testing" && slices.Contains(failing(), fn.Name()) {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		switch {
		case !ok:
			return false
		case info.Types[sel.X].IsType():
			return len(call.Args) > 0 && own.holds(info, call.Args[0])
		default:
			return own.holds(info, sel.X)
		}
	}
	return slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return isTestingValue(info.TypeOf(arg)) && own.holds(info, arg) })
}

// runLiterals returns the function literals a call runs: the one it calls, the one it passes last
// to t.Run or f.Fuzz, and those it passes to a helper that runs them as cases.
func runLiterals(info *types.Info, h helpers, call *ast.CallExpr) []*ast.FuncLit {
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		return []*ast.FuncLit{lit}
	}
	if testingCall(info, call) != "" {
		if lit, ok := call.Args[len(call.Args)-1].(*ast.FuncLit); ok {
			return []*ast.FuncLit{lit}
		}
		return nil
	}
	callee := calledFunc(info, call)
	if callee == nil {
		return nil
	}
	var lits []*ast.FuncLit
	for i, arg := range call.Args {
		if lit, ok := arg.(*ast.FuncLit); ok && h.runsCase(callee, i) {
			lits = append(lits, lit)
		}
	}
	return lits
}

// failing are the methods of package testing that fail a test.
func failing() []string { return []string{"Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow"} }

// isTestingValue reports whether t is *testing.T, *testing.B, *testing.F or testing.TB.
func isTestingValue(t types.Type) bool {
	if t == nil {
		return false
	}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		obj := named.Obj()
		return obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == "TB"
	}
	return chain.IsTestingPointer(t, "T") || chain.IsTestingPointer(t, "B") || chain.IsTestingPointer(t, "F")
}

// helperCache returns a function that gives the helpers of a test's package, gathered once per
// package.
func helperCache() func(u chain.TestUnit) helpers {
	cache := map[string]helpers{}
	return func(u chain.TestUnit) helpers {
		h, ok := cache[u.Pkg.Path()]
		if !ok {
			h = helpersOf(u.Pkg)
			cache[u.Pkg.Path()] = h
		}
		return h
	}
}
