package ssca

import (
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/arch"
)

// Areas and their surfaces (spec ADR-0016): an area is a named selection of packages, and the
// areas of a rule nest as a tree read from their packages; a surface is a named part of an area
// that the areas it is granted to may use. A reference that crosses into an area needs a surface
// of it open to the referrer, at every area it enters; references within one area's packages are
// free. Every package of the module lies in an area of the rule (spec ADR-0016). Areas and
// surfaces are values, built in one expression, a grant naming an area by its name.

// Area is an area of a loaded Code, built by Code.Area: a named selection of packages and the
// surfaces it offers. It is a value, as every step of ssca is: the surfaces it holds are copies,
// which nothing done after changes. Its zero value is no area: a rule given one fails as an
// invalid argument.
type Area struct{ a arch.Area }

func (a Area) engine() arch.Area { return a.a }

// AreaSurface is a named part of an area, built by Surface: the declarations its selections
// hold, and the areas that may use them. It is a value: For, Public and ImplementedBy return a new
// surface and leave the receiver as it was, so that one surface given to two areas is a copy in
// each. Its zero value is no surface: an area given one fails the rule as an invalid argument.
type AreaSurface struct{ s arch.Surface }

func (s AreaSurface) engine() arch.Surface { return s.s }

// Selection is what a surface holds: a selection of packages (every exported declaration of
// their non-test files, the exported fields and methods of their exported types included), of
// types (each type with its exported fields and methods, an interface's own methods among them)
// or of functions (each function or method), and the vars and consts SurfaceNames names. It is
// sealed: Packages, Types, Funcs and SurfaceNames are its only variants.
//
//sumtype:decl
type Selection interface{ engine() arch.Part }

func (s Packages) engine() arch.Part { return arch.PackagesPart(s.c) }

func (s Types) engine() arch.Part { return arch.TypesPart(s.c) }

func (s Funcs) engine() arch.Part { return arch.FuncsPart(s.c) }

// surfaceNames is what SurfaceNames returns.
type surfaceNames struct{ part arch.Part }

func (n surfaceNames) engine() arch.Part { return n.part }

// Area builds an area: the packages pkgs holds, under name, with the surfaces given, each a copy.
// A name must be given, and unique among the areas of a rule; pkgs must be a selection of this
// Code that holds a package, without AllowEmpty, an argument of its At or Inside that matches
// nothing failing the rule; each surface must be one Surface built, its name unique in the area.
func (c Code) Area(name string, pkgs Packages, surfaces ...AreaSurface) Area {
	return Area{arch.NewArea(name, pkgs.c, surfaces, AreaSurface.engine)}
}

// Surface builds a surface named name, holding what the selections hold; each must be a selection
// of its area's load that holds something, without AllowEmpty, and hold declarations of the
// area's packages alone, and one must be given. A surface must state who may use it, with For or
// Public, but never both.
func Surface(name string, selections ...Selection) AreaSurface {
	return AreaSurface{arch.NewSurface(name, selections, Selection.engine)}
}

// For returns the surface granted to the areas named, besides those it is granted to, and with
// them to every area nested in them: a reference from a package of one of them may use what the
// surface holds. Each name must be the name of an area given to the rule; For with no name is an
// invalid argument.
func (s AreaSurface) For(names ...string) AreaSurface { return AreaSurface{s.s.For(names)} }

// Public returns the surface granted to every area of the rule, and so to every package of the
// module, each of which lies in one.
func (s AreaSurface) Public() AreaSurface { return AreaSurface{s.s.Public()} }

// ImplementedBy returns the surface that requires each interface it holds to have at least one
// type in the area named implementing it, by value or through its pointer, a method with a
// pointer receiver counting: a type of the area's non-test files that is no interface. The name
// must be the name of an area given to the rule, and the surface must hold interfaces alone, their
// methods aside; a surface holding anything else is an invalid argument for it. Written again, it
// requires each area it names.
func (s AreaSurface) ImplementedBy(name string) AreaSurface {
	return AreaSurface{s.s.ImplementedBy(name)}
}

// SurfaceNames is a selection of single package-level vars and consts, each named by its
// package's path and its name ("10kpm/x/trace.MaxDepth"), which no chain selects. A name that no
// package of the area declares as a var or const is an invalid argument; a function is selected
// by Funcs, a type by Types.
func SurfaceNames(names ...string) Selection { return surfaceNames{arch.NamesPart(names)} }

// Areas starts the rule over the areas: every reference in the module, in every package, test
// files included, and in every configuration, that crosses into an area must use a declaration a
// surface of that area holds and grants to the referrer, at every area it enters, a blank import
// needing a surface whose Packages selection holds the imported package. A reference is the use
// of an identifier: a call or a value, a type, a selected field or method, a promoted one by
// where it is declared, a type argument, a conversion or an assertion, a composite literal's key;
// a field of an unnamed struct is reached through its struct. References within one area's
// packages are free, and a reference from an area nested in another into that other is within
// it. Every package of the module must lie in an area: a package in none is reported, at its
// first file, and its references are not judged, since no grant can name it. Areas are refused as
// invalid arguments when none is given, when one is the zero Area, of another load, unnamed, named
// twice or holding no package, when two hold the same packages or overlap without one holding the
// other, and when a surface of one holds a declaration of an area nested in it that no surface of
// that area holds.
func (c Code) Areas(areas ...Area) Areas { return Areas{arch.NewRule(c.c, areas, Area.engine)} }

// Areas is the rule over areas that Code.Areas starts.
type Areas struct{ r arch.Rule }

// AllowCycle allows a cycle between the sibling areas a and b, for the reason given: the
// references between them, both ways, are left out of the cycle check. Both must be areas of the
// rule, matched by name, distinct, nested in the same area or in none, and the reason must be
// given; an opt-out of a pair that lies on no cycle fails the rule as stale.
func (r Areas) AllowCycle(a, b Area, reason string) Areas {
	return Areas{r.r.AllowCycle(a.a, b.a, reason)}
}

// Check reports through t every invalid argument of the areas, their surfaces and their grants;
// else every argument of an area's or a surface's At or Inside that matched nothing; else every
// package in no area, at its first file, and every reference that crosses into an area off the
// surfaces open to it, at the reference.
func (r Areas) Check(t testing.TB) {
	t.Helper()
	r.r.Check(t)
}
