package chain

import (
	"go/ast"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// What the selections of each unit kind read of a unit: the key that tells units apart in a set
// operation, the name the name selectors read, and the selectors that keep units by kind.

// PackageKey tells packages apart in a set operation.
func PackageKey(p model.Package) string { return p.Path() }

// FileOf is a file unit's file, as a condition on files reads it.
func FileOf(u FileUnit) []model.File { return []model.File{u.File} }

// FileKey tells files apart in a set operation.
func FileKey(u FileUnit) string { return u.File.Name() }

// FileName is a file's name for the name selectors.
func FileName(u FileUnit) string { return FileBase(u.File) }

// IsTestFile reports whether a file is a _test.go file.
func IsTestFile(u FileUnit) bool { return u.File.IsTest() }

// IsNonTestFile reports whether a file is no _test.go file.
func IsNonTestFile(u FileUnit) bool { return !u.File.IsTest() }

// IsExportedFunc reports whether a function is exported, or a method is, by its name and its
// receiver's type.
func IsExportedFunc(u FuncUnit) bool {
	base := ReceiverBase(u.Info, u.Decl)
	return u.Decl.Name.IsExported() && (base == "" || ast.IsExported(base) || ast.IsExported(writtenReceiver(u.Decl)))
}

// IsUnexportedFunc reports whether a function or method is one isExportedFunc does not report.
func IsUnexportedFunc(u FuncUnit) bool { return !IsExportedFunc(u) }

// IsTestFunc reports whether a function or method lies in a _test.go file.
func IsTestFunc(u FuncUnit) bool { return u.File.IsTest() }

// IsNonTestFunc reports whether a function or method lies in a file that is no _test.go file.
func IsNonTestFunc(u FuncUnit) bool { return !u.File.IsTest() }

// FuncKey tells functions apart in a set operation.
func FuncKey(u FuncUnit) *ast.FuncDecl { return u.Decl }

// DeclName is a function's own name, a method's without its type, for the name selectors.
func DeclName(u FuncUnit) string { return u.Decl.Name.Name }

// IsTestType reports whether a type lies in a _test.go file.
func IsTestType(u TypeUnit) bool { return u.File.IsTest() }

// IsNonTestType reports whether a type lies in a file that is no _test.go file.
func IsNonTestType(u TypeUnit) bool { return !u.File.IsTest() }

// IsExportedType reports whether a type is exported.
func IsExportedType(u TypeUnit) bool { return u.Spec.Name.IsExported() }

// IsUnexportedType reports whether a type is not exported.
func IsUnexportedType(u TypeUnit) bool { return !u.Spec.Name.IsExported() }

// TypeKey tells types apart in a set operation.
func TypeKey(u TypeUnit) *ast.TypeSpec { return u.Spec }

// TypeName is a type's name for the name selectors.
func TypeName(u TypeUnit) string { return u.Spec.Name.Name }

// TestKey tells tests apart in a set operation.
func TestKey(u TestUnit) *ast.FuncDecl { return u.Decl }

// TestName is a test's name for the name selectors.
func TestName(u TestUnit) string { return u.Decl.Name.Name }
