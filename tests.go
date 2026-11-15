package ssca

import (
	"testing"

	"10kpm/ssca/internal/model"
)

// Tests is the selection of a rule over test functions and fuzz targets, before Must().
type Tests struct{ c chain[testUnit] }

// That reads as the start of the selectors; it changes nothing.
func (s Tests) That() Tests { return Tests{s.c.step("That()")} }

// InPackage keeps the tests of the packages whose import path matches one of the patterns.
func (s Tests) InPackage(patterns ...string) Tests {
	return Tests{inPackage(s.c, patterns, func(u testUnit) model.Package { return u.pkg })}
}

// AllowEmpty lets the rule pass when the selection is empty.
func (s Tests) AllowEmpty() Tests { return Tests{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Tests) Must() TestRule { return TestRule{s.c.step("Must()")} }

// TestRule is a rule over tests after Must(): its conditions, joined by and. A test's ID in its
// name and the uniqueness of IDs are linkage, which rtm check decides; ssca judges the shape.
type TestRule struct{ c chain[testUnit] }

// HaveAAAMarkers reports each test whose markers // Arrange, // Act and // Assert break GO-32. A test
// without a function literal passed to t.Run or f.Fuzz holds each marker once, in this order, in
// its body. A test with such literals holds every marker inside them, and each outermost literal
// holds each marker once, in this order: two subtests in sequence carry three markers each, and a
// literal nested in another belongs to the outer one. A marker outside the literals is reported
// alone, since it belongs in one of them. A literal passed to a function or method of the test's
// package that runs it as a case, by t.Run or f.Fuzz or through another such helper, counts as one
// passed to t.Run.
func (r TestRule) HaveAAAMarkers() TestRule {
	return TestRule{r.c.with("HaveAAAMarkers()", "HaveAAAMarkers", aaaFindings)}
}

// NotSkip reports each skip of a test. Declared; not implemented yet.
func (r TestRule) NotSkip() TestRule { return TestRule{r.c.invalid("NotSkip()", "not implemented")} }

// AllowingSkip allows the skips of one function. Declared; not implemented yet.
func (r TestRule) AllowingSkip(name, reason string) TestRule {
	return TestRule{r.c.invalid(call("AllowingSkip", quoted([]string{name, reason})...), "not implemented")}
}

// HaveOneAct reports each Act phase of other than one operation. Declared; not implemented yet.
func (r TestRule) HaveOneAct() TestRule {
	return TestRule{r.c.invalid("HaveOneAct()", "not implemented")}
}

// HaveAssertion reports each Assert phase that cannot fail. Declared; not implemented yet.
func (r TestRule) HaveAssertion() TestRule {
	return TestRule{r.c.invalid("HaveAssertion()", "not implemented")}
}

// Check reports every violation of the rule through t.
func (r TestRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}
