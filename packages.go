package ssca

import (
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// Packages is the selection of a rule over packages, before Must().
type Packages struct{ c chain.Chain[model.Package] }

// At keeps exactly the packages whose import path is one of the paths: a package below a path is
// not kept. Each path that matches no package of the selection fails the rule, AllowEmpty or not:
// the paths name packages the rule requires, so a package that is renamed or removed fails the
// rule instead of falling out of it. A path is an import path; one ending in /... is an invalid
// argument, Inside being the form that keeps a package and every package below it.
func (s Packages) At(paths ...string) Packages {
	return Packages{chain.WithPaths(s.c, "At", paths, false)}
}

// Inside keeps each package whose import path is one of the paths or lies below one, element by
// element: Inside("a/b") keeps a/b and a/b/c, not a/bc. Each path that matches no package of the
// selection, itself or below, fails the rule as At's does.
func (s Packages) Inside(paths ...string) Packages {
	return Packages{chain.WithPaths(s.c, "Inside", paths, true)}
}

// NameStartsWith keeps the packages whose name, not path, starts with one of the prefixes.
func (s Packages) NameStartsWith(prefixes ...string) Packages {
	return Packages{chain.NameStartsWith(s.c, prefixes, model.Package.Name)}
}

// NameEndsWith keeps the packages whose name ends with one of the suffixes.
func (s Packages) NameEndsWith(suffixes ...string) Packages {
	return Packages{chain.NameEndsWith(s.c, suffixes, model.Package.Name)}
}

// NameContains keeps the packages whose name contains one of the strings.
func (s Packages) NameContains(parts ...string) Packages {
	return Packages{chain.NameContains(s.c, parts, model.Package.Name)}
}

// NameMatches keeps the packages whose name one of the regular expressions matches.
func (s Packages) NameMatches(exprs ...string) Packages {
	return Packages{chain.WithNameMatches(s.c, exprs, model.Package.Name)}
}

// Or holds the packages of either selection, each once.
func (s Packages) Or(other Packages) Packages {
	return Packages{chain.Combine(s.c, other.c, "Or", chain.PackageKey, chain.Union)}
}

// And holds the packages of both selections.
func (s Packages) And(other Packages) Packages {
	return Packages{chain.Combine(s.c, other.c, "And", chain.PackageKey, chain.Intersection)}
}

// Except holds the packages of the selection that other does not hold.
func (s Packages) Except(other Packages) Packages {
	return Packages{chain.Combine(s.c, other.c, "Except", chain.PackageKey, chain.Difference)}
}

// Files steps down to every file of the selected packages, their test files included.
func (s Packages) Files() Files { return Files{chain.Descend(s.c, "Files()", chain.FilesOf)} }

// Funcs steps down to every function and method the selected packages' files declare.
func (s Packages) Funcs() Funcs { return Funcs{chain.Descend(s.c, "Funcs()", chain.PackageFuncs)} }

// Types steps down to every package-level type the selected packages' files declare.
func (s Packages) Types() Types { return Types{chain.Descend(s.c, "Types()", chain.PackageTypes)} }

// Tests steps down to every test function and fuzz target of the selected packages.
func (s Packages) Tests() Tests { return Tests{chain.Descend(s.c, "Tests()", chain.PackageTests)} }

// AllowEmpty lets the rule pass when the selection is empty. It counts on the selection Must()
// ends: written before a step down or on an operand of a set operation, it is an invalid argument.
func (s Packages) AllowEmpty() Packages { return Packages{s.c.Allow()} }

// Must ends the selection; the conditions follow.
func (s Packages) Must() PackageRule { return PackageRule{s.c.Must()} }

// PackageRule is a rule over packages after Must(): its conditions, joined by and.
type PackageRule struct{ c chain.Chain[model.Package] }

// NotImport reports each import of a non-test file that matches one of the patterns.
func (r PackageRule) NotImport(patterns ...string) PackageRule {
	return PackageRule{rules.WithImports(r.c, "NotImport", patterns, false, chain.NonTestFiles)}
}

// OnlyImport reports each import of a non-test file that matches none of the patterns; "std"
// matches every package of the standard library.
func (r PackageRule) OnlyImport(patterns ...string) PackageRule {
	return PackageRule{rules.WithImports(r.c, "OnlyImport", patterns, true, chain.NonTestFiles)}
}

// NotCall reports each use, in a non-test file, of one of the named functions: a builtin ("panic",
// "unsafe.Sizeof"), a function by its package's path ("time.Now", "math/rand/v2.N") or a method by
// its receiver as go/types writes it ("(*strings.Builder).Reset", "(io.Reader).Read",
// "(*sync/atomic.Pointer[T]).Load"). A name that no use can match is an invalid argument, and one
// written in another form is quoted in the form its uses have; the packages are resolved whether
// the loaded code imports them or not.
func (r PackageRule) NotCall(names ...string) PackageRule {
	return PackageRule{rules.WithNotCall(r.c, names, rules.PackageRegions)}
}

// NotReference reports each use, in a non-test file, of one of the named declarations, read or
// written, called or not: a builtin, function or method named as NotCall names it; a
// package-level var, const or type by its package's path and its name ("os.Args",
// "math.MaxInt", "time.Duration"); and a field of a struct type its package declares, by the type
// ("net/http.Request.Header"), a field promoted through an embedded type included. Uses are
// resolved by type, so that a local of the same name is not reported. A name that no use can
// match is an invalid argument, and one written in another form, a promoted field by the type
// that embeds it among them, is quoted in the form its uses have; the packages are resolved
// whether the loaded code imports them or not.
func (r PackageRule) NotReference(names ...string) PackageRule {
	return PackageRule{rules.WithNotReference(r.c, names, rules.PackageRegions)}
}

// NotBeImportedBy reports each import of a selected package by a non-test file of a package
// importers holds, at the import: a test file is no importer, nor is an external test package. The
// argument is a selection of the same load that holds a package; written otherwise, or with
// AllowEmpty, it is an invalid argument, and an argument of its At or Inside that matches nothing
// fails the rule as one of the rule's own does.
func (r PackageRule) NotBeImportedBy(importers Packages) PackageRule {
	return PackageRule{rules.WithImportedBy(r.c, "NotBeImportedBy", importers.c, false)}
}

// OnlyBeImportedBy reports each import of a selected package by a non-test file of a package of
// the load that importers does not hold, a package of the selection included, at the import; its
// argument is read as NotBeImportedBy reads it.
func (r PackageRule) OnlyBeImportedBy(importers Packages) PackageRule {
	return PackageRule{rules.WithImportedBy(r.c, "OnlyBeImportedBy", importers.c, true)}
}

// MatchName reports each package whose name the regular expression does not match.
func (r PackageRule) MatchName(expr string) PackageRule {
	return PackageRule{rules.WithMatchName(r.c, expr, rules.PackageNamed)}
}

// ExportExactly reports each name a package's non-test files export that names does not list, and
// each listed name the package does not export. A name is a top-level const, var, func or type
// ("Load"), or a member of an exported type qualified by the type ("Code.Packages"): an exported
// method declared on the type, an alias of it as the receiver included, an exported field of its
// struct (an embedded one by its type's name), an exported method of its interface, and an exported
// field or method it gains from an unexported type it embeds, of whatever kind. Members promoted
// from an exported embedded type are not names of their own: they are pinned where they are
// declared, as are the members of a type defined over an exported type ("type T2 T1"); a type
// defined over an unexported type of its package names that type's members as its own. The
// exported members of an unexported type that the exported names reach, through a type, a
// signature or a type-parameter constraint a caller sees, are qualified by that type ("impl.Do"),
// and the exported fields of the unnamed struct type an exported var is declared with by the var
// ("Config.Port"); an unnamed struct anywhere else has its fields named by nothing. The surface is
// the package's as its non-test files build it: a method an in-package test file declares on its
// types, an export_test.go accessor among them, is no member and reaches nothing.
func (r PackageRule) ExportExactly(names ...string) PackageRule {
	return PackageRule{rules.WithExports(r.c, names)}
}

// Check reports every violation of the rule through t.
func (r PackageRule) Check(t testing.TB) {
	t.Helper()
	r.c.Check(t)
}
