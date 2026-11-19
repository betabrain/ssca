package rules

import (
	"go/token"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// What the conditions of each unit kind read of a unit: the regions NotCall and NotReference
// read uses in, how MatchName labels and names a unit, and where BeInside finds it.

// PackageRegions are the non-test files of a package, which a condition on packages reads.
func PackageRegions(p model.Package) []Region { return fileRegions(chain.NonTestFiles(p)) }

// FileUnitRegions is a file as the region a condition on files reads.
func FileUnitRegions(u chain.FileUnit) []Region { return fileRegions(chain.FileOf(u)) }

// FuncRegions is a function's declaration as the region a condition on functions reads.
func FuncRegions(u chain.FuncUnit) []Region { return []Region{{node: u.Decl, info: u.Info}} }

// PackageNamed is a package's label, name and position, for MatchName.
func PackageNamed(p model.Package) (label, name string, pos token.Pos) {
	return "package " + p.Name(), p.Name(), chain.PackagePos(p)
}

// FileNamed is a file's label, base name and position, for MatchName.
func FileNamed(u chain.FileUnit) (label, name string, pos token.Pos) {
	return "file " + chain.FileBase(u.File), chain.FileBase(u.File), u.File.Syntax().Package
}

// FuncNamed is a function's label, own name and position, for MatchName.
func FuncNamed(u chain.FuncUnit) (label, name string, pos token.Pos) {
	return chain.FuncLabel(u.Info, u.Decl), u.Decl.Name.Name, u.Decl.Name.Pos()
}

// TypeNamed is a type's label, name and position, for MatchName.
func TypeNamed(u chain.TypeUnit) (label, name string, pos token.Pos) {
	return "type " + u.Spec.Name.Name, u.Spec.Name.Name, u.Spec.Name.Pos()
}

// TestNamed is a test's label, name and position, for MatchName.
func TestNamed(u chain.TestUnit) (label, name string, pos token.Pos) {
	return "test " + u.Decl.Name.Name, u.Decl.Name.Name, u.Decl.Name.Pos()
}

// FuncLocated is a function's label, the import path of its package and its position, for
// BeInside.
func FuncLocated(u chain.FuncUnit) (label, path string, pos token.Pos) {
	return chain.FuncLabel(u.Info, u.Decl), u.Pkg.Path(), u.Decl.Name.Pos()
}

// TypeLocated is a type's label, the import path of its package and its position, for BeInside.
func TypeLocated(u chain.TypeUnit) (label, path string, pos token.Pos) {
	return "type " + u.Spec.Name.Name, u.Pkg.Path(), u.Spec.Name.Pos()
}

// IsNonInterface reports whether a type is no interface type.
func IsNonInterface(u chain.TypeUnit) bool { return !IsInterface(u) }
