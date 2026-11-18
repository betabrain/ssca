package ssca

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// Tests is the selection of a rule over test functions and fuzz targets, before Must().
type Tests struct{ c chain[testUnit] }

// NameStartsWith keeps the tests whose name starts with one of the prefixes.
func (s Tests) NameStartsWith(prefixes ...string) Tests {
	return Tests{withName(s.c, "NameStartsWith", prefixes, testName, strings.HasPrefix)}
}

// NameEndsWith keeps the tests whose name ends with one of the suffixes.
func (s Tests) NameEndsWith(suffixes ...string) Tests {
	return Tests{withName(s.c, "NameEndsWith", suffixes, testName, strings.HasSuffix)}
}

// NameContains keeps the tests whose name contains one of the strings.
func (s Tests) NameContains(parts ...string) Tests {
	return Tests{withName(s.c, "NameContains", parts, testName, strings.Contains)}
}

// NameMatches keeps the tests whose name one of the regular expressions matches.
func (s Tests) NameMatches(exprs ...string) Tests {
	return Tests{withNameMatches(s.c, exprs, testName)}
}

// Or holds the tests of either selection, each once.
func (s Tests) Or(other Tests) Tests { return Tests{combine(s.c, other.c, "Or", testKey, union)} }

// And holds the tests of both selections.
func (s Tests) And(other Tests) Tests {
	return Tests{combine(s.c, other.c, "And", testKey, intersection)}
}

// Except holds the tests of the selection that other does not hold.
func (s Tests) Except(other Tests) Tests {
	return Tests{combine(s.c, other.c, "Except", testKey, difference)}
}

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Tests) AllowEmpty() Tests { return Tests{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Tests) Must() TestRule { return TestRule{s.c.step("Must()")} }

// TestRule is a rule over tests after Must(): its conditions, joined by and. A test's shape, its
// markers, its one Act and an Assert that can fail, is no condition: Load refuses every test out of
// shape; nor are its skips, which Load refuses unless an OptOut of Skip names them. A test's ID in
// its name and the uniqueness of IDs are linkage, which rtm check decides.
type TestRule struct{ c chain[testUnit] }

// MatchName reports each test whose name the regular expression does not match.
func (r TestRule) MatchName(expr string) TestRule {
	return TestRule{withMatchName(r.c, expr, func(u testUnit) (string, string, token.Pos) {
		return "test " + u.decl.Name.Name, u.decl.Name.Name, u.decl.Name.Pos()
	})}
}

// Check reports every violation of the rule through t.
func (r TestRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}

// testKey tells tests apart in a set operation; testName is a test's name for the name selectors.
func testKey(u testUnit) *ast.FuncDecl { return u.decl }
func testName(u testUnit) string       { return u.decl.Name.Name }
