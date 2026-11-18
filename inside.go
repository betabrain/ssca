package ssca

import (
	"fmt"
	"go/token"
	"strconv"
	"strings"
)

// withBeInside adds BeInside: each unit that lies outside the packages the paths name, as Inside
// reads them; located returns a unit's label, the import path of its package and its position.
// Each path that matches no package of the module, of any configuration, is unmatched; no path, a
// malformed one and a pattern ending in /... are invalid arguments.
func withBeInside[U any](c chain[U], paths []string, located func(U) (label, path string, pos token.Pos)) chain[U] {
	text := call("BeInside", quoted(paths)...)
	if len(paths) == 0 {
		return c.invalid(text, "no path")
	}
	var problems []string
	for _, path := range paths {
		if prefix, isPattern := strings.CutSuffix(path, "/..."); isPattern && isPath(prefix) {
			problems = append(problems, fmt.Sprintf(
				"%q is a pattern, and BeInside takes a path, which it reads as Inside does: %q holds %s and every package below it",
				path, prefix, prefix))
			continue
		}
		if !isPath(path) {
			problems = append(problems, fmt.Sprintf("invalid path %q", path))
		}
	}
	if len(problems) > 0 {
		return c.invalid(text, problems...)
	}
	for _, path := range paths {
		found := false
		for _, g := range c.groups {
			for _, pkg := range g.module.Packages() {
				found = found || isInside(pkg.Path(), path)
			}
		}
		if !found {
			c.unmatched = append(c.unmatched, text+": path "+strconv.Quote(path)+" matches no package of the module")
		}
	}
	return c.with(text, "BeInside", func(units []U) []finding {
		var found []finding
		for _, unit := range units {
			label, pkg, pos := located(unit)
			inside := false
			for _, path := range paths {
				inside = inside || isInside(pkg, path)
			}
			if !inside {
				found = append(found, finding{pos, fmt.Sprintf("%s: declared in %s, outside %s", label, pkg, strings.Join(paths, ", "))})
			}
		}
		return found
	})
}

// isInside reports whether the import path pkg is path or lies below it, element by element.
func isInside(pkg, path string) bool { return pkg == path || strings.HasPrefix(pkg, path+"/") }
