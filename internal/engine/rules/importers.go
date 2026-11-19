package rules

import (
	"fmt"
	"slices"
	"strconv"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// The conditions on who imports the selected packages: the reverse of NotImport and OnlyImport,
// judged from the importers' side. An importer is a package of the load, by its non-test files,
// so that a test may import what its package may not; an import from another module is not seen.

// WithImportedBy adds NotBeImportedBy (only false) or OnlyBeImportedBy (only true): each import of
// a selected package by a non-test file of a package that importers holds, or, for only, does not
// hold, configuration by configuration. What importers failed on goes with the rule; an
// AllowEmpty on it, a selection of another load and, unless it failed on an argument that matched
// nothing, one that holds no package are invalid arguments.
func WithImportedBy(c chain.Chain[model.Package], name string, importers chain.Chain[model.Package], only bool) chain.Chain[model.Package] {
	text := name + "(" + importers.Text + ")"
	c.Problems = slices.Concat(c.Problems, importers.Problems)
	c.Unmatched = slices.Concat(c.Unmatched, importers.Unmatched)
	var problems []string
	if importers.AllowEmpty {
		problems = append(problems, "AllowEmpty(): written on the argument of "+name+chain.EmptyOnlyAtTheEnd)
	}
	switch {
	case importers.Load != c.Load:
		problems = append(problems, c.Selection+" and "+importers.Text+" come from two loads, and "+name+
			" judges the importers of one load")
	case len(importers.Unmatched) == 0 && len(importers.Units()) == 0:
		problems = append(problems, importers.Text+" holds no package, and a rule over no importer proves nothing")
	}
	if len(problems) > 0 {
		return c.Invalid(text, problems...)
	}
	verdict := "forbidden"
	if only {
		verdict = "not allowed"
	}
	return c.Add(text, chain.Condition[model.Package]{Name: name, Judge: func(groups []chain.Group[model.Package]) []chain.Finding {
		var found []chain.Finding
		for i, g := range groups {
			var held []model.Package
			if i < len(importers.Groups) {
				held = importers.Groups[i].Units
			}
			found = append(found, importsOfSelected(g, chain.Keys(held, chain.PackageKey), only, verdict)...)
		}
		return found
	}})
}

// importsOfSelected finds each import of a package of g by a non-test file of a package of g's
// module that held holds, or, for only, does not hold.
func importsOfSelected(g chain.Group[model.Package], held map[string]bool, only bool, verdict string) []chain.Finding {
	selected := chain.Keys(g.Units, chain.PackageKey)
	var found []chain.Finding
	for _, importer := range g.Module.Packages() {
		if held[importer.Path()] == only {
			continue
		}
		for _, file := range chain.NonTestFiles(importer) {
			for _, spec := range file.Syntax().Imports {
				if path, err := strconv.Unquote(spec.Path.Value); err == nil && selected[path] {
					found = append(found, chain.Finding{Pos: spec.Pos(), Detail: fmt.Sprintf("imports %q, which is %s", path, verdict)})
				}
			}
		}
	}
	return found
}
