package ssca

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// Types is the selection of a rule over package-level types, before Must().
type Types struct{ c chain[typeUnit] }

// Test keeps the types of _test.go files.
func (s Types) Test() Types {
	return Types{s.c.narrow("Test()", func(u typeUnit) bool { return u.file.IsTest() })}
}

// NonTest keeps the types of the files that are not _test.go files.
func (s Types) NonTest() Types {
	return Types{s.c.narrow("NonTest()", func(u typeUnit) bool { return !u.file.IsTest() })}
}

// Exported keeps the exported types.
func (s Types) Exported() Types {
	return Types{s.c.narrow("Exported()", func(u typeUnit) bool { return u.spec.Name.IsExported() })}
}

// Unexported keeps the types that are not exported.
func (s Types) Unexported() Types {
	return Types{s.c.narrow("Unexported()", func(u typeUnit) bool { return !u.spec.Name.IsExported() })}
}

// NameStartsWith keeps the types whose name starts with one of the prefixes.
func (s Types) NameStartsWith(prefixes ...string) Types {
	return Types{withName(s.c, "NameStartsWith", prefixes, typeName, strings.HasPrefix)}
}

// NameEndsWith keeps the types whose name ends with one of the suffixes.
func (s Types) NameEndsWith(suffixes ...string) Types {
	return Types{withName(s.c, "NameEndsWith", suffixes, typeName, strings.HasSuffix)}
}

// NameContains keeps the types whose name contains one of the strings.
func (s Types) NameContains(parts ...string) Types {
	return Types{withName(s.c, "NameContains", parts, typeName, strings.Contains)}
}

// NameMatches keeps the types whose name one of the regular expressions matches.
func (s Types) NameMatches(exprs ...string) Types {
	return Types{withNameMatches(s.c, exprs, typeName)}
}

// Or holds the types of either selection, each once.
func (s Types) Or(other Types) Types { return Types{combine(s.c, other.c, "Or", typeKey, union)} }

// And holds the types of both selections.
func (s Types) And(other Types) Types {
	return Types{combine(s.c, other.c, "And", typeKey, intersection)}
}

// Except holds the types of the selection that other does not hold.
func (s Types) Except(other Types) Types {
	return Types{combine(s.c, other.c, "Except", typeKey, difference)}
}

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Types) AllowEmpty() Types { return Types{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Types) Must() TypeRule { return TypeRule{s.c.step("Must()")} }

// TypeRule is a rule over types after Must(): its conditions, joined by and.
type TypeRule struct{ c chain[typeUnit] }

// HaveDocComment reports each type without a doc comment, or whose doc comment does not start
// with its name after an optional "A", "An" or "The". A type in a parenthesised group without a doc
// comment of its own has the group's, as go doc reads it.
func (r TypeRule) HaveDocComment() TypeRule {
	return TypeRule{r.c.with("HaveDocComment()", "HaveDocComment", func(units []typeUnit) []finding {
		var found []finding
		for _, u := range units {
			doc := u.spec.Doc
			if doc == nil {
				doc = u.gen.Doc
			}
			if err := judgeDoc(doc, u.spec.Name.Name, "A", "An", "The"); err != nil {
				found = append(found, finding{u.spec.Name.Pos(), "type " + u.spec.Name.Name + ": " + err.Error()})
			}
		}
		return found
	})}
}

// MatchName reports each type whose name the regular expression does not match.
func (r TypeRule) MatchName(expr string) TypeRule {
	return TypeRule{withMatchName(r.c, expr, func(u typeUnit) (string, string, token.Pos) {
		return "type " + u.spec.Name.Name, u.spec.Name.Name, u.spec.Name.Pos()
	})}
}

// Check reports every violation of the rule through t.
func (r TypeRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}

// typeKey tells types apart in a set operation; typeName is a type's name for the name selectors.
func typeKey(u typeUnit) *ast.TypeSpec { return u.spec }
func typeName(u typeUnit) string       { return u.spec.Name.Name }
