package ssca

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// Areas and their surfaces (backlog wrna39d1): an area is a named selection of packages, and the
// areas of a rule nest as a tree read from their packages; a surface is a named part of an area
// that the areas it is granted to may use. A reference that crosses into an area needs a surface
// of it open to the referrer, at every area it enters; references within one area's packages are
// free. Every package of the module lies in an area of the rule (backlog rvz4tgj9). Areas and
// surfaces are values, built in one expression, a grant naming an area by its name.

// Area is an area of a loaded Code, built by Code.Area: a named selection of packages and the
// surfaces it offers. It is a value, as every step of ssca is: the surfaces it holds are copies,
// which nothing done after changes. Its zero value is no area: a rule given one fails as an
// invalid argument.
type Area struct {
	name     string
	pkgs     chain[model.Package]
	surfaces []AreaSurface
	built    bool
}

// AreaSurface is a named part of an area, built by Surface: the declarations its selections
// hold, and the areas that may use them. It is a value: For, Public and ImplementedBy return a new
// surface and leave the receiver as it was, so that one surface given to two areas is a copy in
// each. Its zero value is no surface: an area given one fails the rule as an invalid argument.
type AreaSurface struct {
	name          string
	selections    []Selection
	grants        []string // the names For gave, in order
	public        int      // how often Public() was written
	forCalls      int      // how often For(...) was written
	emptyFor      int      // how often For() was written with no name
	implementedBy []string // the names ImplementedBy gave, in order
	built         bool
}

// Selection is what a surface holds: a selection of packages (every exported declaration of
// their non-test files, the exported fields and methods of their exported types included), of
// types (each type with its exported fields and methods, an interface's own methods among them)
// or of functions (each function or method), and the vars and consts SurfaceNames names. It is
// sealed: Packages, Types, Funcs and SurfaceNames are its only variants.
//
//sumtype:decl
type Selection interface{ surfacePart() surfacePart }

// area is an area of a rule, read: its name, its packages and its surfaces.
type area struct {
	name     string
	pkgs     chain[model.Package]
	surfaces []*surface
}

