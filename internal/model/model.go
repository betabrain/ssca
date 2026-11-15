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

// Module is the set of packages one Load matched. Its zero value holds no package.
type Module struct {
	fset     *token.FileSet
	packages []Package
	standard map[string]bool
}

// NewModule returns the module of packages, ordered as given, whose positions fset resolves;
// standard holds the import paths that resolved to the standard library.
func NewModule(fset *token.FileSet, packages []Package, standard map[string]bool) Module {
	return Module{fset: fset, packages: slices.Clone(packages), standard: maps.Clone(standard)}
}

// Fset resolves the positions of the module's syntax trees; it is nil for the zero Module.
func (m Module) Fset() *token.FileSet { return m.fset }

// Packages returns the module's packages in import path order.
func (m Module) Packages() []Package { return slices.Clone(m.packages) }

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

// NewFile returns the file whose path, relative to the directory the test runs in, is name,
// parsed into syntax and type-checked into info; test marks a _test.go file.
func NewFile(name string, syntax *ast.File, info *types.Info, test bool) File {
	return File{name: name, syntax: syntax, info: info, test: test}
}

// Name returns the file's slash-separated path relative to the directory the test runs in.
func (f File) Name() string { return f.name }

// Syntax returns the file's syntax tree, comments included.
func (f File) Syntax() *ast.File { return f.syntax }

// Info returns the type information of the file's package variant: the types, definitions and
// uses of its identifiers.
func (f File) Info() *types.Info { return f.info }

// IsTest reports whether the file is a _test.go file.
func (f File) IsTest() bool { return f.test }
