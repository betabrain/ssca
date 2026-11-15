package load

import (
	"errors"
	"go/ast"
	"go/types"
	"strconv"
	"strings"
	"unicode"
)

// A package of a module that go.mod requires is opaque: Load reads none of its files. An import of
// it type-checks as a package that declares nothing, under the name the import path suggests, so
// that the module's own code loads and every name it takes from the package is left without a type.

// errOpaque is what the loader answers an import of a required module with; go/types reports it at
// the import, and the loader drops that report.
var errOpaque = errors.New("a package of a required module, which ssca does not read")

// requiredModule reports whether path is a package of a module that go.mod requires.
func (l *loader) requiredModule(path string) bool {
	for _, module := range l.requires {
		if path == module || strings.HasPrefix(path, module+"/") {
			return true
		}
	}
	return false
}

// isOpaque reports whether an import of path resolves to an opaque package: path is neither of the
// module nor of the standard library, and a module that go.mod requires holds it.
func (l *loader) isOpaque(path string) bool {
	if l.inModule(path) || !l.requiredModule(path) {
		return false
	}
	_, standard := l.std.dirOf(path, false)
	return !standard
}

// markOpaque records the position of each import of file that resolves to an opaque package.
func (l *loader) markOpaque(file *ast.File) {
	for _, spec := range file.Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && l.isOpaque(path) {
			l.opaque[spec.Path.Pos()] = true
		}
	}
}

// record keeps an error of the type-checker, but the report of an import of an opaque package.
func (l *loader) record(err error) {
	var typeErr types.Error
	if errors.As(err, &typeErr) && l.opaque[typeErr.Pos] {
		return
	}
	l.errs = append(l.errs, err)
}

// opaquePackage is the package an import of path resolves to: empty, named as goimports assumes a
// package is named: the last element of the path that is not a major version (v2, v3, ...),
// without a go- prefix, cut at its first character that cannot be in an identifier.
func opaquePackage(path string) *types.Package {
	elements := strings.Split(path, "/")
	name := elements[len(elements)-1]
	if len(elements) > 1 && isMajorVersion(name) {
		name = elements[len(elements)-2]
	}
	name = strings.TrimPrefix(name, "go-")
	if i := strings.IndexFunc(name, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }); i >= 0 {
		name = name[:i]
	}
	return types.NewPackage(path, name)
}

// isMajorVersion reports whether a path element is a major version suffix: v and a number from 2.
func isMajorVersion(element string) bool {
	number, ok := strings.CutPrefix(element, "v")
	n, err := strconv.Atoi(number)
	return ok && err == nil && n >= 2 && strconv.Itoa(n) == number
}
