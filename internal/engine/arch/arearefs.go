package arch

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/engine/rules"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// The reference check of an area rule: every package of the module in an area, and every
// reference in the module that crosses into an area, judged against the surfaces of each area it
// enters.

// judgeUnassigned reports each package of each configuration that lies in no area of the rule, at
// its first file: a package of a module's directory, its external test files with it.
func (m *areaModel) judgeUnassigned(groups []chain.Group[model.Package]) []chain.Finding {
	var found []chain.Finding
	for _, g := range groups {
		for _, pkg := range g.Module.Packages() {
			if len(m.chains[pkg.Path()]) == 0 {
				found = append(found, chain.Finding{Pos: chain.PackagePos(pkg), Detail: "package " + pkg.Path() + " is in no area"})
			}
		}
	}
	return found
}

// judgeReferences reports each reference of each configuration that enters an area through no
// surface of it open to the referrer; a package in no area, reported already, is not judged.
func (m *areaModel) judgeReferences(groups []chain.Group[model.Package]) []chain.Finding {
	var found []chain.Finding
	for _, g := range groups {
		for _, pkg := range g.Module.Packages() {
			if len(m.chains[pkg.Path()]) == 0 {
				continue
			}
			for _, file := range pkg.Files() {
				found = append(found, m.fileReferences(pkg.Path(), file)...)
			}
		}
	}
	return found
}

// fileReferences judges the references of one file of the package from.
func (m *areaModel) fileReferences(from string, file model.File) []chain.Finding {
	var found []chain.Finding
	for _, spec := range file.Syntax().Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || spec.Name == nil || spec.Name.Name != "_" {
			continue
		}
		refused := false
		for _, entered := range m.entered(from, path) {
			if detail := m.blankImport(entered, from, path); detail != "" {
				found = append(found, chain.Finding{Pos: spec.Pos(), Detail: detail})
				refused = true
			}
		}
		if !refused {
			m.recordEdge(from, path, spec.Pos())
		}
	}
	info := file.Info()
	owners := map[*types.Var]string{}
	ast.Inspect(file.Syntax(), func(node ast.Node) bool {
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		key, to := referenced(info.Uses[id], owners)
		if key == "" {
			return true
		}
		refused := false
		for _, entered := range m.entered(from, to) {
			if detail := m.reference(entered, from, key); detail != "" {
				found = append(found, chain.Finding{Pos: id.Pos(), Detail: detail})
				refused = true
			}
		}
		if !refused {
			m.recordEdge(from, to, id.Pos())
		}
		return true
	})
	return found
}

// referenced names what a use refers to as a surface holds it, with the import path of the
// package that declares it; "" for a use of nothing a surface can hold: a local, a label, a
// package name, a builtin, a field of an unnamed struct, a declaration of no package.
func referenced(obj types.Object, owners map[*types.Var]string) (key, pkg string) {
	if obj == nil || obj.Pkg() == nil {
		return "", ""
	}
	switch o := obj.(type) {
	case *types.Func:
		key = rules.UsedName(o)
	case *types.Var:
		if !o.IsField() {
			key = rules.PackageLevelName(o)
			break
		}
		owner, known := owners[o]
		if !known {
			owner = rules.FieldName(o)
			owners[o] = owner
		}
		key = owner
	case *types.Const, *types.TypeName:
		key = rules.PackageLevelName(obj)
	}
	return key, obj.Pkg().Path()
}

// entered returns the areas a reference from the package from into the package to enters,
// outermost first: those that hold to and not from.
func (m *areaModel) entered(from, to string) []*area {
	if from == to {
		return nil
	}
	var out []*area
	for _, a := range m.chains[to] {
		if !m.packages[a][from] {
			out = append(out, a)
		}
	}
	return out
}

// open reports whether a surface is open to the package from: it is public, open to every area,
// or granted to an area that holds from, itself or through an area nested in it.
func (m *areaModel) open(s *surface, from string) bool {
	if s.public > 0 {
		return true
	}
	for _, g := range s.grants {
		if g != nil && m.packages[g][from] {
			return true
		}
	}
	return false
}

// reference is what is wrong with a reference from the package from to the declaration key, which
// lies in area a: "" when a surface of a open to from holds it.
func (m *areaModel) reference(a *area, from, key string) string {
	var holding []*surface
	for _, s := range a.surfaces {
		if _, ok := m.held[s][key]; ok {
			if m.open(s, from) {
				return ""
			}
			holding = append(holding, s)
		}
	}
	who := m.referrer(from)
	if len(holding) == 0 {
		return fmt.Sprintf("%s uses %s, which no surface of area %s holds", who, key, a.name)
	}
	return fmt.Sprintf("%s uses %s, which area %s offers %s", who, key, a.name, offers(holding))
}

// blankImport is what is wrong with a blank import by the package from of the package path, which
// lies in area a: "" when a surface of a open to from holds the package by a Packages selection.
func (m *areaModel) blankImport(a *area, from, path string) string {
	var holding []*surface
	for _, s := range a.surfaces {
		if m.heldPkgs[s][path] {
			if m.open(s, from) {
				return ""
			}
			holding = append(holding, s)
		}
	}
	who := m.referrer(from)
	if len(holding) == 0 {
		return fmt.Sprintf("%s imports %q for its side effects, and no surface of area %s holds the package", who, path, a.name)
	}
	return fmt.Sprintf("%s imports %q for its side effects, which area %s offers %s", who, path, a.name, offers(holding))
}

// referrer names the innermost area that holds the package from, which the references of a
// package in no area are not judged for; by the package, should none hold it.
func (m *areaModel) referrer(from string) string {
	chain := m.chains[from]
	if len(chain) == 0 {
		return "package " + from
	}
	return "area " + chain[len(chain)-1].name
}

// offers names the surfaces that hold a declaration and the areas they are granted to: "in
// surface config for cmd and ops", several joined by "; ".
func offers(holding []*surface) string {
	parts := make([]string, len(holding))
	for i, s := range holding {
		var grants []string
		for _, g := range s.grants {
			if g != nil {
				grants = append(grants, g.name)
			}
		}
		parts[i] = "in surface " + s.name + " for " + listed(grants)
	}
	return strings.Join(parts, "; ")
}

// listed joins names as a sentence lists them: "a", "a and b", "a, b and c".
func listed(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