// surface is a surface of an area of a rule, read: the names its grants and ImplementedBy give,
// and the areas of the rule they name.
type surface struct {
	area             *area
	name             string
	selections       []Selection
	grantNames       []string
	grants           []*area
	public           int
	forCalls         int
	emptyFor         int
	implementedNames []string
	implementedBy    []*area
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

// Area builds an area: the packages pkgs holds, under name, with the surfaces given, each a copy.
// A name must be given, and unique among the areas of a rule; pkgs must be a selection of this
// Code that holds a package, without AllowEmpty, an argument of its At or Inside that matches
// nothing failing the rule; each surface must be one Surface built, its name unique in the area.
func (c Code) Area(name string, pkgs Packages, surfaces ...AreaSurface) Area {
	return Area{name: name, pkgs: pkgs.c, surfaces: slices.Clone(surfaces), built: true}
}

// Surface builds a surface named name, holding what the selections hold; each must be a selection
// of its area's load that holds something, without AllowEmpty, and hold declarations of the
// area's packages alone, and one must be given. A surface must state who may use it, with For or
// Public, but never both.
func Surface(name string, selections ...Selection) AreaSurface {
	return AreaSurface{name: name, selections: slices.Clone(selections), built: true}
}

// For returns the surface granted to the areas named, besides those it is granted to, and with
// them to every area nested in them: a reference from a package of one of them may use what the
// surface holds. Each name must be the name of an area given to the rule; For with no name is an
// invalid argument.
func (s AreaSurface) For(names ...string) AreaSurface {
	s.forCalls++
	s.grants = append(slices.Clone(s.grants), names...)
	if len(names) == 0 {
		s.emptyFor++
	}
	return s
}

// Public returns the surface granted to every area of the rule, and so to every package of the
// module, each of which lies in one.
func (s AreaSurface) Public() AreaSurface {
	s.public++
	return s
}

// ImplementedBy returns the surface that requires each interface it holds to have at least one
// type in the area named implementing it, by value or through its pointer, a method with a
// pointer receiver counting: a type of the area's non-test files that is no interface. The name
// must be the name of an area given to the rule, and the surface must hold interfaces alone, their
// methods aside; a surface holding anything else is an invalid argument for it. Written again, it
// requires each area it names.
func (s AreaSurface) ImplementedBy(name string) AreaSurface {
	s.implementedBy = append(slices.Clone(s.implementedBy), name)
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
// it. Every package of the module must lie in an area: a package in none is reported, at its
// first file, and its references are not judged, since no grant can name it. Areas are refused as
// invalid arguments when none is given, when one is the zero Area, of another load, unnamed, named
// twice or holding no package, when two hold the same packages or overlap without one holding the
// other, and when a surface of one holds a declaration of an area nested in it that no surface of
// that area holds.
func (c Code) Areas(areas ...Area) Areas {
	names := make([]string, len(areas))
	for i, a := range areas {
		names[i] = areaName(a)
	}
	return Areas{code: c, areas: slices.Clone(areas), text: call("Areas", names...)}
}

// Areas is the rule over areas that Code.Areas starts.
type Areas struct {
	code   Code
	areas  []Area
	cycles []allowedCycle
	text   string
}

// Check reports through t every invalid argument of the areas, their surfaces and their grants;
// else every argument of an area's or a surface's At or Inside that matched nothing; else every
// package in no area, at its first file, and every reference that crosses into an area off the
// surfaces open to it, at the reference.
func (r Areas) Check(t testing.TB) {
	t.Helper()
	c := start(r.code, r.text, func(pkgs []model.Package) []model.Package { return pkgs })
	all := map[string]bool{}
	for _, pkg := range c.units() {
		all[pkg.Path()] = true
	}
	m := r.model(c.load, all)
	m.position = func(pos token.Pos) string {
		at := c.load.fset.PositionFor(pos, false)
		return fmt.Sprintf("%s:%d:%d", c.relative(at.Filename), at.Line, at.Column)
	}
	c.problems = append(c.problems, m.problems...)
	c.unmatched = append(c.unmatched, m.unmatched...)
	if len(m.problems) == 0 {
		c = c.add("Check()", condition[model.Package]{name: "Areas", judge: m.judgeUnassigned})
		c = c.add("Check()", condition[model.Package]{name: "Areas", judge: m.judgeReferences})
		c = c.add("Check()", condition[model.Package]{name: "Areas", judge: m.judgeClosed})
		c = c.add("Check()", condition[model.Package]{name: "ImplementedBy", judge: m.judgeImplemented})
		c = c.add("Check()", condition[model.Package]{name: "Areas", judge: m.judgeCycles})
	}
	c.text = r.text
	c.check(t)
}

// areaModel is a rule's areas, read: what is wrong with them, and, when nothing is, the tree
// they form and what each surface holds.
type areaModel struct {
	problems  []string
	unmatched []string
	areas     []*area
	packages  map[*area]map[string]bool      // the packages each area holds, in any configuration
	chains    map[string][]*area             // the areas that hold a package, outermost first
	held      map[*surface]map[string]string // the declarations each surface holds, by key, with their package
	heldPkgs  map[*surface]map[string]bool
	decls     map[*surface][][]surfaceDecl // the declarations each surface holds, by configuration
	byName    map[string]*area
	cycles    []cycle
	edges     map[edge]token.Pos // the edges between sibling areas, at the first reference of each
	position  func(token.Pos) string
}

// model reads the areas of the rule, which judges the load load, whose packages all holds.
func (r Areas) model(load loadID, all map[string]bool) areaModel {
	m := areaModel{
		packages: map[*area]map[string]bool{}, chains: map[string][]*area{},
		held: map[*surface]map[string]string{}, heldPkgs: map[*surface]map[string]bool{},
		decls: map[*surface][][]surfaceDecl{}, byName: map[string]*area{}, edges: map[edge]token.Pos{},
	}
	if len(r.areas) == 0 {
		m.problems = append(m.problems, "no area, and a rule over no area proves nothing")
		return m
	}
	names := map[string]bool{}
	surfaces := map[*area][]AreaSurface{}
	for i, a := range r.areas {
		if !a.built {
			m.problems = append(m.problems, fmt.Sprintf("area %d is the zero Area, which Code.Area did not declare", i+1))
			continue
		}
		read := &area{name: a.name, pkgs: a.pkgs}
		m.areas = append(m.areas, read)
		m.byName[a.name] = read
		surfaces[read] = a.surfaces
		m.readArea(read, load, names)
	}
	if len(m.problems) > 0 {
		return m
	}
	m.readTree()
	for _, a := range m.areas {
		m.readSurfaces(a, surfaces[a], load)
	}
	for _, a := range m.areas {
		for _, s := range a.surfaces {
			label := fmt.Sprintf("surface %s of area %s: ", s.name, a.name)
			m.problems = append(m.problems, prefixed(label, m.implementedProblems(s))...)
			m.problems = append(m.problems, prefixed(label, m.internalProblems(s, all))...)
		}
	}
	m.problems = append(m.problems, m.cycleProblems(r.cycles)...)
	if len(m.problems) == 0 {
		m.readNested()
	}
	return m
}

// readSurfaces reads the surfaces of area a as the rule's area holds them, built: each one a
// copy of its own, its grants and ImplementedBy resolved by name among the rule's areas.
func (m *areaModel) readSurfaces(a *area, built []AreaSurface, load loadID) {
	names := map[string]bool{}
	for i, b := range built {
		if !b.built {
			m.problems = append(m.problems, fmt.Sprintf("surface %d of area %s is the zero AreaSurface, which Surface did not build", i+1, a.name))
			continue
		}
		s := &surface{
			area: a, name: b.name, selections: slices.Clone(b.selections), grantNames: slices.Clone(b.grants),
			grants: m.resolved(b.grants), public: b.public, forCalls: b.forCalls, emptyFor: b.emptyFor,
			implementedNames: slices.Clone(b.implementedBy), implementedBy: m.resolved(b.implementedBy),
		}
		a.surfaces = append(a.surfaces, s)
		m.readSurface(s, load, names)
	}
}

// resolved returns the areas of the rule the names name, a name no area has left out.
func (m *areaModel) resolved(names []string) []*area {
	var out []*area
	for _, name := range names {
		if a, ok := m.byName[name]; ok {
			out = append(out, a)
		}
	}
	return out
}

// unknown is what is wrong with the names a grant or ImplementedBy gives, written as call: each
// name that no area of the rule has.
func (m *areaModel) unknown(call string, names []string) []string {
	var problems []string
	for _, name := range names {
		if _, ok := m.byName[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s names %s, and no area given to the rule is named %s", call, name, name))
		}
	}
	return problems
}

// readArea reads one area: its name and its packages.
func (m *areaModel) readArea(a *area, load loadID, names map[string]bool) {
	label := "area " + a.name
	switch {
	case a.name == "":
		m.problems = append(m.problems, "an area of "+a.pkgs.text+" has no name, and an area is named")
		label = "the area of " + a.pkgs.text
	case names[a.name]:
		m.problems = append(m.problems, fmt.Sprintf("two areas are named %s, and an area's name is unique", a.name))
	}
	names[a.name] = true
	m.problems = append(m.problems, prefixed(label+": ", a.pkgs.problems)...)
	m.unmatched = append(m.unmatched, prefixed(label+": ", a.pkgs.unmatched)...)
	switch {
	case a.pkgs.load != load:
		m.problems = append(m.problems, label+": "+a.pkgs.text+" comes from another load than the rule's")
	case a.pkgs.allowEmpty:
		m.problems = append(m.problems, label+": AllowEmpty(): written on the packages of an area, which must hold one")
	case len(a.pkgs.unmatched) == 0 && len(a.pkgs.units()) == 0:
		m.problems = append(m.problems, label+": "+a.pkgs.text+" holds no package, and an area of no package proves nothing")
	}
	set := map[string]bool{}
	for _, pkg := range a.pkgs.units() {
		set[pkg.Path()] = true
	}
	m.packages[a] = set
}

// readTree refuses two areas of the same packages and two that overlap without nesting, and
// records for each package the areas that hold it, outermost first.
func (m *areaModel) readTree() {
	for i, a := range m.areas {
		for _, b := range m.areas[i+1:] {
			m.problems = append(m.problems, overlap(a, b, m.packages[a], m.packages[b])...)
		}
	}
	for _, a := range m.areas {
		for pkg := range m.packages[a] {
			m.chains[pkg] = append(m.chains[pkg], a)
		}
	}
	for pkg, chain := range m.chains {
		slices.SortFunc(chain, func(a, b *area) int { return len(m.packages[b]) - len(m.packages[a]) })
		m.chains[pkg] = chain
	}
}

// overlap is what is wrong with two areas of packages pa and pb: the same packages, or some in
// common while neither holds the other's.
func overlap(a, b *area, pa, pb map[string]bool) []string {
	var shared []string
	for pkg := range pa {
		if pb[pkg] {
			shared = append(shared, pkg)
		}
	}
	if len(shared) == 0 {
		return nil
	}
	slices.Sort(shared)
	switch {
	case len(shared) == len(pa) && len(shared) == len(pb):
		return []string{fmt.Sprintf("areas %s and %s hold the same packages, and neither nests in the other", a.name, b.name)}
	case len(shared) == len(pa) || len(shared) == len(pb):
		return nil
	default:
		return []string{fmt.Sprintf("areas %s and %s overlap: both hold %s, and neither holds every package of the other",
			a.name, b.name, strings.Join(shared, ", "))}
	}
}

// readSurface reads one surface: its name, its grants and what its selections hold; names holds
// the names of the surfaces of its area read before it.
func (m *areaModel) readSurface(s *surface, load loadID, names map[string]bool) {
	a := s.area
	label := fmt.Sprintf("surface %s of area %s", s.name, a.name)
	switch {
	case s.name == "":
		m.problems = append(m.problems, "a surface of area "+a.name+" has no name, and a surface is named")
		label = "a surface of area " + a.name
	case names[s.name]:
		m.problems = append(m.problems, fmt.Sprintf("area %s has two surfaces named %s, and a surface's name is unique in its area", a.name, s.name))
	}
	names[s.name] = true
	m.problems = append(m.problems, prefixed(label+": ", m.grantProblems(s))...)
	if len(s.selections) == 0 {
		m.problems = append(m.problems, label+": no selection, and a surface of nothing offers nothing")
	}
	held, heldPkgs := map[string]string{}, map[string]bool{}
	m.decls[s] = make([][]surfaceDecl, len(a.pkgs.groups))
	for _, sel := range s.selections {
		if sel == nil {
			m.problems = append(m.problems, label+": a nil Selection")
			continue
		}
		problems, unmatched := m.readPart(a, sel.surfacePart(), load, held, heldPkgs, m.decls[s])
		m.problems = append(m.problems, prefixed(label+": ", problems)...)
		m.unmatched = append(m.unmatched, prefixed(label+": ", unmatched)...)
	}
	m.held[s], m.heldPkgs[s] = held, heldPkgs
}

// grantProblems is what is wrong with a surface's grants: none, both kinds, For with no name, a
// name no area of the rule has, and Public written twice.
func (m *areaModel) grantProblems(s *surface) []string {
	var problems []string
	switch {
	case s.forCalls == 0 && s.public == 0:
		problems = append(problems, "neither For(...) nor Public(), and every surface states who may use it")
	case s.forCalls > 0 && s.public > 0:
		problems = append(problems, "both For(...) and Public(), and a surface is granted to some areas or to every one")
	case s.public > 1:
		problems = append(problems, "Public() written twice")
	}
	if s.emptyFor > 0 {
		problems = append(problems, "For() names no area")
	}
	return append(problems, m.unknown("For(...)", s.grantNames)...)
}

// readPart reads one selection of a surface of area a into the declarations held, and the
// packages a Packages selection holds into heldPkgs; it returns what is wrong with it and what of
// it matched nothing.
func (m *areaModel) readPart(a *area, part surfacePart, load loadID, held map[string]string, heldPkgs map[string]bool,
	decls [][]surfaceDecl,
) (problems, unmatched []string) {
	if !part.ofLoad {
		return m.readNames(a, part, held, decls), nil
	}
	problems = prefixed(part.text+": ", part.problems)
	unmatched = part.unmatched
	count := 0
	for _, g := range part.groups {
		count += len(g)
	}
	for _, g := range part.packages {
		count += len(g)
	}
	if part.load != load {
		return append(problems, part.text+" comes from another load than the rule's"), unmatched
	}
	switch {
	case part.allowEmpty:
		problems = append(problems, part.text+": AllowEmpty(): written on a selection of a surface, which must hold something")
	case len(part.unmatched) == 0 && count == 0:
		problems = append(problems, part.text+" holds nothing, and a surface of nothing offers nothing")
	}
	outside := map[string]bool{}
	for i, g := range part.groups {
		if i < len(decls) {
			decls[i] = append(decls[i], g...)
		}
		for _, d := range g {
			if !m.packages[a][d.pkg] && !outside[d.key] {
				outside[d.key] = true
				problems = append(problems, fmt.Sprintf("%s holds %s, which lies outside the area", part.text, d.key))
			}
			held[d.key] = d.pkg
		}
	}
	for _, g := range part.packages {
		for _, pkg := range g {
			heldPkgs[pkg] = true
		}
	}
	return problems, unmatched
}

// readNames resolves the names of SurfaceNames against the area's packages, in every
// configuration, into the declarations the surface holds, and returns what is wrong with them.
func (m *areaModel) readNames(a *area, part surfacePart, held map[string]string, decls [][]surfaceDecl) []string {
	if len(part.names) == 0 {
		return []string{part.text + ": no name"}
	}
	var problems []string
	for _, name := range part.names {
		path, ident, found := cutLastDot(name)
		switch {
		case !found || !validPath(path) || !token.IsIdentifier(ident):
			problems = append(problems, fmt.Sprintf("%s: invalid name %q: a var or const is named by its package's path and its name", part.text, name))
		case !m.packages[a][path]:
			problems = append(problems, fmt.Sprintf("%s: %s lies outside the area", part.text, name))
		default:
			if problem := m.resolveName(a, path, ident, name, decls); problem != "" {
				problems = append(problems, fmt.Sprintf("%s: %s %s", part.text, name, problem))
			}
			held[name] = path
		}
	}
	return problems
}

// resolveName is what is wrong with a var or const of SurfaceNames, the name ident of package
// path, named key: none of the area's packages declares it, or it is no var or const; "" when it
// is one, recorded in decls for each configuration that declares it.
func (m *areaModel) resolveName(a *area, path, ident, key string, decls [][]surfaceDecl) string {
	problem := "is declared by no package of the area as a var or const"
	for i, g := range a.pkgs.groups {
		for _, pkg := range g.units {
			if pkg.Path() != path {
				continue
			}
			for _, file := range nonTestFiles(pkg) {
				obj := file.Info().Defs[findIdent(file.Syntax(), ident)]
				switch obj.(type) {
				case *types.Var, *types.Const:
					decls[i] = append(decls[i], surfaceDecl{key: key, pkg: path, obj: obj})
					problem = ""
				case *types.Func:
					return "is a function, which Funcs selects"
				case *types.TypeName:
					return "is a type, which Types selects"
				}
			}
		}
	}
	return problem
}

// findIdent returns the identifier a file declares at package level under name; nil when it
// declares none.
func findIdent(file *ast.File, name string) *ast.Ident {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == name {
				return d.Name
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if id.Name == name {
							return id
						}
					}
				case *ast.TypeSpec:
					if s.Name.Name == name {
						return s.Name
					}
				}
			}
		}
	}
	return nil
}

