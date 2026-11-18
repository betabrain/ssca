package ssca

import (
	"fmt"
	"go/types"
	"slices"
	"strings"

	"10kpm/ssca/internal/model"
)

// The checks of a surface beyond the references: it is closed, the interfaces it holds are
// implemented by the areas ImplementedBy names, and its packages are importable by its users.

// judgeClosed reports, for each configuration, each declaration a surface holds whose signature
// or type reaches a type of the surface's area that neither the surface nor a surface open to
// every user of it holds, at the declaration.
func (m *areaModel) judgeClosed(groups []group[model.Package]) []finding {
	var found []finding
	for i := range groups {
		for _, a := range m.areas {
			for _, s := range a.surfaces {
				for _, d := range m.decls[s][i] {
					for _, key := range reachedBy(d.obj) {
						path, _, _ := cutLastDot(key)
						if !m.packages[a][path] || m.closes(s, key) {
							continue
						}
						found = append(found, finding{d.obj.Pos(), fmt.Sprintf(
							"surface %s of area %s is not closed: %s reaches %s, which no surface open to its users holds",
							s.name, a.name, d.key, key)})
					}
				}
			}
		}
	}
	return found
}

// closes reports whether the type key is held by the surface s or by a surface open to every user
// of s: a public one, or, for a surface granted to areas, one granted to each of them or to an
// area that holds it.
func (m *areaModel) closes(s *surface, key string) bool {
	if _, ok := m.held[s][key]; ok {
		return true
	}
	for _, a := range m.areas {
		for _, o := range a.surfaces {
			if _, ok := m.held[o][key]; ok && m.openToUsers(o, s) {
				return true
			}
		}
	}
	return false
}

// openToUsers reports whether the surface o is open to every user of the surface s.
func (m *areaModel) openToUsers(o, s *surface) bool {
	if o.public > 0 {
		return true
	}
	if s.public > 0 {
		return false
	}
	for _, g := range s.grants {
		if g != nil && !slices.ContainsFunc(o.grants, func(h *area) bool { return h != nil && m.holdsArea(h, g) }) {
			return false
		}
	}
	return true
}

// holdsArea reports whether the area outer holds every package of inner: inner is outer or nested
// in it.
func (m *areaModel) holdsArea(outer, inner *area) bool {
	for pkg := range m.packages[inner] {
		if !m.packages[outer][pkg] {
			return false
		}
	}
	return true
}

// reachedBy names the defined types a declaration shows its users, each by its package's path and
// its name: through a function's or method's signature, its receiver and its type parameters'
// constraints included, the type of a var, const or field, and what a type is defined as, its
// type parameters' constraints and the types its interface embeds. A type's fields and methods
// are declarations of their own, which every selection that holds the type holds with it.
func reachedBy(obj types.Object) []string {
	r := reached{seen: map[string]bool{}}
	switch o := obj.(type) {
	case *types.Func:
		sig := o.Signature()
		if recv := sig.Recv(); recv != nil {
			r.visit(recv.Type())
		}
		r.visit(sig)
	case *types.TypeName:
		named, ok := o.Type().(*types.Named)
		if !ok || o.IsAlias() {
			r.visit(o.Type())
			break
		}
		r.typeParams(named.TypeParams())
		switch under := named.Underlying().(type) {
		case *types.Struct:
		case *types.Interface:
			for i := range under.NumEmbeddeds() {
				r.visit(under.EmbeddedType(i))
			}
		default:
			r.visit(under)
		}
	default:
		r.visit(obj.Type())
	}
	return r.keys
}

// reached collects the defined types a declaration shows, once each, in the order found.
type reached struct {
	seen map[string]bool
	keys []string
}

func (r *reached) add(obj *types.TypeName) {
	key := packageLevelName(obj)
	if key != "" && !r.seen[key] {
		r.seen[key] = true
		r.keys = append(r.keys, key)
	}
}

// visit walks a type down to the defined types in it, and through their type arguments.
func (r *reached) visit(t types.Type) {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		r.add(t.Origin().Obj())
		for arg := range t.TypeArgs().Types() {
			r.visit(arg)
		}
	case *types.Pointer:
		r.visit(t.Elem())
	case *types.Slice:
		r.visit(t.Elem())
	case *types.Array:
		r.visit(t.Elem())
	case *types.Chan:
		r.visit(t.Elem())
	case *types.Map:
		r.visit(t.Key())
		r.visit(t.Elem())
	case *types.Signature:
		r.typeParams(t.TypeParams())
		r.visit(t.Params())
		r.visit(t.Results())
	case *types.Tuple:
		if t == nil {
			return
		}
		for v := range t.Variables() {
			r.visit(v.Type())
		}
	case *types.Struct:
		for field := range t.Fields() {
			if field.Exported() {
				r.visit(field.Type())
			}
		}
	case *types.Interface:
		for method := range t.ExplicitMethods() {
			if method.Exported() {
				r.visit(method.Type())
			}
		}
		for i := range t.NumEmbeddeds() {
			r.visit(t.EmbeddedType(i))
		}
	case *types.Union:
		for term := range t.Terms() {
			r.visit(term.Type())
		}
	}
}

