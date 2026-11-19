package arch

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// Areas and their surfaces (spec ADR-0016), read: the areas Code.Area builds and the surfaces
// Surface builds, as values, and the rule Code.Areas starts over them, which reads them into the
// tree they form and judges the module's references against it.

// Area is an area as Code.Area builds it: a named selection of packages and the surfaces it
// offers. Its zero value is no area: a rule given one fails as an invalid argument.
type Area struct {
	name     string
	pkgs     chain.Chain[model.Package]
	surfaces []Surface
	built    bool
}

// NewArea builds an area of the packages pkgs holds, under name, with the surfaces given,
// each read by surface.
func NewArea[S any](name string, pkgs chain.Chain[model.Package], surfaces []S, surface func(S) Surface) Area {
	specs := make([]Surface, 0, len(surfaces))
	for _, s := range surfaces {
		specs = append(specs, surface(s))
	}
	return Area{name: name, pkgs: pkgs, surfaces: specs, built: true}
}

// Surface is a surface as the public package's Surface builds it: the parts its selections hold, and the areas
// that may use them. It is a value: For, Public and ImplementedBy return a new surface. Its zero
// value is no surface: an area given one fails the rule as an invalid argument.
type Surface struct {
	name          string
	parts         []Part
	grants        []string // the names For gave, in order
	public        int      // how often Public() was written
	forCalls      int      // how often For(...) was written
	emptyFor      int      // how often For() was written with no name
	implementedBy []string // the names ImplementedBy gave, in order
	built         bool
}

// area is an area of a rule, read: its name, its packages and its surfaces.
type area struct {
	name     string
	pkgs     chain.Chain[model.Package]
	surfaces []*surface
}

// surface is a surface of an area of a rule, read: the names its grants and ImplementedBy give,
// and the areas of the rule they name.
type surface struct {
	area             *area
	name             string
	parts            []Part
	grantNames       []string
	grants           []*area
	public           int
	forCalls         int
	emptyFor         int
	implementedNames []string
	implementedBy    []*area
}

