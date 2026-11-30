package load

import (
	"go/ast"
	"go/build/constraint"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The opt-out of a generator script's refusal (spec ADR-0014): a file that no declared
// configuration builds is refused ([Unbuilt]), and where its //go:build line is ignore alone, the
// refusal names the rule Ignored and the file as its scope, by the import path of its directory's
// package joined with its name by a slash, as an opt-out names a package by import path, so that
// an opt-out of Ignored that names the file leaves it out. Every other unbuilt file's refusal names
// no rule, which no opt-out leaves out.

// ignoredRule is the rule an opt-out names to leave out the refusal of a file behind
// //go:build ignore alone; ssca's Default Ignored is named so.
const ignoredRule = "Ignored"

// ignoredAlone reports whether file, the header of a .go file parsed with its comments, holds a
// //go:build line before its package clause whose expression is the tag ignore alone, as go/build
// reads the line: ignore && linux is not, nor a // +build line; false for a nil file.
func ignoredAlone(file *ast.File) bool {
	if file == nil {
		return false
	}
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			return false
		}
		for _, comment := range group.List {
			if !constraint.IsGoBuild(comment.Text) {
				continue
			}
			expr, err := constraint.Parse(comment.Text)
			tag, ok := expr.(*constraint.TagExpr)
			return err == nil && ok && tag.Tag == "ignore"
		}
	}
	return false
}

// recordScript records path, a .go file of a directory the walk lists whose //go:build line is
// ignore alone, under its scope, the module's path joined with its path relative to the module's
// root, slash-separated: its directory's import path and its name.
func (l *loader) recordScript(path string) {
	l.scripts[path] = l.fileScope(path)
}

// fileScope returns the scope an opt-out names the file at path by, an absolute path under the
// module's root: the module's path joined with the file's path relative to the root,
// slash-separated, its directory's import path and its name.
func (l *loader) fileScope(path string) string {
	rel, err := filepath.Rel(l.root, path)
	if err != nil {
		return ""
	}
	return l.path + "/" + filepath.ToSlash(rel)
}

// fileProblem returns why scope, the file an opt-out of Ignored or Unsafe names by its directory's import
// path and its name, is no file of a directory the walk lists, dirs; "" when it is one. A scope
// below no path of the module, the module's own path joined by a slash, names no file of it.
func (l *loader) fileProblem(scope string, dirs []string) string {
	rel, below := strings.CutPrefix(scope, l.path+"/")
	path := filepath.Join(l.root, filepath.FromSlash(rel))
	info, err := os.Stat(path)
	switch {
	case !below, err != nil:
		return "its scope names no file of the module"
	case info.IsDir():
		return "its scope names a directory, not a file"
	case !slices.Contains(dirs, filepath.Dir(path)):
		return "its scope names a file of no directory the module's walk lists"
	}
	return ""
}