// typeParams walks the constraints of type parameters, which a user must satisfy.
func (r *reached) typeParams(params *types.TypeParamList) {
	for param := range params.TypeParams() {
		r.visit(param.Constraint())
	}
}

// implementedProblems is what is wrong with the ImplementedBy of a surface: an area that is the
// zero Area or no area of the rule, and a declaration it holds that is neither an interface type
// nor a method an interface declares, the first one named.
func (m *areaModel) implementedProblems(s *surface, inRule map[*area]bool) []string {
	if len(s.implementedBy) == 0 {
		return nil
	}
	var problems []string
	for _, a := range s.implementedBy {
		switch {
		case a == nil:
			problems = append(problems, "ImplementedBy(...) names the zero Area, which Code.Area did not declare")
		case !inRule[a]:
			problems = append(problems, "ImplementedBy(...) names area "+a.name+", which is no area of the rule")
		}
	}
	for _, group := range m.decls[s] {
		for _, d := range group {
			if !isInterfacePart(d.obj) {
				return append(problems, fmt.Sprintf("ImplementedBy(...): the surface holds %s, which is no interface, "+
					"and an area implements a surface of interfaces", d.key))
			}
		}
	}
	return problems
}

// isInterfacePart reports whether obj is an interface type or a method an interface declares.
func isInterfacePart(obj types.Object) bool {
	switch o := obj.(type) {
	case *types.TypeName:
		return types.IsInterface(o.Type())
	case *types.Func:
		recv := o.Signature().Recv()
		return recv != nil && types.IsInterface(recv.Type())
	default:
		return false
	}
}

// judgeImplemented reports, for each configuration, each interface of a surface that no type of
// an area its ImplementedBy names implements, by value or through its pointer, at the interface:
// the types the area's non-test files declare that are no interfaces.
func (m *areaModel) judgeImplemented(groups []group[model.Package]) []finding {
	var found []finding
	for i := range groups {
		for _, a := range m.areas {
			for _, s := range a.surfaces {
				for _, d := range m.decls[s][i] {
					iface, ok := d.obj.(*types.TypeName)
					if !ok {
						continue
					}
					m := newImplementer(namedType{obj: iface, name: d.key})
					for _, by := range s.implementedBy {
						if !implementedIn(m, by, i) {
							found = append(found, finding{iface.Pos(), fmt.Sprintf(
								"interface %s of surface %s of area %s: no type of area %s implements it", d.key, s.name, a.name, by.name)})
						}
					}
				}
			}
		}
	}
	return found
}

// implementedIn reports whether a type of the area's non-test files, in configuration i, that is
// no interface implements the interface of m.
func implementedIn(m implementer, a *area, i int) bool {
	if i >= len(a.pkgs.groups) {
		return false
	}
	for _, u := range typesOf(filesOf(a.pkgs.groups[i].units)) {
		if !u.file.IsTest() && !isInterface(u) && m.implements(u) {
			return true
		}
	}
	return false
}

// internalProblems refuses each package of a surface that lies under an internal directory some
// user of the surface cannot import, by Go's rule: a package of a granted area, or, for a public
// surface, a package of the module outside the surface's area. all holds every package of the
// module.
func (m *areaModel) internalProblems(s *surface, all map[string]bool) []string {
	users := map[string]bool{}
	for pkg := range all {
		if s.public > 0 && !m.packages[s.area][pkg] {
			users[pkg] = true
		}
	}
	for _, g := range s.grants {
		if g != nil {
			for pkg := range m.packages[g] {
				users[pkg] = true
			}
		}
	}
	var problems []string
	for _, pkg := range sortedKeys(m.surfacePackages(s)) {
		parent, under := internalParent(pkg)
		if !under {
			continue
		}
		for _, user := range sortedKeys(users) {
			if user != parent && !strings.HasPrefix(user, parent+"/") {
				problems = append(problems, fmt.Sprintf(
					"package %s lies under %s/internal, which %s, a package of its users, cannot import", pkg, parent, user))
				break
			}
		}
	}
	return problems
}

// surfacePackages are the packages a surface holds declarations of or, by a Packages selection,
// holds.
func (m *areaModel) surfacePackages(s *surface) map[string]bool {
	pkgs := map[string]bool{}
	for pkg := range m.heldPkgs[s] {
		pkgs[pkg] = true
	}
	for _, pkg := range m.held[s] {
		pkgs[pkg] = true
	}
	return pkgs
}

// internalParent returns the directory whose tree may import the package path by Go's rule, the
// parent of its last element named internal, and whether it has one; a path that starts with
// internal has none to bound it.
func internalParent(path string) (string, bool) {
	elems := strings.Split(path, "/")
	for i := len(elems) - 1; i > 0; i-- {
		if elems[i] == "internal" {
			return strings.Join(elems[:i], "/"), true
		}
	}
	return "", false
}
