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
// shape. A test's ID in its name and the uniqueness of IDs are linkage, which rtm check decides.
type TestRule struct{ c chain[testUnit] }

// NotSkip reports each call of Skip, Skipf or SkipNow, on any value of package testing, that a
// test makes in its body or in a function or method of its module it calls, directly or through
// others: a skipped test proves nothing, and a helper's skip skips its caller. The module's
// packages are those the Load holds, the ones it reaches only by an import included. A
// function used as a value counts as called: a method value of Skip, Skipf or SkipNow (skip :=
// t.Skip) is a skip where it is taken, and a helper taken as a value is followed, as is the value a
// package-level var of the module is declared with (var RequireTool = requireTool). A method named
// Skip, Skipf or SkipNow of any interface counts as a skip too, since a testing value may stand
// behind it, and a call of an interface's method is followed into every method of that name the
// module's packages declare. A value stored by code the test does not reach is not followed. A
// skip is reported at its position, naming the test, and once for each test that reaches it. Since
// a call that is not followed can reach a skip all the same, such as the standard library's call of
// a String method through an interface, every other use of Skip, Skipf or SkipNow written in the
// code the tests' binaries hold, every file of their packages and the non-test files of the
// module's packages they import, is reported once too, naming the declaration it lies in.
func (r TestRule) NotSkip() TestRule {
	return TestRule{withNotSkip(r.c)}
}

// AllowingSkip allows the skips of one function for the NotSkip right before it: name is the
// function's package's import path and its name joined by a dot ("10kpm/x/store.requireGit"), a
// method's with its receiver's type ("10kpm/x/store.fixture.needGo"), and reason says why it may
// skip. An empty reason, a malformed name, or an AllowingSkip that does not follow NotSkip or another
// AllowingSkip is an invalid argument; an allowance whose function no judged test reaches with a
// skip fails the rule, so that no stale exemption stays.
func (r TestRule) AllowingSkip(name, reason string) TestRule {
	return TestRule{withSkipAllowance(r.c, name, reason)}
}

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
