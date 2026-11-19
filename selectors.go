package ssca

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// The selectors every kind shares: the name selectors, and the package paths of At and Inside.

// withName adds a name selector: method is its name, values its strings, name a unit's name, and
// matches whether a name matches one string. No string, or an empty one, is an invalid argument.
func withName[U any](c chain[U], method string, values []string, name func(U) string,
	matches func(name, value string) bool,
) chain[U] {
	text := call(method, quoted(values)...)
	if problem := nameProblem(values); problem != "" {
		return c.invalid(text, problem)
	}
	return c.narrow(text, func(unit U) bool {
		for _, value := range values {
			if matches(name(unit), value) {
				return true
			}
		}
		return false
	})
}

// withNameMatches adds NameMatches: the units whose name one of the regular expressions matches.
func withNameMatches[U any](c chain[U], exprs []string, name func(U) string) chain[U] {
	text := call("NameMatches", quoted(exprs)...)
	if problem := nameProblem(exprs); problem != "" {
		return c.invalid(text, problem)
	}
	res := make([]*regexp.Regexp, 0, len(exprs))
	for _, expr := range exprs {
		re, err := regexp.Compile(expr)
		if err != nil {
			return c.invalid(text, "invalid regexp: "+err.Error())
		}
		res = append(res, re)
	}
	return c.narrow(text, func(unit U) bool {
		for _, re := range res {
			if re.MatchString(name(unit)) {
				return true
			}
		}
		return false
	})
}

// nameProblem is what is wrong with the strings of a name selector: none, or an empty one.
func nameProblem(values []string) string {
	if len(values) == 0 {
		return "no string"
	}
	for _, value := range values {
		if value == "" {
			return "an empty string"
		}
	}
	return ""
}

// withPaths adds At, below false, or Inside, below true: the packages whose import path is one of
// the paths, or lies below one for Inside. Each path that matches no package of the selection, of
// any configuration, is unmatched. No path, a malformed one and a pattern ending in /... are invalid arguments.
func withPaths(c chain[model.Package], method string, paths []string, below bool) chain[model.Package] {
	text := call(method, quoted(paths)...)
	if len(paths) == 0 {
		return c.invalid(text, "no path")
	}
	var problems []string
	for _, path := range paths {
		if prefix, isPattern := strings.CutSuffix(path, "/..."); isPattern && isPath(prefix) {
			problems = append(problems, fmt.Sprintf(
				"%q is a pattern, and %s takes a path: Inside(%q) keeps %s and every package below it", path, method, prefix, prefix))
			continue
		}
		if !isPath(path) {
			problems = append(problems, fmt.Sprintf("invalid path %q", path))
		}
	}
	if len(problems) > 0 {
		return c.invalid(text, problems...)
	}
	keep := func(pkg model.Package, path string) bool {
		return pkg.Path() == path || below && strings.HasPrefix(pkg.Path(), path+"/")
	}
	unmatched := slices.Clone(c.unmatched)
	for _, path := range paths {
		found := false
		for _, pkg := range c.units() {
			found = found || keep(pkg, path)
		}
		if !found {
			unmatched = append(unmatched, text+": path "+strconv.Quote(path)+" matches no package of the selection")
		}
	}
	c.unmatched = unmatched
	return c.narrow(text, func(pkg model.Package) bool {
		for _, path := range paths {
			if keep(pkg, path) {
				return true
			}
		}
		return false
	})
}

// isPath reports whether path is an import path as an import path pattern's path is one, without
// "...".
func isPath(path string) bool { return validPath(path) && !strings.Contains(path, "...") }
