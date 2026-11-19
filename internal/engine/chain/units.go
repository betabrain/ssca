package chain

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"
	"unicode"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// Code is a loaded module, the value the public package's Code holds: every package of it, with
// their test files, as each build configuration the Load declared builds them. Its zero value holds
// no package, so every selection on it is empty.
type Code struct {
	modules []model.Module      // one for each build configuration, in the order of their target and tags
	builds  string              // the configurations the Load declared, as one key; "" for the host's
	imports types.Importer      // resolves the packages NotCall's names name; nil in the zero Code
	rel     func(string) string // names a file of the module relative to the directory Load ran in; nil in the zero Code
}

// NewCode returns the loaded module of one module per build configuration, the configurations
// as one key, the importer NotCall's names are resolved by and how a file is named relative to the
// directory Load ran in.
func NewCode(modules []model.Module, builds string, imports types.Importer, rel func(string) string) Code {
	return Code{modules: modules, builds: builds, imports: imports, rel: rel}
}

// fset resolves the positions of every configuration's syntax trees; nil for the zero Code.
func (c Code) fset() *token.FileSet {
	if len(c.modules) == 0 {
		return nil
	}
	return c.modules[0].Fset()
}

// relative names a file of the module, by its absolute path, relative to the directory Load ran
// in; the zero Code names it as it is.
func (c Code) relative(name string) string {
	if c.rel == nil {
		return name
	}
	return c.rel(name)
}

// importer resolves import paths for NotCall; the zero Code resolves none.
func (c Code) importer() types.Importer {
	if c.imports == nil {
		return noPackages{}
	}
	return c.imports
}

// noPackages is the importer of the zero Code.
type noPackages struct{}

// errNoPackage is what the zero Code answers every import with.
var errNoPackage = errors.New("the zero Code holds no package")

// Import implements types.Importer.
func (noPackages) Import(string) (*types.Package, error) { return nil, errNoPackage }

// Packages starts a chain on every loaded package, of every build configuration.
func Packages(code Code) Chain[model.Package] {
	return start(code, "Packages()", func(pkgs []model.Package) []model.Package { return pkgs })
}

// Files starts a chain on every loaded file, test files included.
func Files(code Code) Chain[FileUnit] { return start(code, "Files()", FilesOf) }

// Funcs starts a chain on every function and method of every loaded file, test files included.
func Funcs(code Code) Chain[FuncUnit] { return start(code, "Funcs()", PackageFuncs) }

// Types starts a chain on every package-level type of every loaded file, test files included.
func Types(code Code) Chain[TypeUnit] { return start(code, "Types()", PackageTypes) }

// Tests starts a chain on every test function and fuzz target.
func Tests(code Code) Chain[TestUnit] { return start(code, "Tests()", PackageTests) }

// PackageFuncs returns every function and method the packages' files declare.
func PackageFuncs(pkgs []model.Package) []FuncUnit { return FuncsOf(FilesOf(pkgs)) }

// PackageTypes returns every package-level type the packages' files declare.
func PackageTypes(pkgs []model.Package) []TypeUnit { return TypesOf(FilesOf(pkgs)) }

// PackageTests returns every test function and fuzz target of the packages.
func PackageTests(pkgs []model.Package) []TestUnit { return TestsOf(FilesOf(pkgs)) }

// The units rules are about, and what a step down finds inside them.

// FileUnit is a file of a package.
type FileUnit struct {
	Pkg  model.Package
	File model.File
}

// FuncUnit is a function or method a file of a package declares.
type FuncUnit struct {
	Pkg  model.Package
	File model.File
	Decl *ast.FuncDecl
	Info *types.Info // of the function's file
}

// TypeUnit is a package-level type a file of a package declares, with its declaration.
type TypeUnit struct {
	Pkg  model.Package
	File model.File
	Gen  *ast.GenDecl
	Spec *ast.TypeSpec
}

// TestUnit is a test function or fuzz target of a test file of a package.
type TestUnit struct {
	Pkg  model.Package
	File model.File
	Decl *ast.FuncDecl
}

// FilesOf returns every file of the packages, test files included.
func FilesOf(pkgs []model.Package) []FileUnit {
	var units []FileUnit
	for _, pkg := range pkgs {
		for _, file := range pkg.Files() {
			units = append(units, FileUnit{Pkg: pkg, File: file})
		}
	}
	return units
}

