package load

import (
	"fmt"
	"go/ast"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// What go build rejects that the type-checker accepts: an import of a program, a function without
// a body in a package the compiler is given whole, and two import paths that differ only in case.

// checkBuild records what go build or go test would reject in the packages a Load builds beyond
// the type-checker's errors: the matched packages with their test files, and the packages of the
// module they import with their non-test files.
func (l *loader) checkBuild(matched []*dir) {
	paths := slices.Sorted(maps.Keys(l.dirs))
	for _, path := range paths {
		d := l.dirs[path]
		files := d.files
		if slices.Contains(matched, d) {
			files = slices.Concat(d.files, d.tests)
			for _, file := range d.xtests {
				l.importsOfPrograms(d, file)
				// An external test package is compiled alone, with no source but its Go files.
				l.missingBodies(file, true)
			}
		}
		for _, file := range files {
			l.importsOfPrograms(d, file)
			l.missingBodies(file, d.complete)
		}
	}
	for i, path := range paths {
		for _, other := range paths[:i] {
			if strings.EqualFold(path, other) {
				l.errs = append(l.errs, fmt.Errorf("case-insensitive import collision: %q and %q", path, other))
			}
		}
	}
}

// importsOfPrograms records each import, by a file of d, of a package main of the module in
// another directory: go builds a program, never a package that imports one. The external test of
// a command imports it from the command's own directory, which go test allows.
func (l *loader) importsOfPrograms(d *dir, file *ast.File) {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if target, ok := l.dirs[path]; err == nil && ok && target != d && target.name == "main" {
			l.errs = append(l.errs, fmt.Errorf("%s: import %q is a program, not an importable package",
				l.fset.PositionFor(spec.Pos(), false), path))
		}
	}
}

// missingBodies records each function of file declared without a body that go build rejects when
// the package is complete, holding no source but Go's, such as the assembly a body may be written
// in. A function that a //go:linkname directive of its file names, or that a //go:wasmimport
// directive imports, may have none; an init or a generic function without one the type-checker
// reports in any package.
func (l *loader) missingBodies(file *ast.File, complete bool) {
	if !complete {
		return
	}
	linked := linknamed(file)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body != nil || fn.Recv == nil && fn.Name.Name == "init" || fn.Type.TypeParams != nil {
			continue
		}
		if fn.Recv == nil && linked[fn.Name.Name] || hasDirective(fn.Doc, "//go:wasmimport ") {
			continue
		}
		l.errs = append(l.errs, fmt.Errorf("%s: missing function body", l.fset.PositionFor(fn.Name.Pos(), false)))
	}
}

// linknamed returns the local names the //go:linkname directives of file name.
func linknamed(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if rest, ok := strings.CutPrefix(comment.Text, "//go:linkname "); ok {
				if fields := strings.Fields(rest); len(fields) > 0 {
					names[fields[0]] = true
				}
			}
		}
	}
	return names
}

// hasDirective reports whether a comment group holds a line that starts with directive.
func hasDirective(doc *ast.CommentGroup, directive string) bool {
	return doc != nil && slices.ContainsFunc(doc.List, func(c *ast.Comment) bool { return strings.HasPrefix(c.Text, directive) })
}
