package ssca

import (
	"go/ast"
	"go/types"
	"slices"
	"testing"

	"10kpm/ssca/internal/model"
)

// Areas and their surfaces (backlog wrna39d1): an area is a named selection of packages, and the
// areas of a rule nest as a tree read from their packages; a surface is a named part of an area
// that the areas it is granted to may use. A reference that crosses into an area needs a surface
// of it open to the referrer, at every area it enters; references within one area's packages are
// free. A package in no area of the rule lies in the module's own area, which no grant names.

// Area is a named selection of packages of a loaded Code, declared with Code.Area. It is a handle:
// the surfaces Surface declares on it are its own, and every copy of it holds them. Its zero value
// is no area: a rule, a grant or a surface given one fails as an invalid argument.
type Area struct{ a *area }

// Surface is a named part of an area, declared with Area.Surface: the declarations its selections
// hold, and the areas that may use them. It is a handle: For and Public record on the surface its
// area holds and return it. Its zero value is no surface, and For and Public on it record nothing.
type Surface struct{ s *surface }

// Selection is what a surface holds: a selection of packages (every exported declaration of
// their non-test files, the exported fields and methods of their exported types included), of
// types (each type with its exported fields and methods, an interface's own methods among them)
// or of functions (each function or method), and the vars and consts SurfaceNames names. It is
// sealed: Packages, Types, Funcs and SurfaceNames are its only variants.
//
//sumtype:decl
type Selection interface{ surfacePart() surfacePart }

// area is what an Area handle points to.
type area struct {
	name     string
	pkgs     chain[model.Package]
	surfaces []*surface
}

// surface is what a Surface handle points to.
type surface struct {
	area       *area
	name       string
	selections []Selection
	grants     []*area
	public     int // how often Public() was written
	forCalls   int // how often For(...) was written
	emptyFor   int // how often For() was written with no area
}

// surfacePart is a selection of a surface, read: its text as written, and, for a selection of a
// load, its load, what it failed on and the declarations it holds in each configuration; for
// SurfaceNames, the names it lists, which the rule resolves in each configuration.
type surfacePart struct {
	text       string
	ofLoad     bool
	load       loadID
	problems   []string
	unmatched  []string
	allowEmpty bool
	groups     [][]surfaceDecl
	names      []string
	packages   [][]string // the packages a Packages selection holds, in each configuration
}

// surfaceDecl is one declaration a surface holds: how a reference to it is named, the import path
// of the package that declares it, and the declared object.
type surfaceDecl struct {
	key string
	pkg string
	obj types.Object
}

// Area declares an area: the packages pkgs holds, under name. A name must be given, and unique
// among the areas of a rule; pkgs must be a selection of this Code that holds a package, without
// AllowEmpty, an argument of its At or Inside that matches nothing failing the rule.
func (c Code) Area(name string, pkgs Packages) Area {
	return Area{&area{name: name, pkgs: pkgs.c}}
}

// Surface declares a surface of the area under name, unique among the area's surfaces, holding
// what the selections hold; each must be a selection of the area's load that holds something,
// without AllowEmpty, and hold declarations of the area's packages alone, and one must be given.
// A surface must state who may use it, with For or Public, but never both.
func (a Area) Surface(name string, selections ...Selection) Surface {
	s := &surface{area: a.a, name: name, selections: slices.Clone(selections)}
	if a.a != nil {
		a.a.surfaces = append(a.a.surfaces, s)
	}
	return Surface{s}
}

// For grants the surface to the areas, and with them to every area nested in them: a reference
// from a package of one of them may use what the surface holds. Each must be an area of the rule;
// For with no area is an invalid argument.
func (s Surface) For(areas ...Area) Surface {
	if s.s == nil {
		return s
	}
	s.s.forCalls++
	for _, a := range areas {
		s.s.grants = append(s.s.grants, a.a)
	}
	if len(areas) == 0 {
		s.s.emptyFor++
	}
	return s
}

// Public grants the surface to every package of the module, the module's own area included.
func (s Surface) Public() Surface {
	if s.s != nil {
		s.s.public++
	}
	return s
}

// SurfaceNames is a selection of single package-level vars and consts, each named by its
// package's path and its name ("10kpm/x/trace.MaxDepth"), which no chain selects. A name that no
// package of the area declares as a var or const is an invalid argument; a function is selected
// by Funcs, a type by Types.
func SurfaceNames(names ...string) Selection { return surfaceNames{names: slices.Clone(names)} }

// surfaceNames is what SurfaceNames returns.
type surfaceNames struct{ names []string }

func (n surfaceNames) surfacePart() surfacePart {
	return surfacePart{text: call("SurfaceNames", quoted(n.names)...), names: slices.Clone(n.names)}
}

func (s Packages) surfacePart() surfacePart {
	p := partOf(s.c, model.Package.Path, packageDecls)
	for _, g := range s.c.groups {
		var paths []string
		for _, pkg := range g.units {
			paths = append(paths, pkg.Path())
		}
		p.packages = append(p.packages, paths)
	}
	return p
}

func (s Types) surfacePart() surfacePart {
	return partOf(s.c, func(u typeUnit) string { return u.pkg.Path() }, func(u typeUnit) []surfaceDecl {
		if obj := typeObject(u); obj != nil {
			return typeDecls(obj)
		}
		return nil
	})
}

