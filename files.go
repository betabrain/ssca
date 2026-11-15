package ssca

import (
	"go/token"
	"testing"

	"10kpm/ssca/internal/model"
)

// Files is the selection of a rule over files, before Must().
type Files struct{ c chain[fileUnit] }

// That reads as the start of the selectors; it changes nothing.
func (s Files) That() Files { return Files{s.c.step("That()")} }

// InPackage keeps the files of the packages whose import path matches one of the patterns.
func (s Files) InPackage(patterns ...string) Files {
	return Files{inPackage(s.c, patterns, func(u fileUnit) model.Package { return u.pkg })}
}

// AreTests keeps the _test.go files.
func (s Files) AreTests() Files {
	return Files{s.c.narrow("AreTests()", func(u fileUnit) bool { return u.file.IsTest() })}
}

// AreNotTests keeps the files that are not _test.go files.
func (s Files) AreNotTests() Files {
	return Files{s.c.narrow("AreNotTests()", func(u fileUnit) bool { return !u.file.IsTest() })}
}

// AllowEmpty lets the rule pass when the selection is empty.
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

// HaveNoVarsExcept reports each package-level var that is not of one of the kinds. It never reports
// ssca's own standard-library cache, the var stdlibs of 10kpm/ssca/internal/load: the one exception
// to ssca's rule against package-level state.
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

// HaveNameMatching reports each file whose base name the regular expression does not match.
func (r FileRule) HaveNameMatching(expr string) FileRule {
	return FileRule{withNameMatching(r.c, expr, func(u fileUnit) (string, string, token.Pos) {
		return "file " + fileBase(u.file), fileBase(u.file), u.file.Syntax().Package
	})}
}

// Check reports every violation of the rule through t.
func (r FileRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}

func fileOf(u fileUnit) []model.File { return []model.File{u.file} }

// inPackage narrows any unit kind to the packages whose import path matches one of the patterns.
func inPackage[U any](c chain[U], patterns []string, pkg func(U) model.Package) chain[U] {
	text := call("InPackage", quoted(patterns)...)
	parsed, err := parsePatterns(patterns)
	if err != nil {
		return c.invalid(text, err.Error())
	}
	return c.narrow(text, func(u U) bool { return matchesAny(parsed, pkg(u).Path(), false) })
}
