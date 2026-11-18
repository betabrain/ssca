// Package model holds a loaded Go module as plain values: its packages, their files with syntax
// trees and type information, and which imports are of the standard library. It reads nothing:
// internal/load builds it, and ssca judges it.
package model

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
)

// Module is the set of packages one Load walked to, every package of a module but those in the
// directories a walk skips, with the packages in such directories that they import. Its zero
// value holds no package.
type Module struct {
	fset     *token.FileSet
	packages []Package
	imported []Package
	standard map[string]bool
}

// NewModule returns the module of packages, ordered as given, whose positions fset resolves;
// imported holds the packages of the module that they import, directly or not, and the walk did
// not reach, with their non-test files alone; standard holds the import paths that resolved to the
// standard library.
func NewModule(fset *token.FileSet, packages, imported []Package, standard map[string]bool) Module {
	return Module{fset: fset, packages: slices.Clone(packages), imported: slices.Clone(imported), standard: maps.Clone(standard)}
}

// Fset resolves the positions of the module's syntax trees; it is nil for the zero Module.
func (m Module) Fset() *token.FileSet { return m.fset }

// Packages returns the packages the Load walked to, in import path order.
func (m Module) Packages() []Package { return slices.Clone(m.packages) }

// Imported returns the packages of the module that the walked ones import, directly or not, and
// the walk did not reach, in import path order: their non-test files, so that a call into them
// can be followed. No rule selects them.
func (m Module) Imported() []Package { return slices.Clone(m.imported) }

// IsStandard reports whether path resolved to a package of the standard library.
func (m Module) IsStandard(path string) bool { return m.standard[path] }

// Package is the code of one directory: its non-test, in-package test and external test files.
type Package struct {
	path  string
	name  string
	files []File
}

// NewPackage returns the package with import path path and package name name (without the _test
// of an external test package), holding files in the order given.
func NewPackage(path, name string, files []File) Package {
	return Package{path: path, name: name, files: slices.Clone(files)}
}

// Path returns the package's import path.
func (p Package) Path() string { return p.path }

// Name returns the package's name as its non-test files declare it.
func (p Package) Name() string { return p.name }

// Files returns the package's files, ordered by name.
func (p Package) Files() []File { return slices.Clone(p.files) }

// File is one parsed and type-checked Go file.
type File struct {
	name   string
	syntax *ast.File
	info   *types.Info
	test   bool
}

// NewFile returns the file whose absolute path is name, parsed into syntax and type-checked into
// info; test marks a _test.go file. A loaded module serves every directory a test runs in, so its
// files are named by absolute paths, as its file set names them.
func NewFile(name string, syntax *ast.File, info *types.Info, test bool) File {
	return File{name: name, syntax: syntax, info: info, test: test}
}

// Name returns the file's slash-separated absolute path.
func (f File) Name() string { return f.name }

// Syntax returns the file's syntax tree, comments included.
func (f File) Syntax() *ast.File { return f.syntax }

// Info returns the type information of the file's package variant: the types, definitions and
// uses of its identifiers. A non-test file's is of the package its non-test files build alone, an
// in-package test file's of the package with its test files, and an external test file's of the
// external test package.
func (f File) Info() *types.Info { return f.info }

// IsTest reports whether the file is a _test.go file.
func (f File) IsTest() bool { return f.test }