// FuncsOf returns every function and method the files declare.
func FuncsOf(files []FileUnit) []FuncUnit {
	var units []FuncUnit
	for _, u := range files {
		for _, decl := range u.File.Syntax().Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				units = append(units, FuncUnit{Pkg: u.Pkg, File: u.File, Decl: fn, Info: u.File.Info()})
			}
		}
	}
	return units
}

// TypesOf returns every package-level type the files declare.
func TypesOf(files []FileUnit) []TypeUnit {
	var units []TypeUnit
	for _, u := range files {
		for _, decl := range u.File.Syntax().Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					units = append(units, TypeUnit{Pkg: u.Pkg, File: u.File, Gen: gen, Spec: ts})
				}
			}
		}
	}
	return units
}

// TestsOf returns every test function and fuzz target of the files.
func TestsOf(files []FileUnit) []TestUnit {
	var units []TestUnit
	for _, u := range files {
		if !u.File.IsTest() {
			continue
		}
		for _, decl := range u.File.Syntax().Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && IsTest(u.File, fn) {
				units = append(units, TestUnit{Pkg: u.Pkg, File: u.File, Decl: fn})
			}
		}
	}
	return units
}

// NonTestFiles returns the files of a package that are no _test.go files.
func NonTestFiles(pkg model.Package) []model.File {
	var files []model.File
	for _, file := range pkg.Files() {
		if !file.IsTest() {
			files = append(files, file)
		}
	}
	return files
}

// PackagePos is where a package is reported: the package clause of its first non-test file, or of
// its first file when it has only test files.
func PackagePos(pkg model.Package) token.Pos {
	files := NonTestFiles(pkg)
	if len(files) == 0 {
		files = pkg.Files()
	}
	if len(files) == 0 {
		return token.NoPos
	}
	return files[0].Syntax().Package
}

// FileBase is a file's base name, with its extension.
func FileBase(file model.File) string { return path.Base(file.Name()) }

// FuncLabel names a function as a report does: "function Run" or "method Engine.Start".
func FuncLabel(info *types.Info, fn *ast.FuncDecl) string {
	if base := ReceiverBase(info, fn); base != "" {
		return "method " + base + "." + fn.Name.Name
	}
	return "function " + fn.Name.Name
}

// ReceiverBase is the name of the type a method's receiver has, without pointer and type
// parameters, the type an alias names when the receiver is written by one; "" for a function. It
// is the receiver as written when info holds no type for the method.
func ReceiverBase(info *types.Info, fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	if method, ok := info.Defs[fn.Name].(*types.Func); ok && method.Signature().Recv() != nil {
		if named, ok := EmbeddedNamed(method.Signature().Recv().Type()); ok {
			return named.Obj().Name()
		}
	}
	return writtenReceiver(fn)
}

// writtenReceiver is the name of a method's receiver type as written, without pointer and type
// parameters.
func writtenReceiver(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	expr := fn.Recv.List[0].Type
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return "?"
		}
	}
}

// IsTest reports whether fn is a test go test runs, a test function or a fuzz target: TestXxx with
// one *testing.T parameter or FuzzXxx with one *testing.F, Xxx not starting with a lower-case
// letter, no receiver, no result.
func IsTest(file model.File, fn *ast.FuncDecl) bool {
	if fn.Recv != nil || fn.Body == nil {
		return false
	}
	param := "T"
	if isTestName(fn.Name.Name, "Fuzz") {
		param = "F"
	} else if !isTestName(fn.Name.Name, "Test") {
		return false
	}
	obj, isFunc := file.Info().Defs[fn.Name].(*types.Func)
	if !isFunc {
		return false
	}
	sig := obj.Signature()
	if sig.TypeParams().Len() > 0 || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return false
	}
	return IsTestingPointer(sig.Params().At(0).Type(), param)
}

// isTestName follows go test: the prefix, then nothing or a character that is not a lower-case
// letter, judged as a character, not as a byte.
func isTestName(name, prefix string) bool {
	rest, found := strings.CutPrefix(name, prefix)
	return found && (rest == "" || !unicode.IsLower([]rune(rest)[0]))
}

// IsTestingPointer reports whether t is *testing.<name>.
func IsTestingPointer(t types.Type, name string) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == name
}

// EmbeddedNamed is the named type an embedded field holds, through a pointer.
func EmbeddedNamed(t types.Type) (*types.Named, bool) {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return named, ok
}

// Label names a test as a report does: "test TestRun".
func (u TestUnit) Label() string { return "test " + u.Decl.Name.Name }
