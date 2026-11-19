package ssca

import (
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
)

// Funcs is the selection of a rule over functions and methods, before Must().
type Funcs struct{ c chain.Chain[chain.FuncUnit] }

// Test keeps the functions and methods of _test.go files.
func (s Funcs) Test() Funcs {
	return Funcs{s.c.Narrow("Test()", chain.IsTestFunc)}
}

// NonTest keeps the functions and methods of the files that are not _test.go files.
func (s Funcs) NonTest() Funcs {
	return Funcs{s.c.Narrow("NonTest()", chain.IsNonTestFunc)}
}

// Exported keeps the exported functions, and the methods whose name and receiver type are
// exported, the type as written or as the type an alias of it names.
func (s Funcs) Exported() Funcs { return Funcs{s.c.Narrow("Exported()", chain.IsExportedFunc)} }

// Unexported keeps the functions and methods Exported does not keep.
func (s Funcs) Unexported() Funcs {
	return Funcs{s.c.Narrow("Unexported()", chain.IsUnexportedFunc)}
}

// NameStartsWith keeps the functions and methods whose own name, a method's without its type,
// starts with one of the prefixes.
func (s Funcs) NameStartsWith(prefixes ...string) Funcs {
	return Funcs{chain.NameStartsWith(s.c, prefixes, chain.DeclName)}
}

// NameEndsWith keeps the functions and methods whose own name, a method's without its type,
// ends with one of the suffixes.
func (s Funcs) NameEndsWith(suffixes ...string) Funcs {
	return Funcs{chain.NameEndsWith(s.c, suffixes, chain.DeclName)}
}

// NameContains keeps the functions and methods whose own name, a method's without its type,
// contains one of the strings.
func (s Funcs) NameContains(parts ...string) Funcs {
	return Funcs{chain.NameContains(s.c, parts, chain.DeclName)}
}

// NameMatches keeps the functions and methods whose own name, a method's without its type, one
// of the regular expressions matches.
func (s Funcs) NameMatches(exprs ...string) Funcs {
	return Funcs{chain.WithNameMatches(s.c, exprs, chain.DeclName)}
}

// Or holds the functions and methods of either selection, each once.
func (s Funcs) Or(other Funcs) Funcs {
	return Funcs{chain.Combine(s.c, other.c, "Or", chain.FuncKey, chain.Union)}
}

// And holds the functions and methods of both selections.
func (s Funcs) And(other Funcs) Funcs {
	return Funcs{chain.Combine(s.c, other.c, "And", chain.FuncKey, chain.Intersection)}
}

// Except holds the functions and methods of the selection that other does not hold.
func (s Funcs) Except(other Funcs) Funcs {
	return Funcs{chain.Combine(s.c, other.c, "Except", chain.FuncKey, chain.Difference)}
}

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Funcs) AllowEmpty() Funcs { return Funcs{s.c.Allow()} }

// Must ends the selection; the conditions follow.
func (s Funcs) Must() FuncRule { return FuncRule{s.c.Must()} }

// FuncRule is a rule over functions after Must(): its conditions, joined by and.
type FuncRule struct{ c chain.Chain[chain.FuncUnit] }

// MatchName reports each function whose name the regular expression does not match.
func (r FuncRule) MatchName(expr string) FuncRule {
	return FuncRule{rules.WithMatchName(r.c, expr, rules.FuncNamed)}
}

// NotCall reports each use of one of the named functions, named as PackageRule.NotCall names
// them, in a selected function's declaration: its signature, its body and the function literals
// in it. A use in another function of the same file is not reported.
func (r FuncRule) NotCall(names ...string) FuncRule {
	return FuncRule{rules.WithNotCall(r.c, names, rules.FuncRegions)}
}

// NotReference reports each use of one of the named declarations, named as
// PackageRule.NotReference names them, in a selected function's declaration, as NotCall reads it.
func (r FuncRule) NotReference(names ...string) FuncRule {
	return FuncRule{rules.WithNotReference(r.c, names, rules.FuncRegions)}
}

// BeInside reports each function and method that lies outside the packages the paths name, read
// as Inside reads them: a package whose import path is one of the paths or lies below one. A unit
// lies in the package of its file's directory, an external test file's included. Each path that
// matches no package of the module fails the rule as an unmatched argument of Inside does; no
// path, a malformed one and one ending in /... are invalid arguments.
func (r FuncRule) BeInside(paths ...string) FuncRule {
	return FuncRule{rules.WithBeInside(r.c, paths, rules.FuncLocated)}
}

// Check reports every violation of the rule through t.
func (r FuncRule) Check(t testing.TB) {
	t.Helper()
	r.c.Check(t)
}
