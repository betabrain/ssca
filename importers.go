package ssca

import (
	"fmt"
	"slices"
	"strconv"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// The conditions on who imports the selected packages: the reverse of NotImport and OnlyImport,
// judged from the importers' side. An importer is a package of the load, by its non-test files,
// so that a test may import what its package may not; an import from another module is not seen.

// withImportedBy adds NotBeImportedBy (only false) or OnlyBeImportedBy (only true): each import of
// a selected package by a non-test file of a package that importers holds, or, for only, does not
// hold, configuration by configuration. What importers failed on goes with the rule; an
// AllowEmpty on it, a selection of another load and, unless it failed on an argument that matched
// nothing, one that holds no package are invalid arguments.
func withImportedBy(c chain[model.Package], name string, importers chain[model.Package], only bool) chain[model.Package] {
	text := name + "(" + importers.text + ")"
	c.problems = slices.Concat(c.problems, importers.problems)
	c.unmatched = slices.Concat(c.unmatched, importers.unmatched)
	var problems []string
	if importers.allowEmpty {
		problems = append(problems, "AllowEmpty(): written on the argument of "+name+emptyOnlyAtTheEnd)
	}
	switch {
	case importers.load != c.load:
		problems = append(problems, c.selection+" and "+importers.text+" come from two loads, and "+name+
			" judges the importers of one load")
	case len(importers.unmatched) == 0 && len(importers.units()) == 0:
		problems = append(problems, importers.text+" holds no package, and a rule over no importer proves nothing")
	}
	if len(problems) > 0 {
		return c.invalid(text, problems...)
	}
	verdict := "forbidden"
	if only {
		verdict = "not allowed"
	}
	return c.add(text, condition[model.Package]{name: name, judge: func(groups []group[model.Package]) []finding {
		var found []finding
		for i, g := range groups {
			var held []model.Package
			if i < len(importers.groups) {
				held = importers.groups[i].units
			}
			found = append(found, importsOfSelected(g, keys(held, packageKey), only, verdict)...)
		}
		return found
	}})
}

// importsOfSelected finds each import of a package of g by a non-test file of a package of g's
// module that held holds, or, for only, does not hold.
func importsOfSelected(g group[model.Package], held map[string]bool, only bool, verdict string) []finding {
	selected := keys(g.units, packageKey)
	var found []finding
	for _, importer := range g.module.Packages() {
		if held[importer.Path()] == only {
			continue
		}
		for _, file := range nonTestFiles(importer) {
			for _, spec := range file.Syntax().Imports {
				if path, err := strconv.Unquote(spec.Path.Value); err == nil && selected[path] {
					found = append(found, finding{spec.Pos(), fmt.Sprintf("imports %q, which is %s", path, verdict)})
				}
			}
		}
	}
	return found
}