func (s Funcs) surfacePart() surfacePart {
	return partOf(s.c, func(u funcUnit) string { return u.pkg.Path() }, func(u funcUnit) []surfaceDecl {
		if fn, ok := u.info.Defs[u.decl.Name].(*types.Func); ok {
			return []surfaceDecl{declOf(fn, usedName(fn))}
		}
		return nil
	})
}

// partOf reads a selection of a load as a surface's part, by the declarations each unit holds,
// each placed in the package of the unit's directory, path, so that a declaration of an external
// test file lies in the package it tests.
func partOf[U any](c chain[U], path func(U) string, decls func(U) []surfaceDecl) surfacePart {
	p := surfacePart{
		text: c.text, ofLoad: true, load: c.load, problems: slices.Clone(c.problems),
		unmatched: slices.Clone(c.unmatched), allowEmpty: c.allowEmpty,
	}
	for _, g := range c.groups {
		var held []surfaceDecl
		for _, unit := range g.units {
			for _, d := range decls(unit) {
				d.pkg = path(unit)
				held = append(held, d)
			}
		}
		p.groups = append(p.groups, held)
	}
	return p
}

// declOf is a declaration a surface holds, named key.
func declOf(obj types.Object, key string) surfaceDecl {
	path := ""
	if obj.Pkg() != nil {
		path = obj.Pkg().Path()
	}
	return surfaceDecl{key: key, pkg: path, obj: obj}
}

// packageDecls are the exported declarations of a package's non-test files: its exported consts,
// vars, functions and types, and the exported fields and methods of its exported types.
func packageDecls(pkg model.Package) []surfaceDecl {
	var out []surfaceDecl
	for _, file := range nonTestFiles(pkg) {
		info := file.Info()
		for _, decl := range file.Syntax().Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if fn, ok := info.Defs[d.Name].(*types.Func); ok && d.Recv == nil && d.Name.IsExported() {
					out = append(out, declOf(fn, usedName(fn)))
				}
			case *ast.GenDecl:
				out = append(out, specDecls(info, d)...)
			}
		}
	}
	return out
}

// specDecls are the exported names a const, var or type declaration declares, a type's exported
// fields and methods with it.
func specDecls(info *types.Info, d *ast.GenDecl) []surfaceDecl {
	var out []surfaceDecl
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			for _, name := range s.Names {
				if obj := info.Defs[name]; obj != nil && name.IsExported() {
					out = append(out, declOf(obj, packageLevelName(obj)))
				}
			}
		case *ast.TypeSpec:
			if obj, ok := info.Defs[s.Name].(*types.TypeName); ok && s.Name.IsExported() {
				out = append(out, typeDecls(obj)...)
			}
		}
	}
	return out
}

// typeDecls are a type and its exported members: the methods declared on it, the fields of its
// struct and the methods its interface declares itself. A member promoted from an embedded type
// is that type's, and a field of an unnamed struct is no declaration of its own.
func typeDecls(obj *types.TypeName) []surfaceDecl {
	out := []surfaceDecl{declOf(obj, packageLevelName(obj))}
	if obj.IsAlias() {
		return out
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return out
	}
	for method := range named.Methods() {
		if method.Exported() {
			out = append(out, declOf(method, usedName(method)))
		}
	}
	switch under := named.Underlying().(type) {
	case *types.Struct:
		for field := range under.Fields() {
			if name := fieldName(field); field.Exported() && name != "" {
				out = append(out, declOf(field, name))
			}
		}
	case *types.Interface:
		for method := range under.ExplicitMethods() {
			if method.Exported() {
				out = append(out, declOf(method, usedName(method)))
			}
		}
	}
	return out
}

// Areas starts the rule over the areas: every reference in the module, in every package, test
// files included, and in every configuration, that crosses into an area must use a declaration a
// surface of that area holds and grants to the referrer, at every area it enters, a blank import
// needing a surface whose Packages selection holds the imported package. A reference is the use
// of an identifier: a call or a value, a type, a selected field or method, a promoted one by
// where it is declared, a type argument, a conversion or an assertion, a composite literal's key;
// a field of an unnamed struct is reached through its struct. References within one area's
// packages are free, and a reference from an area nested in another into that other is within
// it. Areas are refused as invalid arguments when none is given, when one is the zero Area, of
// another load, unnamed, named twice or holding no package, when two hold the same packages or
// overlap without one holding the other, and when a surface of one holds a declaration of an area
// nested in it that no surface of that area holds.
func (c Code) Areas(areas ...Area) Areas {
	names := make([]string, len(areas))
	held := make([]*area, len(areas))
	for i, a := range areas {
		held[i] = a.a
		names[i] = "<zero Area>"
		if a.a != nil {
			names[i] = a.a.name
		}
	}
	return Areas{code: c, areas: held, text: call("Areas", names...)}
}

// Areas is the rule over areas that Code.Areas starts.
type Areas struct {
	code  Code
	areas []*area
	text  string
}

// Check reports through t every invalid argument of the areas, their surfaces and their grants;
// else every argument of an area's or a surface's At or Inside that matched nothing; else every
// reference that crosses into an area off the surfaces open to it, at the reference.
func (r Areas) Check(t testing.TB) {
	t.Helper()
}
