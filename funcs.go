package ssca

import "testing"

// Funcs is the selection of a rule over functions and methods, before Must().
type Funcs struct{}

// That reads as the start of the selectors; it changes nothing.
func (s Funcs) That() Funcs { return s }

// InPackage keeps the functions of the packages whose import path matches one of the patterns.
func (s Funcs) InPackage(patterns ...string) Funcs { _ = patterns; return s }

// AreExported keeps the exported functions, and the methods whose name and receiver type are
// exported.
func (s Funcs) AreExported() Funcs { return s }

// AllowEmpty lets the rule pass when the selection is empty.
func (s Funcs) AllowEmpty() Funcs { return s }

// Must ends the selection; the conditions follow.
func (s Funcs) Must() FuncRule { return FuncRule{} }

// FuncRule is a rule over functions after Must(): its conditions, joined by and.
type FuncRule struct{}

// HaveDocComment reports each function without a doc comment, or whose doc comment does not
// start with its name.
func (r FuncRule) HaveDocComment() FuncRule { return r }

// HaveNameMatching reports each function whose name the regular expression does not match.
func (r FuncRule) HaveNameMatching(expr string) FuncRule { _ = expr; return r }

// Check reports every violation of the rule through t.
func (r FuncRule) Check(t testing.TB) { t.Helper(); t.Errorf("ssca: Check is not implemented") }
