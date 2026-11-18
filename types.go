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

// Implementing keeps the types that implement the interface iface, by value or through their
// pointer, a method with a pointer receiver counting, an interface type that holds its methods
// included; a generic type is judged as instantiated with its own type parameters. iface is
// named by its package's path and its name ("io.Reader", "10kpm/x/domain.Repository"), or by its
// name alone when predeclared ("error"), the package resolved whether the loaded code imports it or
// not; an empty name, one no package declares as a type and one of a type that is no interface
// are invalid arguments.
func (s Types) Implementing(iface string) Types {
	return Types{withImplementing(s.c, "Implementing", iface, true)}
}

// NotImplementing keeps the types Implementing does not keep.
func (s Types) NotImplementing(iface string) Types {
	return Types{withImplementing(s.c, "NotImplementing", iface, false)}
}

// Embedding keeps the struct types with an embedded field of the named type or a pointer to it,
// and the interface types that embed it, a field of their own: one promoted from another embedded
// type does not count, and an instance of a generic type counts as the type. The type is named as
// Implementing names an interface, of any kind; an empty name and one no package declares as a
// type are invalid arguments.
func (s Types) Embedding(name string) Types {
	return Types{withEmbedding(s.c, "Embedding", name, true)}
}

// NotEmbedding keeps the types Embedding does not keep.
func (s Types) NotEmbedding(name string) Types {
	return Types{withEmbedding(s.c, "NotEmbedding", name, false)}
}

// Interfaces keeps the interface types, constraints included.
func (s Types) Interfaces() Types { return Types{s.c.narrow("Interfaces()", isInterface)} }

// NonInterfaces keeps the types that are not interface types.
func (s Types) NonInterfaces() Types {
	return Types{s.c.narrow("NonInterfaces()", func(u typeUnit) bool { return !isInterface(u) })}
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
func (s Types) Must() TypeRule { return TypeRule{s.c.must()} }

// TypeRule is a rule over types after Must(): its conditions, joined by and.
type TypeRule struct{ c chain[typeUnit] }

// MatchName reports each type whose name the regular expression does not match.
func (r TypeRule) MatchName(expr string) TypeRule {
	return TypeRule{withMatchName(r.c, expr, func(u typeUnit) (string, string, token.Pos) {
		return "type " + u.spec.Name.Name, u.spec.Name.Name, u.spec.Name.Pos()
	})}
}

// Implement reports each type that does not implement the interface iface, read and named as
// Types.Implementing reads and names it.
func (r TypeRule) Implement(iface string) TypeRule {
	return TypeRule{withImplement(r.c, "Implement", iface, true)}
}

// NotImplement reports each type that implements the interface iface, read and named as
// Types.Implementing reads and names it.
func (r TypeRule) NotImplement(iface string) TypeRule {
	return TypeRule{withImplement(r.c, "NotImplement", iface, false)}
}

// BeInside reports each type that lies outside the packages the paths name, read as
// FuncRule.BeInside reads them.
func (r TypeRule) BeInside(paths ...string) TypeRule {
	return TypeRule{withBeInside(r.c, paths, func(u typeUnit) (string, string, token.Pos) {
		return "type " + u.spec.Name.Name, u.pkg.Path(), u.spec.Name.Pos()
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
