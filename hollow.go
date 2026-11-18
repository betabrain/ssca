package ssca

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"

	"10kpm/ssca/internal/model"
)

// What else can leave a test hollow (backlog p2y26eva, round 3, finding 9; v9a6z443, round 4 of
// ssca's review): a skip through an interface, which NotSkip finds where it is made; and a goto, a
// recover a test can defer, a write of a testing value and a failing call through a testing value
// that is not the test's own, which HaveAssertion reports. Where following a construct through its
// forms of indirection would never end, the construct is refused where it stands.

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

// withAssertion adds HaveAssertion over the tests of each configuration's module: the Assert phase
// and the returns of assertFindings, and the escapes of escapeFindings.
func withAssertion(c chain[testUnit]) chain[testUnit] {
	return c.withEach("HaveAssertion()", "HaveAssertion", func(module model.Module, units []testUnit) []finding {
		return append(assertFindings(units), escapeFindings(module, units)...)
	})
}

// escapeFindings reports, in each test's body and the function literals in it, each goto, which can
// jump past the Act or the Assert, each defer of recover itself or of a literal that calls it, and
// each write of a testing value; and every other recover in the code the tests' binaries hold, but
// one in a literal deferred where it stands, which ends that literal's caller alone. A test that
// defers a function calling recover turns a panic of its Arrange or Act into a test that ends
// without its Assert, and a function value can reach a defer in more ways than any rule follows: by
// a name, a var, a field, an interface, a returned value.
func escapeFindings(module model.Module, units []testUnit) []finding {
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
				if defersRecover(info, n.Call) {
					found = append(found, finding{n.Pos(), u.label() + ": a deferred recover can end the test before its Assert"})
				}
			}
			return true
		})
		found = append(found, writeFindings(u)...)
	}
	return append(found, recoverFindings(binaryFiles(module, units))...)
}

// defersRecover reports whether the deferred call is of recover itself or of a function literal,
// parenthesised or not, whose body calls recover outside the literals in it.
func defersRecover(info *types.Info, call *ast.CallExpr) bool {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.FuncLit:
		return callsRecover(info, fun.Body)
	case *ast.Ident:
		return isRecover(info, fun)
	default:
		return false
	}
}

// isRecover reports whether id names the builtin recover, not a function of that name.
func isRecover(info *types.Info, id *ast.Ident) bool {
	_, builtin := info.Uses[id].(*types.Builtin)
	return builtin && id.Name == "recover"
}

// callsRecover reports whether body calls the builtin recover outside the function literals in it.
func callsRecover(info *types.Info, body *ast.BlockStmt) bool {
	calls := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && isRecover(info, id) {
				calls = true
			}
		}
		return !calls
	})
	return calls
}

// recoverFindings reports each call of the builtin recover in files but those that a defer calls
// itself (defer recover(), the test's to report) and those in the body of a function literal
// deferred where it stands, outside the literals in that body: any other function, method or
// literal that calls recover can be deferred by a test.
func recoverFindings(files []model.File) []finding {
	var found []finding
	for _, file := range files {
		info := file.Info()
		deferred := map[ast.Node]bool{}
		ast.Inspect(file.Syntax(), func(node ast.Node) bool {
			if d, ok := node.(*ast.DeferStmt); ok {
				deferred[d.Call] = true
				deferred[ast.Unparen(d.Call.Fun)] = true
			}
			return true
		})
		var stack []ast.Node
		ast.Inspect(file.Syntax(), func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, node)
			call, ok := node.(*ast.CallExpr)
			if !ok || deferred[call] {
				return true
			}
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); !ok || !isRecover(info, id) {
				return true
			}
			if lit, ok := innermostFunc(stack).(*ast.FuncLit); ok && deferred[lit] {
				return true
			}
			found = append(found, finding{call.Pos(), "recover in " + declaredIn(info, stack, call.Pos()) +
				" outside a function literal deferred where it stands: a test can defer what calls it, and end before its Assert"})
			return true
		})
	}
	return found
}

// innermostFunc returns the innermost function declaration or literal of a path of nodes from a
// file down, nil when the path leads through none.
func innermostFunc(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		switch stack[i].(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return stack[i]
		}
	}
	return nil
}

// declaredIn names the top-level declaration that a path of nodes from a file down leads through,
// as AllowingSkip names a function: path.name for a function or a var, path.Type.name for a method.
func declaredIn(info *types.Info, stack []ast.Node, pos token.Pos) string {
	for _, node := range stack {
		switch n := node.(type) {
		case *ast.FuncDecl:
			fn, _ := info.Defs[n.Name].(*types.Func)
			return funcName(fn)
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if obj := info.Defs[name]; obj != nil && obj.Pkg() != nil && (len(n.Values) != len(n.Names) || n.Values[i].Pos() <= pos && pos < n.Values[i].End()) {
					return obj.Pkg().Path() + "." + name.Name
				}
			}
		}
	}
	return "a package-level declaration"
}

// binaryFiles returns the files of the code the tests' binaries hold, as go test builds them: every
// file of each judged test's package, test files included, and the non-test files of each package
// of the module those files import, directly or not, each file once.
func binaryFiles(module model.Module, units []testUnit) []model.File {
	byPath := map[string]model.Package{}
	for _, pkg := range slices.Concat(module.Packages(), module.Imported()) {
		byPath[pkg.Path()] = pkg
	}
	added := map[string]bool{}
	var files []model.File
	for _, u := range units {
		if !added[u.pkg.Path()] {
			added[u.pkg.Path()] = true
			files = append(files, u.pkg.Files()...)
		}
	}
	for i := 0; i < len(files); i++ {
		for _, spec := range files[i].Syntax().Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			pkg, ok := byPath[path]
			if err != nil || !ok || added[path] {
				continue
			}
			added[path] = true
			for _, file := range pkg.Files() {
				if !file.IsTest() {
					files = append(files, file)
				}
			}
		}
	}
	return files
}

// writeFindings reports, in a test's body and the function literals in it, each write of a
// variable of a testing type: an assignment, a range clause that assigns, or its address taken,
// through which anything can write it. Once written, the variable may hold a testing value whose
// failures fail no test, and which value it holds is not followed.
func writeFindings(u testUnit) []finding {
	var found []finding
	for _, w := range writesIn(u.file.Info(), u.decl.Body) {
		switch {
		case !isTestingValue(w.v.Type()):
		case w.address:
			found = append(found, finding{w.at, u.label() + ": takes the address of " + w.v.Name() + ", a testing value, through which it can be written"})
		default:
			found = append(found, finding{w.at, u.label() + ": writes " + w.v.Name() + ", a testing value, which can then hold one whose failures fail no test"})
		}
	}
	return found
}

// ownValues are the testing values through which a test's Assert can fail it: the *testing.T,
// *testing.B, *testing.F or testing.TB parameter of the test, that of each function literal it runs
// as a case (t.Run, f.Fuzz, or a helper of its package that runs it), and each name the test binds
// to one of them. A write of any of them is writeFindings' to report.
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
		if obj := info.Defs[name]; name != nil && obj != nil && isTestingValue(obj.Type()) && own.holds(info, values[i]) {
			own[obj] = true
		}
	}
}

// holds reports whether expr names one of the test's own testing values, or converts one to a
// testing type (testing.TB(t)).
func (own ownValues) holds(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 && info.Types[call.Fun].IsType() && isTestingValue(info.TypeOf(call)) {
		expr = ast.Unparen(call.Args[0])
	}
	id, ok := expr.(*ast.Ident)
	return ok && own[info.Uses[id]]
}
