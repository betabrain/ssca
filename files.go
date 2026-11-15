package ssca

import "testing"

// Files is the selection of a rule over files, before Must().
type Files struct{}

// That reads as the start of the selectors; it changes nothing.
func (s Files) That() Files { return s }

// InPackage keeps the files of the packages whose import path matches one of the patterns.
func (s Files) InPackage(patterns ...string) Files { _ = patterns; return s }

// AreTests keeps the _test.go files.
func (s Files) AreTests() Files { return s }

// AreNotTests keeps the files that are not _test.go files.
func (s Files) AreNotTests() Files { return s }

// AllowEmpty lets the rule pass when the selection is empty.
func (s Files) AllowEmpty() Files { return s }

// Must ends the selection; the conditions follow.
func (s Files) Must() FileRule { return FileRule{} }

// FileRule is a rule over files after Must(): its conditions, joined by and.
type FileRule struct{}

// NotImport reports each import that matches one of the patterns.
func (r FileRule) NotImport(patterns ...string) FileRule { _ = patterns; return r }

// OnlyImport reports each import that matches none of the patterns; "std" matches every package
// of the standard library.
func (r FileRule) OnlyImport(patterns ...string) FileRule { _ = patterns; return r }

// NotCall reports each use of one of the named functions.
func (r FileRule) NotCall(names ...string) FileRule { _ = names; return r }

// HaveNoVarsExcept reports each package-level var that is not of one of the kinds.
func (r FileRule) HaveNoVarsExcept(kinds ...VarKind) FileRule { _ = kinds; return r }

// HaveNameMatching reports each file whose base name the regular expression does not match.
func (r FileRule) HaveNameMatching(expr string) FileRule { _ = expr; return r }

// Check reports every violation of the rule through t.
func (r FileRule) Check(t testing.TB) { t.Helper(); t.Errorf("ssca: Check is not implemented") }
