package ssca

import (
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"10kpm/ssca/internal/model"
)

// Packages is the selection of a rule over packages, before Must().
type Packages struct{ c chain[model.Package] }

// That reads as the start of the selectors; it changes nothing.
func (s Packages) That() Packages { return Packages{s.c.step("That()")} }

// HaveImportPath keeps the packages whose import path matches one of the patterns; "p/..."
// matches p and every path below it.
func (s Packages) HaveImportPath(patterns ...string) Packages {
	text := call("HaveImportPath", quoted(patterns)...)
	parsed, err := parsePatterns(patterns)
	if err != nil {
		return Packages{s.c.invalid(text, err.Error())}
	}
	return Packages{s.c.narrow(text, func(p model.Package) bool { return matchesAny(parsed, p.Path(), false) })}
}

// HaveEachImportPath keeps the packages whose import path matches one of the patterns, as
// HaveImportPath does, and fails the rule for each pattern that matches no package of the
// selection, AllowEmpty or not: the patterns name a set the rule requires, so a package that is
// renamed or removed fails the rule instead of falling out of it.
func (s Packages) HaveEachImportPath(patterns ...string) Packages {
	text := call("HaveEachImportPath", quoted(patterns)...)
	parsed, err := parsePatterns(patterns)
	if err != nil {
		return Packages{s.c.invalid(text, err.Error())}
	}
	c := s.c
	for i, p := range parsed {
		if !slices.ContainsFunc(c.units, func(pkg model.Package) bool { return p.matches(pkg.Path(), false) }) {
			c.unmatched = append(slices.Clone(c.unmatched), text+": pattern "+strconv.Quote(patterns[i])+" matches no package")
		}
	}
	return Packages{c.narrow(text, func(p model.Package) bool { return matchesAny(parsed, p.Path(), false) })}
}

// HaveNameSuffix keeps the packages whose name ends in suffix.
func (s Packages) HaveNameSuffix(suffix string) Packages {
	return Packages{s.c.narrow(call("HaveNameSuffix", quoted([]string{suffix})...), func(p model.Package) bool {
		return strings.HasSuffix(p.Name(), suffix)
	})}
}

// AllowEmpty lets the rule pass when the selection is empty.
func (s Packages) AllowEmpty() Packages { return Packages{s.c.allow()} }

// Must ends the selection; the conditions follow.
func (s Packages) Must() PackageRule { return PackageRule{s.c.step("Must()")} }

// PackageRule is a rule over packages after Must(): its conditions, joined by and.
type PackageRule struct{ c chain[model.Package] }

// NotImport reports each import of a non-test file that matches one of the patterns.
func (r PackageRule) NotImport(patterns ...string) PackageRule {
	return PackageRule{withImports(r.c, "NotImport", patterns, false, nonTestFiles)}
}

// OnlyImport reports each import of a non-test file that matches none of the patterns; "std"
// matches every package of the standard library.
func (r PackageRule) OnlyImport(patterns ...string) PackageRule {
	return PackageRule{withImports(r.c, "OnlyImport", patterns, true, nonTestFiles)}
}

// NotCall reports each use, in a non-test file, of one of the named functions: a builtin ("panic",
// "unsafe.Sizeof"), a function by its package's path ("time.Now", "math/rand/v2.N") or a method by
// its receiver as go/types writes it ("(*strings.Builder).Reset", "(io.Reader).Read",
// "(*sync/atomic.Pointer[T]).Load"). A name that no use can match is an invalid argument, and one
// written in another form is quoted in the form its uses have; the packages are resolved whether
// the loaded code imports them or not.
func (r PackageRule) NotCall(names ...string) PackageRule {
	return PackageRule{withNotCall(r.c, names, nonTestFiles)}
}

// HaveNoVarsExcept reports each package-level var of a non-test file that is not of one of the
// kinds, but the blank identifier and a var an AllowingVar written right after it allows by name.
func (r PackageRule) HaveNoVarsExcept(kinds ...VarKind) PackageRule {
	return PackageRule{withVars(r.c, kinds, nonTestFiles)}
}

// AllowingVar allows one package-level var for the HaveNoVarsExcept right before it, which then
// does not report it: name is the var's package's import path and its name joined by a dot
// ("10kpm/ssca/internal/load.stdlibs"), and reason says why it may exist. An empty reason, a
// malformed name, or an AllowingVar that does not follow HaveNoVarsExcept or another AllowingVar is
// an invalid argument; an allowance whose var the judged files do not declare fails the rule, so
// that no stale exemption stays.
func (r PackageRule) AllowingVar(name, reason string) PackageRule {
	return PackageRule{withAllowance(r.c, name, reason)}
}

// HaveNoInit reports each func init declared at the top level of a file of the package, its test
// files included: an init runs in the test binary as well, and no test needs one.
func (r PackageRule) HaveNoInit() PackageRule {
	return PackageRule{withNoInit(r.c, model.Package.Files)}
}

// HaveNameMatching reports each package whose name the regular expression does not match.
func (r PackageRule) HaveNameMatching(expr string) PackageRule {
	return PackageRule{withNameMatching(r.c, expr, func(p model.Package) (string, string, token.Pos) {
		return "package " + p.Name(), p.Name(), packagePos(p)
	})}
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
	return PackageRule{withExports(r.c, names)}
}

// Check reports every violation of the rule through t.
func (r PackageRule) Check(t testing.TB) {
	t.Helper()
	r.c.check(t)
}
