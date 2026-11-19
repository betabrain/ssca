package ssca

import (
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
)

// Files is the selection of a rule over files, before Must().
type Files struct{ c chain.Chain[chain.FileUnit] }

// Test keeps the _test.go files.
func (s Files) Test() Files {
	return Files{s.c.Narrow("Test()", chain.IsTestFile)}
}

// NonTest keeps the files that are not _test.go files.
func (s Files) NonTest() Files {
	return Files{s.c.Narrow("NonTest()", chain.IsNonTestFile)}
}

// NameStartsWith keeps the files whose base name, with its extension, starts with one of the prefixes.
func (s Files) NameStartsWith(prefixes ...string) Files {
	return Files{chain.NameStartsWith(s.c, prefixes, chain.FileName)}
}

// NameEndsWith keeps the files whose base name, with its extension, ends with one of the suffixes.
func (s Files) NameEndsWith(suffixes ...string) Files {
	return Files{chain.NameEndsWith(s.c, suffixes, chain.FileName)}
}

// NameContains keeps the files whose base name, with its extension, contains one of the strings.
func (s Files) NameContains(parts ...string) Files {
	return Files{chain.NameContains(s.c, parts, chain.FileName)}
}

// NameMatches keeps the files whose base name, with its extension, one of the regular expressions matches.
func (s Files) NameMatches(exprs ...string) Files {
	return Files{chain.WithNameMatches(s.c, exprs, chain.FileName)}
}

// Or holds the files of either selection, each once.
func (s Files) Or(other Files) Files {
	return Files{chain.Combine(s.c, other.c, "Or", chain.FileKey, chain.Union)}
}

// And holds the files of both selections.
func (s Files) And(other Files) Files {
	return Files{chain.Combine(s.c, other.c, "And", chain.FileKey, chain.Intersection)}
}

// Except holds the files of the selection that other does not hold.
func (s Files) Except(other Files) Files {
	return Files{chain.Combine(s.c, other.c, "Except", chain.FileKey, chain.Difference)}
}

// Funcs steps down to every function and method the selected files declare.
func (s Files) Funcs() Funcs { return Funcs{chain.Descend(s.c, "Funcs()", chain.FuncsOf)} }

// Types steps down to every package-level type the selected files declare.
func (s Files) Types() Types { return Types{chain.Descend(s.c, "Types()", chain.TypesOf)} }

// Tests steps down to every test function and fuzz target of the selected files.
func (s Files) Tests() Tests { return Tests{chain.Descend(s.c, "Tests()", chain.TestsOf)} }

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Files) AllowEmpty() Files { return Files{s.c.Allow()} }

// Must ends the selection; the conditions follow.
func (s Files) Must() FileRule { return FileRule{s.c.Must()} }

// FileRule is a rule over files after Must(): its conditions, joined by and.
type FileRule struct{ c chain.Chain[chain.FileUnit] }

// NotImport reports each import that matches one of the patterns.
func (r FileRule) NotImport(patterns ...string) FileRule {
	return FileRule{rules.WithImports(r.c, "NotImport", patterns, false, chain.FileOf)}
}

// OnlyImport reports each import that matches none of the patterns; "std" matches every package
// of the standard library.
func (r FileRule) OnlyImport(patterns ...string) FileRule {
	return FileRule{rules.WithImports(r.c, "OnlyImport", patterns, true, chain.FileOf)}
}

// NotCall reports each use of one of the named functions, named as PackageRule.NotCall names them.
func (r FileRule) NotCall(names ...string) FileRule {
	return FileRule{rules.WithNotCall(r.c, names, rules.FileUnitRegions)}
}

// NotReference reports each use of one of the named declarations, named as
// PackageRule.NotReference names them.
func (r FileRule) NotReference(names ...string) FileRule {
	return FileRule{rules.WithNotReference(r.c, names, rules.FileUnitRegions)}
}

// MatchName reports each file whose base name the regular expression does not match.
func (r FileRule) MatchName(expr string) FileRule {
	return FileRule{rules.WithMatchName(r.c, expr, rules.FileNamed)}
}

// Check reports every violation of the rule through t.
func (r FileRule) Check(t testing.TB) {
	t.Helper()
	r.c.Check(t)
}
