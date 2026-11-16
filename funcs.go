package ssca

import (
	"go/ast"
	"go/token"
	"testing"

	"10kpm/ssca/internal/model"
)

// Funcs is the selection of a rule over functions and methods, before Must().
type Funcs struct{ c chain[funcUnit] }

// That reads as the start of the selectors; it changes nothing.
func (s Funcs) That() Funcs { return Funcs{s.c.step("That()")} }

// InPackage keeps the functions of the packages whose import path matches one of the patterns.
func (s Funcs) InPackage(patterns ...string) Funcs {
	return Funcs{inPackage(s.c, patterns, func(u funcUnit) model.Package { return u.pkg })}
}

// AreExported keeps the exported functions, and the methods whose name and receiver type are
// exported, the type as written or as the type an alias of it names.
func (s Funcs) AreExported() Funcs {
	return Funcs{s.c.narrow("AreExported()", func(u funcUnit) bool {
		base := receiverBase(u.info, u.decl)
		return u.decl.Name.IsExported() && (base == "" || ast.IsExported(base) || ast.IsExported(writtenReceiver(u.decl)))
	})}
}

// AllowEmpty lets the rule pass when the selection is empty.
func (s Funcs) AllowEmpty() Funcs { return Funcs{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Funcs) Must() FuncRule { return FuncRule{s.c.step("Must()")} }

// FuncRule is a rule over functions after Must(): its conditions, joined by and.
type FuncRule struct{ c chain[funcUnit] }

// HaveDocComment reports each function without a doc comment, or whose doc comment does not
// start with its name.
func (r FuncRule) HaveDocComment() FuncRule {
	return FuncRule{r.c.with("HaveDocComment()", "HaveDocComment", func(units []funcUnit) []finding {
		var found []finding
		for _, u := range units {
			if err := judgeDoc(u.decl.Doc, u.decl.Name.Name); err != nil {
				found = append(found, finding{u.decl.Name.Pos(), funcLabel(u.info, u.decl) + ": " + err.Error()})
			}
		}
		return found
	})}
}

// HaveNameMatching reports each function whose name the regular expression does not match.
func (r FuncRule) HaveNameMatching(expr string) FuncRule {
	return FuncRule{withNameMatching(r.c, expr, func(u funcUnit) (string, string, token.Pos) {
		return funcLabel(u.info, u.decl), u.decl.Name.Name, u.decl.Name.Pos()
	})}
}

// Check reports every violation of the rule through t.
func (r FuncRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}