// readNested refuses a surface of an area that holds a declaration of an area nested in it, which
// no surface of that nested area, and of each area between, holds: a reference entering both
// needs a surface of each.
func (m *areaModel) readNested() {
	for _, a := range m.areas {
		for _, s := range a.surfaces {
			for _, key := range sortedKeys(m.held[s]) {
				for _, inner := range m.innerAreas(a, m.held[s][key]) {
					if !slices.ContainsFunc(inner.surfaces, func(o *surface) bool { _, ok := m.held[o][key]; return ok }) {
						m.problems = append(m.problems, fmt.Sprintf(
							"surface %s of area %s holds %s, which no surface of area %s, nested in it, holds", s.name, a.name, key, inner.name))
					}
				}
			}
		}
	}
}

// innerAreas are the areas nested in a that hold the package pkg, outermost first.
func (m *areaModel) innerAreas(a *area, pkg string) []*area {
	chain := m.chains[pkg]
	i := slices.Index(chain, a)
	if i < 0 {
		return nil
	}
	return chain[i+1:]
}

// sortedKeys returns the keys of a map, sorted.
func sortedKeys[V any](set map[string]V) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// prefixed returns each text with prefix before it.
func prefixed(prefix string, texts []string) []string {
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = prefix + text
	}
	return out
}
