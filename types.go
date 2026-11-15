package ssca

import (
	"go/token"
	"testing"

	"10kpm/ssca/internal/model"
)

// Types is the selection of a rule over package-level types, before Must().
type Types struct{ c chain[typeUnit] }

// That reads as the start of the selectors; it changes nothing.
func (s Types) That() Types { return Types{s.c.step("That()")} }

// InPackage keeps the types of the packages whose import path matches one of the patterns.
func (s Types) InPackage(patterns ...string) Types {
	return Types{inPackage(s.c, patterns, func(u typeUnit) model.Package { return u.pkg })}
}

// AreExported keeps the exported types.
func (s Types) AreExported() Types {
	return Types{s.c.narrow("AreExported()", func(u typeUnit) bool { return u.spec.Name.IsExported() })}
}

// AllowEmpty lets the rule pass when the selection is empty.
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

// HaveNameMatching reports each type whose name the regular expression does not match.
func (r TypeRule) HaveNameMatching(expr string) TypeRule {
	return TypeRule{withNameMatching(r.c, expr, func(u typeUnit) (string, string, token.Pos) {
		return "type " + u.spec.Name.Name, u.spec.Name.Name, u.spec.Name.Pos()
	})}
}

// Check reports every violation of the rule through t.
func (r TypeRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}
