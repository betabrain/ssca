package ssca

import (
	"go/token"
	"strings"
	"testing"

	"10kpm/ssca/internal/model"
)

// Files is the selection of a rule over files, before Must().
type Files struct{ c chain[fileUnit] }

// Test keeps the _test.go files.
func (s Files) Test() Files {
	return Files{s.c.narrow("Test()", func(u fileUnit) bool { return u.file.IsTest() })}
}

// NonTest keeps the files that are not _test.go files.
func (s Files) NonTest() Files {
	return Files{s.c.narrow("NonTest()", func(u fileUnit) bool { return !u.file.IsTest() })}
}

// NameStartsWith keeps the files whose base name, with its extension, starts with one of the prefixes.
func (s Files) NameStartsWith(prefixes ...string) Files {
	return Files{withName(s.c, "NameStartsWith", prefixes, fileName, strings.HasPrefix)}
}

// NameEndsWith keeps the files whose base name, with its extension, ends with one of the suffixes.
func (s Files) NameEndsWith(suffixes ...string) Files {
	return Files{withName(s.c, "NameEndsWith", suffixes, fileName, strings.HasSuffix)}
}

// NameContains keeps the files whose base name, with its extension, contains one of the strings.
func (s Files) NameContains(parts ...string) Files {
	return Files{withName(s.c, "NameContains", parts, fileName, strings.Contains)}
}

// NameMatches keeps the files whose base name, with its extension, one of the regular expressions matches.
func (s Files) NameMatches(exprs ...string) Files {
	return Files{withNameMatches(s.c, exprs, fileName)}
}

// Or holds the files of either selection, each once.
func (s Files) Or(other Files) Files { return Files{combine(s.c, other.c, "Or", fileKey, union)} }

// And holds the files of both selections.
func (s Files) And(other Files) Files {
	return Files{combine(s.c, other.c, "And", fileKey, intersection)}
}

// Except holds the files of the selection that other does not hold.
func (s Files) Except(other Files) Files {
	return Files{combine(s.c, other.c, "Except", fileKey, difference)}
}

// Funcs steps down to every function and method the selected files declare.
func (s Files) Funcs() Funcs { return Funcs{descend(s.c, "Funcs()", funcsOf(s.c.units))} }

// Types steps down to every package-level type the selected files declare.
func (s Files) Types() Types { return Types{descend(s.c, "Types()", typesOf(s.c.units))} }

// Tests steps down to every test function and fuzz target of the selected files.
func (s Files) Tests() Tests { return Tests{descend(s.c, "Tests()", testsOf(s.c.units))} }

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Files) AllowEmpty() Files { return Files{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Files) Must() FileRule { return FileRule{s.c.step("Must()")} }

// FileRule is a rule over files after Must(): its conditions, joined by and.
type FileRule struct{ c chain[fileUnit] }

// NotImport reports each import that matches one of the patterns.
func (r FileRule) NotImport(patterns ...string) FileRule {
	return FileRule{withImports(r.c, "NotImport", patterns, false, fileOf)}
}

// OnlyImport reports each import that matches none of the patterns; "std" matches every package
// of the standard library.
func (r FileRule) OnlyImport(patterns ...string) FileRule {
	return FileRule{withImports(r.c, "OnlyImport", patterns, true, fileOf)}
}

// NotCall reports each use of one of the named functions, named as PackageRule.NotCall names them.
func (r FileRule) NotCall(names ...string) FileRule {
	return FileRule{withNotCall(r.c, names, fileOf)}
}

// HaveNoVarsExcept reports each package-level var that is not of one of the kinds, but the blank
// identifier and a var an AllowingVar written right after it allows by name.
func (r FileRule) HaveNoVarsExcept(kinds ...VarKind) FileRule {
	return FileRule{withVars(r.c, kinds, fileOf)}
}

// AllowingVar allows one package-level var for the HaveNoVarsExcept right before it, named and
// checked as PackageRule.AllowingVar names and checks it.
func (r FileRule) AllowingVar(name, reason string) FileRule {
	return FileRule{withAllowance(r.c, name, reason)}
}

// HaveNoInit reports each func init declared at the top level of the file.
func (r FileRule) HaveNoInit() FileRule {
	return FileRule{withNoInit(r.c, fileOf)}
}

// MatchName reports each file whose base name the regular expression does not match.
func (r FileRule) MatchName(expr string) FileRule {
	return FileRule{withMatchName(r.c, expr, func(u fileUnit) (string, string, token.Pos) {
		return "file " + fileBase(u.file), fileBase(u.file), u.file.Syntax().Package
	})}
}

// Check reports every violation of the rule through t.
func (r FileRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}

func fileOf(u fileUnit) []model.File { return []model.File{u.file} }

// fileKey tells files apart in a set operation; fileName is a file's name for the name selectors.
func fileKey(u fileUnit) string  { return u.file.Name() }
func fileName(u fileUnit) string { return fileBase(u.file) }
