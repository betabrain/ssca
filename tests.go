package ssca

import (
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
)

// Tests is the selection of a rule over test functions and fuzz targets, before Must().
type Tests struct{ c chain.Chain[chain.TestUnit] }

// NameStartsWith keeps the tests whose name starts with one of the prefixes.
func (s Tests) NameStartsWith(prefixes ...string) Tests {
	return Tests{chain.NameStartsWith(s.c, prefixes, chain.TestName)}
}

// NameEndsWith keeps the tests whose name ends with one of the suffixes.
func (s Tests) NameEndsWith(suffixes ...string) Tests {
	return Tests{chain.NameEndsWith(s.c, suffixes, chain.TestName)}
}

// NameContains keeps the tests whose name contains one of the strings.
func (s Tests) NameContains(parts ...string) Tests {
	return Tests{chain.NameContains(s.c, parts, chain.TestName)}
}

// NameMatches keeps the tests whose name one of the regular expressions matches.
func (s Tests) NameMatches(exprs ...string) Tests {
	return Tests{chain.WithNameMatches(s.c, exprs, chain.TestName)}
}

// Or holds the tests of either selection, each once.
func (s Tests) Or(other Tests) Tests {
	return Tests{chain.Combine(s.c, other.c, "Or", chain.TestKey, chain.Union)}
}

// And holds the tests of both selections.
func (s Tests) And(other Tests) Tests {
	return Tests{chain.Combine(s.c, other.c, "And", chain.TestKey, chain.Intersection)}
}

// Except holds the tests of the selection that other does not hold.
func (s Tests) Except(other Tests) Tests {
	return Tests{chain.Combine(s.c, other.c, "Except", chain.TestKey, chain.Difference)}
}

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Tests) AllowEmpty() Tests { return Tests{s.c.Allow()} }

// Must ends the selection; the conditions follow.
func (s Tests) Must() TestRule { return TestRule{s.c.Must()} }

// TestRule is a rule over tests after Must(): its conditions, joined by and. A test's shape, its
// markers, its one Act and an Assert that can fail, is no condition: Load refuses every test out of
// shape; nor are its skips, which Load refuses unless an OptOut of Skip names them. A test's ID in
// its name and the uniqueness of IDs are linkage, which rtm check decides.
type TestRule struct{ c chain.Chain[chain.TestUnit] }

// MatchName reports each test whose name the regular expression does not match.
func (r TestRule) MatchName(expr string) TestRule {
	return TestRule{rules.WithMatchName(r.c, expr, rules.TestNamed)}
}

// Check reports every violation of the rule through t.
func (r TestRule) Check(t testing.TB) {
	t.Helper()
	r.c.Check(t)
}
