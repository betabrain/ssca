package chain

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
func withName[U any](c Chain[U], method string, values []string, name func(U) string,
	matches func(name, value string) bool,
) Chain[U] {
	text := Call(method, Quoted(values)...)
	if problem := nameProblem(values); problem != "" {
		return c.Invalid(text, problem)
	}
	return c.Narrow(text, func(unit U) bool {
		for _, value := range values {
			if matches(name(unit), value) {
				return true
			}
		}
		return false
	})
}

// NameStartsWith adds NameStartsWith: the units whose name starts with one of the prefixes.
func NameStartsWith[U any](c Chain[U], prefixes []string, name func(U) string) Chain[U] {
	return withName(c, "NameStartsWith", prefixes, name, strings.HasPrefix)
}

// NameEndsWith adds NameEndsWith: the units whose name ends with one of the suffixes.
func NameEndsWith[U any](c Chain[U], suffixes []string, name func(U) string) Chain[U] {
	return withName(c, "NameEndsWith", suffixes, name, strings.HasSuffix)
}

// NameContains adds NameContains: the units whose name contains one of the strings.
func NameContains[U any](c Chain[U], parts []string, name func(U) string) Chain[U] {
	return withName(c, "NameContains", parts, name, strings.Contains)
}

// WithNameMatches adds NameMatches: the units whose name one of the regular expressions matches.
func WithNameMatches[U any](c Chain[U], exprs []string, name func(U) string) Chain[U] {
	text := Call("NameMatches", Quoted(exprs)...)
	if problem := nameProblem(exprs); problem != "" {
		return c.Invalid(text, problem)
	}
	res := make([]*regexp.Regexp, 0, len(exprs))
	for _, expr := range exprs {
		re, err := regexp.Compile(expr)
		if err != nil {
			return c.Invalid(text, "invalid regexp: "+err.Error())
		}
		res = append(res, re)
	}
	return c.Narrow(text, func(unit U) bool {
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

// WithPaths adds At, below false, or Inside, below true: the packages whose import path is one of
// the paths, or lies below one for Inside. Each path that matches no package of the selection, of
// any configuration, is unmatched. No path, a malformed one and a pattern ending in /... are invalid arguments.
func WithPaths(c Chain[model.Package], method string, paths []string, below bool) Chain[model.Package] {
	text := Call(method, Quoted(paths)...)
	if len(paths) == 0 {
		return c.Invalid(text, "no path")
	}
	var problems []string
	for _, path := range paths {
		if prefix, isPattern := strings.CutSuffix(path, "/..."); isPattern && IsPath(prefix) {
			problems = append(problems, fmt.Sprintf(
				"%q is a pattern, and %s takes a path: Inside(%q) keeps %s and every package below it", path, method, prefix, prefix))
			continue
		}
		if !IsPath(path) {
			problems = append(problems, fmt.Sprintf("invalid path %q", path))
		}
	}
	if len(problems) > 0 {
		return c.Invalid(text, problems...)
	}
	keep := func(pkg model.Package, path string) bool {
		return pkg.Path() == path || below && strings.HasPrefix(pkg.Path(), path+"/")
	}
	unmatched := slices.Clone(c.Unmatched)
	for _, path := range paths {
		found := false
		for _, pkg := range c.Units() {
			found = found || keep(pkg, path)
		}
		if !found {
			unmatched = append(unmatched, text+": path "+strconv.Quote(path)+" matches no package of the selection")
		}
	}
	c.Unmatched = unmatched
	return c.Narrow(text, func(pkg model.Package) bool {
		for _, path := range paths {
			if keep(pkg, path) {
				return true
			}
		}
		return false
	})
}

// IsPath reports whether path is an import path as an import path pattern's path is one, without
// "...".
func IsPath(path string) bool { return ValidPath(path) && !strings.Contains(path, "...") }
