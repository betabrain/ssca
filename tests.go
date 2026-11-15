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

// TestRule is a rule over tests after Must(): its conditions, joined by and.
type TestRule struct{ c chain[testUnit] }

// HaveIDInName reports each test whose name is not Test_{id}_{Slug} (Fuzz_{id}_{Slug} for a fuzz
// target), the ID eight characters of 0123456789abcdefghjkmnpqrstvwxyz starting with a letter.
func (r TestRule) HaveIDInName() TestRule {
	return TestRule{r.c.with("HaveIDInName()", "HaveIDInName", idFindings)}
}

// HaveAAAMarkers reports each test whose markers // Arrange, // Act and // Assert break GO-32. A test
// without a function literal passed to t.Run or f.Fuzz holds each marker once, in this order, in
// its body. A test with such literals holds every marker inside them, and each outermost literal
// holds each marker once, in this order: two subtests in sequence carry three markers each, and a
// literal nested in another belongs to the outer one. A marker outside the literals is reported
// alone, since it belongs in one of them.
func (r TestRule) HaveAAAMarkers() TestRule {
	return TestRule{r.c.with("HaveAAAMarkers()", "HaveAAAMarkers", aaaFindings)}
}

// HaveUniqueIDs reports each test whose ID an earlier test of the selection already carries.
func (r TestRule) HaveUniqueIDs() TestRule {
	return TestRule{r.c.with("HaveUniqueIDs()", "HaveUniqueIDs", uniqueFindings(r.c))}
}

// Check reports every violation of the rule through t.
func (r TestRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}