// Part is a selection of a surface, read: its text as written, and, for a selection of a
// load, its load, what it failed on and the declarations it holds in each configuration; for
// SurfaceNames, the names it lists, which the rule resolves in each configuration.
type Part struct {
	missing    bool // a nil Selection
	text       string
	ofLoad     bool
	load       chain.LoadID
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

// NewSurface builds a surface named name, holding the parts of the selections, each read by
// part; a nil one is read as missing.
func NewSurface[S any](name string, selections []S, part func(S) Part) Surface {
	parts := make([]Part, 0, len(selections))
	for _, sel := range selections {
		if any(sel) == nil {
			parts = append(parts, Part{missing: true})
			continue
		}
		parts = append(parts, part(sel))
	}
	return Surface{name: name, parts: parts, built: true}
}

// For returns the surface granted to the areas named, besides those it is granted to.
func (s Surface) For(names []string) Surface {
	s.forCalls++
	s.grants = append(slices.Clone(s.grants), names...)
	if len(names) == 0 {
		s.emptyFor++
	}
	return s
}

// Public returns the surface granted to every area of the rule.
func (s Surface) Public() Surface {
	s.public++
	return s
}

// ImplementedBy returns the surface that requires each interface it holds to have a type of the
// area named implementing it.
func (s Surface) ImplementedBy(name string) Surface {
	s.implementedBy = append(slices.Clone(s.implementedBy), name)
	return s
}

// NamesPart is the part of the vars and consts SurfaceNames names.
func NamesPart(names []string) Part {
	return Part{text: chain.Call("SurfaceNames", chain.Quoted(names)...), names: slices.Clone(names)}
}

// PackagesPart is the part a selection of packages holds.
func PackagesPart(c chain.Chain[model.Package]) Part {
	p := partOf(c, model.Package.Path, packageDecls)
	for _, g := range c.Groups {
		var paths []string
		for _, pkg := range g.Units {
			paths = append(paths, pkg.Path())
		}
		p.packages = append(p.packages, paths)
	}
	return p
}

// TypesPart is the part a selection of types holds.
func TypesPart(c chain.Chain[chain.TypeUnit]) Part {
	return partOf(c, func(u chain.TypeUnit) string { return u.Pkg.Path() }, func(u chain.TypeUnit) []surfaceDecl {
		if obj := rules.TypeObject(u); obj != nil {
			return typeDecls(obj)
		}
		return nil
	})
}

// FuncsPart is the part a selection of functions holds.
func FuncsPart(c chain.Chain[chain.FuncUnit]) Part {
	return partOf(c, func(u chain.FuncUnit) string { return u.Pkg.Path() }, func(u chain.FuncUnit) []surfaceDecl {
		if fn, ok := u.Info.Defs[u.Decl.Name].(*types.Func); ok {
			return []surfaceDecl{declOf(fn, rules.UsedName(fn))}
		}
		return nil
	})
}

// partOf reads a selection of a load as a surface's part, by the declarations each unit holds,
// each placed in the package of the unit's directory, path, so that a declaration of an external
// test file lies in the package it tests.
func partOf[U any](c chain.Chain[U], path func(U) string, decls func(U) []surfaceDecl) Part {
	p := Part{
		text: c.Text, ofLoad: true, load: c.Load, problems: slices.Clone(c.Problems),
		unmatched: slices.Clone(c.Unmatched), allowEmpty: c.AllowEmpty,
	}
	for _, g := range c.Groups {
		var held []surfaceDecl
		for _, unit := range g.Units {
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
	for _, file := range chain.NonTestFiles(pkg) {
		info := file.Info()
		for _, decl := range file.Syntax().Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if fn, ok := info.Defs[d.Name].(*types.Func); ok && d.Recv == nil && d.Name.IsExported() {
					out = append(out, declOf(fn, rules.UsedName(fn)))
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
					out = append(out, declOf(obj, rules.PackageLevelName(obj)))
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
	out := []surfaceDecl{declOf(obj, rules.PackageLevelName(obj))}
	if obj.IsAlias() {
		return out
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return out
	}
	for method := range named.Methods() {
		if method.Exported() {
			out = append(out, declOf(method, rules.UsedName(method)))
		}
	}
	switch under := named.Underlying().(type) {
	case *types.Struct:
		for field := range under.Fields() {
			if name := rules.FieldName(field); field.Exported() && name != "" {
				out = append(out, declOf(field, name))
			}
		}
	case *types.Interface:
		for method := range under.ExplicitMethods() {
			if method.Exported() {
				out = append(out, declOf(method, rules.UsedName(method)))
			}
		}
	}
	return out
}

// Rule is the rule over areas that Code.Areas starts: the loaded code it judges, its
// areas, the cycles it allows and its text as written.
type Rule struct {
	code   chain.Code
	areas  []Area
	cycles []allowedCycle
	text   string
}

// NewRule starts the rule over the areas, each read by area, judging code.
func NewRule[A any](code chain.Code, areas []A, area func(A) Area) Rule {
	specs := make([]Area, 0, len(areas))
	names := make([]string, 0, len(areas))
	for _, a := range areas {
		spec := area(a)
		specs = append(specs, spec)
		names = append(names, areaName(spec))
	}
	return Rule{code: code, areas: specs, text: chain.Call("Areas", names...)}
}

// Check reports through t every invalid argument of the areas, their surfaces and their grants;
// else every argument of an area's or a surface's At or Inside that matched nothing; else every
// package in no area and every reference that crosses into an area off the surfaces open to it.
func (r Rule) Check(t testing.TB) {
	t.Helper()
	c := chain.Packages(r.code)
	c.Text = r.text
	all := map[string]bool{}
	for _, pkg := range c.Units() {
		all[pkg.Path()] = true
	}
	m := r.model(c.Load, all)
	m.position = func(pos token.Pos) string {
		at := c.Load.Fset.PositionFor(pos, false)
		return fmt.Sprintf("%s:%d:%d", c.Relative(at.Filename), at.Line, at.Column)
	}
	c.Problems = append(c.Problems, m.problems...)
	c.Unmatched = append(c.Unmatched, m.unmatched...)
	if len(m.problems) == 0 {
		c = c.Add("Check()", chain.Condition[model.Package]{Name: "Areas", Judge: m.judgeUnassigned})
		c = c.Add("Check()", chain.Condition[model.Package]{Name: "Areas", Judge: m.judgeReferences})
		c = c.Add("Check()", chain.Condition[model.Package]{Name: "Areas", Judge: m.judgeClosed})
		c = c.Add("Check()", chain.Condition[model.Package]{Name: "ImplementedBy", Judge: m.judgeImplemented})
		c = c.Add("Check()", chain.Condition[model.Package]{Name: "Areas", Judge: m.judgeCycles})
	}
	c.Text = r.text
	c.Check(t)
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
func (r Rule) model(load chain.LoadID, all map[string]bool) areaModel {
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
	surfaces := map[*area][]Surface{}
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
func (m *areaModel) readSurfaces(a *area, built []Surface, load chain.LoadID) {
	names := map[string]bool{}
	for i, b := range built {
		if !b.built {
			m.problems = append(m.problems, fmt.Sprintf("surface %d of area %s is the zero AreaSurface, which Surface did not build", i+1, a.name))
			continue
		}
		s := &surface{
			area: a, name: b.name, parts: slices.Clone(b.parts), grantNames: slices.Clone(b.grants),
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
func (m *areaModel) readArea(a *area, load chain.LoadID, names map[string]bool) {
	label := "area " + a.name
	switch {
	case a.name == "":
		m.problems = append(m.problems, "an area of "+a.pkgs.Text+" has no name, and an area is named")
		label = "the area of " + a.pkgs.Text
	case names[a.name]:
		m.problems = append(m.problems, fmt.Sprintf("two areas are named %s, and an area's name is unique", a.name))
	}
	names[a.name] = true
	m.problems = append(m.problems, prefixed(label+": ", a.pkgs.Problems)...)
	m.unmatched = append(m.unmatched, prefixed(label+": ", a.pkgs.Unmatched)...)
	switch {
	case a.pkgs.Load != load:
		m.problems = append(m.problems, label+": "+a.pkgs.Text+" comes from another load than the rule's")
	case a.pkgs.AllowEmpty:
		m.problems = append(m.problems, label+": AllowEmpty(): written on the packages of an area, which must hold one")
	case len(a.pkgs.Unmatched) == 0 && len(a.pkgs.Units()) == 0:
		m.problems = append(m.problems, label+": "+a.pkgs.Text+" holds no package, and an area of no package proves nothing")
	}
	set := map[string]bool{}
	for _, pkg := range a.pkgs.Units() {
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
func (m *areaModel) readSurface(s *surface, load chain.LoadID, names map[string]bool) {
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
	if len(s.parts) == 0 {
		m.problems = append(m.problems, label+": no selection, and a surface of nothing offers nothing")
	}
	held, heldPkgs := map[string]string{}, map[string]bool{}
	m.decls[s] = make([][]surfaceDecl, len(a.pkgs.Groups))
	for _, part := range s.parts {
		if part.missing {
			m.problems = append(m.problems, label+": a nil Selection")
			continue
		}
		problems, unmatched := m.readPart(a, part, load, held, heldPkgs, m.decls[s])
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
func (m *areaModel) readPart(a *area, part Part, load chain.LoadID, held map[string]string, heldPkgs map[string]bool,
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
func (m *areaModel) readNames(a *area, part Part, held map[string]string, decls [][]surfaceDecl) []string {
	if len(part.names) == 0 {
		return []string{part.text + ": no name"}
	}
	var problems []string
	for _, name := range part.names {
		path, ident, found := rules.CutLastDot(name)
		switch {
		case !found || !chain.ValidPath(path) || !token.IsIdentifier(ident):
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
	for i, g := range a.pkgs.Groups {
		for _, pkg := range g.Units {
			if pkg.Path() != path {
				continue
			}
			for _, file := range chain.NonTestFiles(pkg) {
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
