package ssca

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// The phases of a test body (GO-32): the statements between its markers. HaveOneAct judges the Act
// phase, HaveAssertion the Assert phase; both judge the bodies HaveAAAMarkers judges.

// phaseBody is one body that holds the three markers: a test's own body, or that of one of its case
// literals. ok is false when its markers are not each once and in order, so it has no phases.
type phaseBody struct {
	body  *ast.BlockStmt
	marks map[string]token.Pos // the position of each marker, by phase, when ok
	at    token.Pos            // where the body is reported
	where string               // "" or " in the t.Run literal", for reports
	ok    bool
}

// phaseBodies returns the bodies of a test that HaveAAAMarkers judges, with their markers.
func phaseBodies(u testUnit, h helpers) []phaseBody {
	marks := marksOf(u)
	cases := caseLiterals(u, h)
	if len(cases) == 0 {
		return []phaseBody{newPhaseBody(u, u.decl.Body, marks, u.decl.Name.Pos(), "")}
	}
	inside := func(m mark) bool {
		return slices.ContainsFunc(cases, func(c caseLiteral) bool { return c.holds(m.pos) })
	}
	allInside := !slices.ContainsFunc(marks, func(m mark) bool { return !inside(m) })
	bodies := make([]phaseBody, 0, len(cases))
	for _, c := range cases {
		held := slices.DeleteFunc(slices.Clone(marks), func(m mark) bool { return !c.holds(m.pos) })
		body := newPhaseBody(u, c.lit.Body, held, c.lit.Pos(), " in the "+c.via+" literal")
		body.ok = body.ok && allInside
		bodies = append(bodies, body)
	}
	return bodies
}

func newPhaseBody(u testUnit, body *ast.BlockStmt, marks []mark, at token.Pos, where string) phaseBody {
	b := phaseBody{body: body, marks: map[string]token.Pos{}, at: at, where: where}
	b.ok = len(judgePhases(u, marks, at, where)) == 0
	for _, m := range marks {
		b.marks[m.phase] = m.pos
	}
	return b
}

// statementsAfter returns the statements of the innermost block of the body that holds the marker
// at from which start after it and, when to lies in that block, before to.
func (b phaseBody) statementsAfter(from, to token.Pos) []ast.Stmt {
	block := innermostBlock(b.body, from)
	end := block.Rbrace
	if to > block.Lbrace && to < block.Rbrace {
		end = to
	}
	var out []ast.Stmt
	for _, stmt := range block.List {
		if stmt.Pos() > from && stmt.Pos() < end {
			out = append(out, stmt)
		}
	}
	return out
}

// innermostBlock returns the innermost block statement of root that holds pos, root itself when
// none inside it does.
func innermostBlock(root *ast.BlockStmt, pos token.Pos) *ast.BlockStmt {
	inner := root
	ast.Inspect(root, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if ok && pos > block.Lbrace && pos < block.Rbrace {
			inner = block
		}
		return node == nil || (pos >= node.Pos() && pos < node.End())
	})
	return inner
}

// unjudged is the finding of a body without phases.
func unjudged(u testUnit, b phaseBody, phase string) finding {
	return finding{b.at, u.label() + ": no " + phase + " phase to judge" + b.where + ": its markers are not // Arrange, // Act and // Assert, once each and in order"}
}

// actFindings judges the Act phase of each body: its markers in the body's own block, and between
// them exactly one statement, an assignment, a var declaration or a call, that calls no function
// literal anywhere in it.
func actFindings(units []testUnit) []finding {
	var found []finding
	helpersFor := helperCache()
	for _, u := range units {
		for _, b := range phaseBodies(u, helpersFor(u)) {
			if !b.ok {
				found = append(found, unjudged(u, b, "Act"))
				continue
			}
			stmts := b.statementsAfter(b.marks["Act"], b.marks["Assert"])
			switch {
			case innermostBlock(b.body, b.marks["Act"]) != b.body:
				found = append(found, finding{b.marks["Act"], u.label() + ": the // Act marker" + b.where + " lies in a nested block, not in the body beside // Assert"})
			case innermostBlock(b.body, b.marks["Assert"]) != b.body:
				found = append(found, finding{b.marks["Assert"], u.label() + ": the // Assert marker" + b.where + " lies in a nested block, not in the body beside // Act"})
			case len(stmts) != 1:
				found = append(found, finding{b.marks["Act"], fmt.Sprintf("%s: the Act phase%s holds %d statements, want one", u.label(), b.where, len(stmts))})
			case !isOperation(stmts[0]):
				found = append(found, finding{stmts[0].Pos(), u.label() + ": the Act" + b.where + " is no assignment, var declaration or call"})
			case callsLiteral(stmts[0]):
				found = append(found, finding{stmts[0].Pos(), u.label() + ": the Act" + b.where + " calls a function literal"})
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
// inside an argument, or in a value it assigns or declares.
func callsLiteral(stmt ast.Stmt) bool {
	var exprs []ast.Expr
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		exprs = s.Rhs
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
			if call, ok := node.(*ast.CallExpr); ok {
				if _, lit := ast.Unparen(call.Fun).(*ast.FuncLit); lit {
					calls = true
				}
			}
			return !calls
		})
	}
	return calls
}

// assertFindings judges the Assert phase of each body: at least one statement that can fail the
// test.
func assertFindings(units []testUnit) []finding {
	var found []finding
	helpersFor := helperCache()
	for _, u := range units {
		for _, b := range phaseBodies(u, helpersFor(u)) {
			if !b.ok {
				found = append(found, unjudged(u, b, "Assert"))
				continue
			}
			stmts := b.statementsAfter(b.marks["Assert"], token.NoPos)
			if !slices.ContainsFunc(stmts, func(stmt ast.Stmt) bool { return canFail(u.file.Info(), stmt) }) {
				found = append(found, finding{b.marks["Assert"], u.label() + ": the Assert phase" + b.where + " holds no statement that can fail the test"})
			}
		}
	}
	return found
}

// canFail reports whether a statement holds a call that can fail the test: a failing method of
// package testing, or a call given a testing value.
func canFail(info *types.Info, stmt ast.Stmt) bool {
	fails := false
	ast.Inspect(stmt, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if fails || !ok {
			return !fails
		}
		if fn := calledFunc(info, call); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "testing" && slices.Contains(failing(), fn.Name()) {
			fails = true
		}
		for _, arg := range call.Args {
			if isTestingValue(info.TypeOf(arg)) {
				fails = true
			}
		}
		return !fails
	})
	return fails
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
	return isTestingPointer(t, "T") || isTestingPointer(t, "B") || isTestingPointer(t, "F")
}

// helperCache returns a function that gives the helpers of a test's package, gathered once per
// package.
func helperCache() func(u testUnit) helpers {
	cache := map[string]helpers{}
	return func(u testUnit) helpers {
		h, ok := cache[u.pkg.Path()]
		if !ok {
			h = helpersOf(u.pkg)
			cache[u.pkg.Path()] = h
		}
		return h
	}
}
