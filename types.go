package ssca

import "testing"

// Types is the selection of a rule over package-level types, before Must().
type Types struct{}

// That reads as the start of the selectors; it changes nothing.
func (s Types) That() Types { return s }

// InPackage keeps the types of the packages whose import path matches one of the patterns.
func (s Types) InPackage(patterns ...string) Types { _ = patterns; return s }

// AreExported keeps the exported types.
func (s Types) AreExported() Types { return s }

// AllowEmpty lets the rule pass when the selection is empty.
func (s Types) AllowEmpty() Types { return s }

// Must ends the selection; the conditions follow.
func (s Types) Must() TypeRule { return TypeRule{} }

// TypeRule is a rule over types after Must(): its conditions, joined by and.
type TypeRule struct{}

// HaveDocComment reports each type without a doc comment, or whose doc comment does not start
// with its name after an optional "A", "An" or "The".
func (r TypeRule) HaveDocComment() TypeRule { return r }

// HaveNameMatching reports each type whose name the regular expression does not match.
func (r TypeRule) HaveNameMatching(expr string) TypeRule { _ = expr; return r }

// Check reports every violation of the rule through t.
func (r TypeRule) Check(t testing.TB) { t.Helper(); t.Errorf("ssca: Check is not implemented") }
