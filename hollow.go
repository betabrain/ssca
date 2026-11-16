package ssca

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"10kpm/ssca/internal/model"
)

// What else can leave a test hollow (backlog p2y26eva, round 3, finding 9): a skip through an
// interface, which NotSkip finds where it is made; and a goto, a deferred recover or a failing call
// through a testing value that is not the test's own, which HaveAssertion reports.

// skipNames are the methods of package testing that skip a test.
func skipNames() []string { return []string{"Skip", "Skipf", "SkipNow"} }

// isSkip reports whether fn skips a test: a skip method of package testing, or a method of that
// name of any interface, which a testing value may stand behind (an anonymous interface, one the
// module names, a type parameter's constraint).
func isSkip(fn *types.Func) bool {
	if !slices.Contains(skipNames(), fn.Name()) {
		return false
	}
	if fn.Pkg() != nil && fn.Pkg().Path() == "testing" {
		return true
	}
	return interfaceMethod(fn)
}

// interfaceMethod reports whether fn is a method of an interface, or of a type parameter's
// constraint.
func interfaceMethod(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	return recv != nil && types.IsInterface(recv.Type())
}

// dispatched returns, for a method of an interface other than package testing's, the methods of
// that name with a body that the module's packages declare, any of which the call may reach: a
// call through an interface is followed into each method that could implement it, by name.
func dispatched(fn *types.Func, funcs map[token.Pos]helper) []helper {
	if !interfaceMethod(fn) || fn.Pkg() != nil && fn.Pkg().Path() == "testing" {
		return nil
	}
	var positions []token.Pos
	for pos, hp := range funcs {
		if hp.decl.Recv != nil && hp.decl.Name.Name == fn.Name() {
			positions = append(positions, pos)
		}
	}
	slices.Sort(positions)
	out := make([]helper, 0, len(positions))
	for _, pos := range positions {
		out = append(out, funcs[pos])
	}
	return out
}

// withAssertion adds HaveAssertion over the tests of the chain's module: the Assert phase and the
// returns of assertFindings, and the escapes of escapeFindings, which follow a deferred call into
// the module's functions.
func withAssertion(c chain[testUnit]) chain[testUnit] {
	module := c.module
	return c.with("HaveAssertion()", "HaveAssertion", func(units []testUnit) []finding {
		return append(assertFindings(units), escapeFindings(module, units)...)
	})
}

// escapeFindings reports, in each test's body and the function literals in it, each goto, which can
// jump past the Act or the Assert, and each defer of recover, of a literal that calls it or of a
// function of the module that does, which turns a panic of the Arrange or the Act into a test that
// ends without its Assert.
func escapeFindings(module model.Module, units []testUnit) []finding {
	var funcs map[token.Pos]helper
	var found []finding
	for _, u := range units {
		info := u.file.Info()
		ast.Inspect(u.decl.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.BranchStmt:
				if n.Tok == token.GOTO {
					found = append(found, finding{n.Pos(), u.label() + ": a goto can jump past the Act or the Assert"})
				}
			case *ast.DeferStmt:
				if funcs == nil {
					funcs = bodiesOf(module).funcs
				}
				if defersRecover(info, n.Call, funcs) {
					found = append(found, finding{n.Pos(), u.label() + ": a deferred recover can end the test before its Assert"})
				}
			}
			return true
		})
	}
	return found
}

// defersRecover reports whether the deferred call is of recover itself, of a function literal whose
// body calls recover, or of a function or method of the module whose body does; recover only stops
// a panic where a deferred function calls it directly.
func defersRecover(info *types.Info, call *ast.CallExpr, funcs map[token.Pos]helper) bool {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.FuncLit:
		return callsRecover(info, fun.Body)
	case *ast.Ident:
		if _, builtin := info.Uses[fun].(*types.Builtin); builtin && fun.Name == "recover" {
			return true
		}
	}
	fn := calledFunc(info, call)
	if fn == nil {
		return false
	}
	hp, ok := funcs[fn.Pos()]
	return ok && callsRecover(hp.info, hp.decl.Body)
}

// callsRecover reports whether body calls the builtin recover outside the function literals in it.
func callsRecover(info *types.Info, body *ast.BlockStmt) bool {
	calls := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && id.Name == "recover" {
				_, calls = info.Uses[id].(*types.Builtin)
			}
		}
		return !calls
	})
	return calls
}

// ownValues are the testing values through which a test's Assert can fail it: the *testing.T,
// *testing.B, *testing.F or testing.TB parameter of the test, that of each function literal it runs
// as a case (t.Run, f.Fuzz, or a helper of its package that runs it), and each name the test binds
// to one of them; less those the test assigns another value to or takes the address of.
type ownValues map[types.Object]bool

func ownValuesOf(u testUnit, h helpers) ownValues {
	info := u.file.Info()
	own := ownValues{}
	addParams := func(params *ast.FieldList) {
		for _, field := range params.List {
			for _, name := range field.Names {
				if obj := info.Defs[name]; obj != nil && isTestingValue(obj.Type()) {
					own[obj] = true
				}
			}
		}
	}
	addParams(u.decl.Type.Params)
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			for _, lit := range runLiterals(info, h, call) {
				if lit != ast.Unparen(call.Fun) {
					addParams(lit.Type.Params)
				}
			}
		}
		return true
	})
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		own.addAliases(info, node)
		return true
	})
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
					delete(own, info.Uses[id])
				}
			}
		case *ast.UnaryExpr:
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND {
				delete(own, info.Uses[id])
			}
		}
		return true
	})
	return own
}

// addAliases adds the names a declaration binds to one of the own values, or to a conversion of one
// to a testing type (var tb testing.TB = t, tb := t): the same value under another name.
func (own ownValues) addAliases(info *types.Info, node ast.Node) {
	var names []*ast.Ident
	var values []ast.Expr
	switch n := node.(type) {
	case *ast.ValueSpec:
		names, values = n.Names, n.Values
	case *ast.AssignStmt:
		if n.Tok != token.DEFINE {
			return
		}
		for _, lhs := range n.Lhs {
			id, _ := lhs.(*ast.Ident)
			names = append(names, id)
		}
		values = n.Rhs
	}
	if len(names) != len(values) {
		return
	}
	for i, name := range names {
		value := ast.Unparen(values[i])
		if call, ok := value.(*ast.CallExpr); ok && len(call.Args) == 1 && info.Types[call.Fun].IsType() {
			value = call.Args[0]
		}
		if obj := info.Defs[name]; name != nil && obj != nil && isTestingValue(obj.Type()) && own.holds(info, value) {
			own[obj] = true
		}
	}
}

// holds reports whether expr names one of the test's own testing values.
func (own ownValues) holds(info *types.Info, expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && own[info.Uses[id]]
}
