package ssca

import "testing"

// Packages is the selection of a rule over packages, before Must().
type Packages struct{}

// That reads as the start of the selectors; it changes nothing.
func (s Packages) That() Packages { return s }

// HaveImportPath keeps the packages whose import path matches one of the patterns; "p/..."
// matches p and every path below it.
func (s Packages) HaveImportPath(patterns ...string) Packages { _ = patterns; return s }

// HaveNameSuffix keeps the packages whose name ends in suffix.
func (s Packages) HaveNameSuffix(suffix string) Packages { _ = suffix; return s }

// AllowEmpty lets the rule pass when the selection is empty.
func (s Packages) AllowEmpty() Packages { return s }

// Must ends the selection; the conditions follow.
func (s Packages) Must() PackageRule { return PackageRule{} }

// PackageRule is a rule over packages after Must(): its conditions, joined by and.
type PackageRule struct{}

// NotImport reports each import of a non-test file that matches one of the patterns.
func (r PackageRule) NotImport(patterns ...string) PackageRule { _ = patterns; return r }

// OnlyImport reports each import of a non-test file that matches none of the patterns; "std"
// matches every package of the standard library.
func (r PackageRule) OnlyImport(patterns ...string) PackageRule { _ = patterns; return r }

// NotCall reports each use, in a non-test file, of one of the named functions: a builtin
// ("panic"), a function ("time.Now") or a method ("(*strings.Builder).Reset").
func (r PackageRule) NotCall(names ...string) PackageRule { _ = names; return r }

// HaveNoVarsExcept reports each package-level var of a non-test file that is not of one of the
// kinds; the blank identifier is never reported.
func (r PackageRule) HaveNoVarsExcept(kinds ...VarKind) PackageRule { _ = kinds; return r }

// HaveNameMatching reports each package whose name the regular expression does not match.
func (r PackageRule) HaveNameMatching(expr string) PackageRule { _ = expr; return r }

// Check reports every violation of the rule through t.
func (r PackageRule) Check(t testing.TB) { t.Helper(); t.Errorf("ssca: Check is not implemented") }
