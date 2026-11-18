package ssca

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// Funcs is the selection of a rule over functions and methods, before Must().
type Funcs struct{ c chain[funcUnit] }

// Test keeps the functions and methods of _test.go files.
func (s Funcs) Test() Funcs {
	return Funcs{s.c.narrow("Test()", func(u funcUnit) bool { return u.file.IsTest() })}
}

// NonTest keeps the functions and methods of the files that are not _test.go files.
func (s Funcs) NonTest() Funcs {
	return Funcs{s.c.narrow("NonTest()", func(u funcUnit) bool { return !u.file.IsTest() })}
}

// Exported keeps the exported functions, and the methods whose name and receiver type are
// exported, the type as written or as the type an alias of it names.
func (s Funcs) Exported() Funcs { return Funcs{s.c.narrow("Exported()", isExportedFunc)} }

// Unexported keeps the functions and methods Exported does not keep.
func (s Funcs) Unexported() Funcs {
	return Funcs{s.c.narrow("Unexported()", func(u funcUnit) bool { return !isExportedFunc(u) })}
}

// NameStartsWith keeps the functions and methods whose own name, a method's without its type,
// starts with one of the prefixes.
func (s Funcs) NameStartsWith(prefixes ...string) Funcs {
	return Funcs{withName(s.c, "NameStartsWith", prefixes, declName, strings.HasPrefix)}
}

// NameEndsWith keeps the functions and methods whose own name, a method's without its type,
// ends with one of the suffixes.
func (s Funcs) NameEndsWith(suffixes ...string) Funcs {
	return Funcs{withName(s.c, "NameEndsWith", suffixes, declName, strings.HasSuffix)}
}

// NameContains keeps the functions and methods whose own name, a method's without its type,
// contains one of the strings.
func (s Funcs) NameContains(parts ...string) Funcs {
	return Funcs{withName(s.c, "NameContains", parts, declName, strings.Contains)}
}

// NameMatches keeps the functions and methods whose own name, a method's without its type, one
// of the regular expressions matches.
func (s Funcs) NameMatches(exprs ...string) Funcs {
	return Funcs{withNameMatches(s.c, exprs, declName)}
}

// Or holds the functions and methods of either selection, each once.
func (s Funcs) Or(other Funcs) Funcs { return Funcs{combine(s.c, other.c, "Or", funcKey, union)} }

// And holds the functions and methods of both selections.
func (s Funcs) And(other Funcs) Funcs {
	return Funcs{combine(s.c, other.c, "And", funcKey, intersection)}
}

// Except holds the functions and methods of the selection that other does not hold.
func (s Funcs) Except(other Funcs) Funcs {
	return Funcs{combine(s.c, other.c, "Except", funcKey, difference)}
}

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Funcs) AllowEmpty() Funcs { return Funcs{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Funcs) Must() FuncRule { return FuncRule{s.c.must()} }

// FuncRule is a rule over functions after Must(): its conditions, joined by and.
type FuncRule struct{ c chain[funcUnit] }

// MatchName reports each function whose name the regular expression does not match.
func (r FuncRule) MatchName(expr string) FuncRule {
	return FuncRule{withMatchName(r.c, expr, func(u funcUnit) (string, string, token.Pos) {
		return funcLabel(u.info, u.decl), u.decl.Name.Name, u.decl.Name.Pos()
	})}
}

// NotCall reports each use of one of the named functions, named as PackageRule.NotCall names
// them, in a selected function's declaration: its signature, its body and the function literals
// in it. A use in another function of the same file is not reported.
func (r FuncRule) NotCall(names ...string) FuncRule {
	return FuncRule{withNotCall(r.c, names, funcRegions)}
}

// NotReference reports each use of one of the named declarations, named as
// PackageRule.NotReference names them, in a selected function's declaration, as NotCall reads it.
func (r FuncRule) NotReference(names ...string) FuncRule {
	return FuncRule{withNotReference(r.c, names, funcRegions)}
}

// BeInside reports each function and method that lies outside the packages the paths name, read
// as Inside reads them: a package whose import path is one of the paths or lies below one. A unit
// lies in the package of its file's directory, an external test file's included. Each path that
// matches no package of the module fails the rule as an unmatched argument of Inside does; no
// path, a malformed one and one ending in /... are invalid arguments.
func (r FuncRule) BeInside(paths ...string) FuncRule {
	return FuncRule{withBeInside(r.c, paths, func(u funcUnit) (string, string, token.Pos) {
		return funcLabel(u.info, u.decl), u.pkg.Path(), u.decl.Name.Pos()
	})}
}

// Check reports every violation of the rule through t.
func (r FuncRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}

// isExportedFunc reports whether a function is exported, or a method is, by its name and its
// receiver's type.
func isExportedFunc(u funcUnit) bool {
	base := receiverBase(u.info, u.decl)
	return u.decl.Name.IsExported() && (base == "" || ast.IsExported(base) || ast.IsExported(writtenReceiver(u.decl)))
}

// funcKey tells functions apart in a set operation; declName is a function's name for the name
// selectors.
func funcKey(u funcUnit) *ast.FuncDecl { return u.decl }
func declName(u funcUnit) string       { return u.decl.Name.Name }

// funcRegions is a function's declaration as the region a condition on functions reads.
func funcRegions(u funcUnit) []region { return []region{{node: u.decl, info: u.info}} }
