package rules

import (
	"fmt"
	"go/token"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
)

// WithBeInside adds BeInside: each unit that lies outside the packages the paths name, as Inside
// reads them; located returns a unit's label, the import path of its package and its position.
// Each path that matches no package of the module, of any configuration, is unmatched; no path, a
// malformed one and a pattern ending in /... are invalid arguments.
func WithBeInside[U any](c chain.Chain[U], paths []string, located func(U) (label, path string, pos token.Pos)) chain.Chain[U] {
	text := chain.Call("BeInside", chain.Quoted(paths)...)
	if len(paths) == 0 {
		return c.Invalid(text, "no path")
	}
	var problems []string
	for _, path := range paths {
		if prefix, isPattern := strings.CutSuffix(path, "/..."); isPattern && chain.IsPath(prefix) {
			problems = append(problems, fmt.Sprintf(
				"%q is a pattern, and BeInside takes a path, which it reads as Inside does: %q holds %s and every package below it",
				path, prefix, prefix))
			continue
		}
		if !chain.IsPath(path) {
			problems = append(problems, fmt.Sprintf("invalid path %q", path))
		}
	}
	if len(problems) > 0 {
		return c.Invalid(text, problems...)
	}
	for _, path := range paths {
		found := false
		for _, g := range c.Groups {
			for _, pkg := range g.Module.Packages() {
				found = found || isInside(pkg.Path(), path)
			}
		}
		if !found {
			c.Unmatched = append(c.Unmatched, text+": path "+strconv.Quote(path)+" matches no package of the module")
		}
	}
	return c.With(text, "BeInside", func(units []U) []chain.Finding {
		var found []chain.Finding
		for _, unit := range units {
			label, pkg, pos := located(unit)
			inside := false
			for _, path := range paths {
				inside = inside || isInside(pkg, path)
			}
			if !inside {
				found = append(found, chain.Finding{Pos: pos, Detail: fmt.Sprintf("%s: declared in %s, outside %s", label, pkg, strings.Join(paths, ", "))})
			}
		}
		return found
	})
}

// isInside reports whether the import path pkg is path or lies below it, element by element.
func isInside(pkg, path string) bool { return pkg == path || strings.HasPrefix(pkg, path+"/") }
