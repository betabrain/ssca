package ssca

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"
	"unicode"

	"d9s.ch/golang-stack/ssca/internal/load"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// Code is a loaded module: every package of it, with their test files, as each build
// configuration the Load declared builds them. Its zero value holds no package, so every selection
// on it is empty. Nothing a selection, a rule or Check does writes into it, so one Code serves any
// number of tests at once.
type Code struct {
	modules []model.Module      // one for each build configuration, in the order of their target and tags
	builds  string              // the configurations the Load declared, as one key; "" for the host's
	imports types.Importer      // resolves the packages NotCall's names name; nil in the zero Code
	rel     func(string) string // names a file of the module relative to the directory Load ran in; nil in the zero Code
}

// Load loads a whole module: by default the module the test runs in, found by walking up from the
// directory the test runs in to the nearest directory that holds a go.mod; with Module(dir), the
// module whose root is dir. It loads every package of the module, in its root and every directory
// below it but those named testdata or vendor, starting with "." or "_", holding a nested module,
// or named by go.mod's ignore directives, each with its non-test, in-package test and external
// test files, for each build configuration a Build option declares, or, without one, for the
// host's configuration alone, cgo disabled in every one: each configuration is type-checked once,
// and every rule judges the union, a violation in a file two configurations build reported once.
// Load takes no test: it returns the Code, or the zero Code and a LoadError, which errors.As
// matches, listing every problem, when the options are invalid, no module is found, a module holds
// no package, its code does not parse or type-check, or it imports what go build or go test would
// not: a package of a module that go.mod does not require, a nested module's included, a package
// of cmd, the go command's own module, an internal package Go's rule forbids, a malformed import
// path, a program from another directory, or, from an in-package test file, a package that imports
// the package under test. It fails as go build does on a function without a body, but one a
// //go:wasmimport directive imports, on an import of a required package that its file uses
// nothing of, and on two import paths that differ only in case. Load also refuses what would let a
// rule pass on code it never saw, each refusal a problem of the LoadError, file:line:col: detail
// [Rule], by defaults that have no opt-out and hold for non-test and test files alike: a file of
// the module that no declared configuration builds, by its //go:build line or its _GOOS or _GOARCH
// name, is refused at its first line ([Unbuilt]), but where its //go:build line is ignore alone, as
// a generator script's is, and an OptOut of Ignored names the file (backlog cnfh94z7); a file that a configuration builds and that
// imports C, at that import, read though cgo is disabled and not type-checked ([Cgo]); in a
// package's directory, a file go build hands to the assembler ([Assembly]) or to another tool, C,
// C++, Fortran, SWIG or a system object ([OtherSource]), at its first line, whatever the
// constraints say of it; a //go:linkname directive ([Linkname]); an import of unsafe ([Unsafe]);
// and a use, called or taken as a value, of a method of reflect that reaches code by name,
// (reflect.Value).Call, CallSlice, Method and MethodByName and (reflect.Type).Method and
// MethodByName, or of an interface's or constraint's method of the same name and signature, which
// a reflect value can stand behind ([ReflectByName]). Every test Tests() selects, in every package
// of the module and under every configuration, is held to the test shape of GO-32 by fixed defaults
// too (backlog ecpe3kh3): its markers // Arrange, // Act and // Assert, each once and in order, in
// its body or, for a test that runs cases, in each outermost function literal it passes to t.Run,
// f.Fuzz or a helper of its package that runs it as a case, and nowhere outside them
// ([AAAMarkers]); in each such body, the // Act and // Assert markers in the body's own block and
// between them one statement, an assignment, a var declaration or a call, that calls no function
// literal ([OneAct]); and after the // Assert marker a statement that can fail the test through
// its own testing value, no return that can end the test before its Assert, no goto, no deferred
// recover, no recover anywhere in the code its binary holds but in a literal deferred where it
// stands, and no write of a testing value ([Assertion]). A body whose markers are out of shape is
// refused for its markers alone, its Act and Assert not judged. The reading is syntactic: a guard
// that never lets the failing call run passes. A refusal is listed once, however many
// configurations read its file, and names none of them. Load refuses as well, by defaults an
// OptOut takes off for a scope (backlog p2gq65hw), each refusal naming its Default as its rule and
// the scope that an opt-out of it names: an import of plugin ([Plugin]) or of text/template or
// html/template ([Templates]), at the import, scoped to its package; a skip ([Skip]), a call or
// method value of Skip, Skipf or SkipNow of package testing or of any interface, that a test makes
// in its body or in a function or method of any package of the module that it calls or takes as a
// value, directly or not, a call of an interface's method followed into every method of that name
// the module declares, or in the value a package-level var of the module it uses is declared with,
// at the skip, naming the test and, outside it, the function, once for each test that reaches it;
// and every other skip written in the code the tests' binaries hold, every file of their packages
// and the non-test files of the module's packages they import, naming the declaration it lies in,
// since a call that is not followed, such as the standard library's call of a String method, can
// reach it; each scoped to the function, method or var it lies in, path.name or path.Type.name. A
// function stored in a field, a parameter or a var by code the test does not reach, or assigned to
// a var after its declaration, is not followed. A fallthrough ([Fallthrough]), a return without
// results in a function or function literal with named results ([NakedReturn]) and a goto outside
// a test, whose own the test shape refuses ([Goto]), are refused at the statement, scoped to the
// declaration they lie in; a package-level var but the blank identifier, of a non-test file unless
// a sentinel error, made by errors.New or fmt.Errorf, a compiled regexp, made by
// regexp.MustCompile, or a //go:embed target, and every one of a test file ([PackageVar]), at its
// name, scoped to the var; a func init of any file ([Init]), at its name, scoped to its
// package's init functions, path.init; and, in the non-test files of every package but a package
// main, an exported name without a doc comment whose first word is its name, directives aside
// (GO-24, backlog qnadwkmr; [DocComment]), at its name, scoped to the declaration, path.Name or
// path.Type.Name: a function, a method whose receiver type is exported as written or as the type an
// alias names, a type, whose comment may start with A, An or The, and each name of a const or var,
// a spec without a doc comment of its own taking its declaration's, which in a parenthesised group
// stands for it whatever it starts with. A Load leaves out each refusal of the rule an OptOut names in
// its scope; an OptOut whose scope names no package of the module fails it, and, once every
// configuration's module type-checked and was judged, so does one that left out no refusal, as
// stale. A
// package of a module that go.mod requires is opaque: Load reads none of its files, and what the
// module takes from it carries no type, so no condition can name it; nor do the members a type of
// the module gains from an opaque type it embeds, nor the names a file takes from one it
// dot-imports. Positions and file names are the files' own, whatever //line directives they hold,
// relative to the directory the test runs in; the problems are sorted by them, and with several
// configurations each problem of parsing or type-checking names the configurations that found it.
// A module is loaded once per test process and configuration while its files are unchanged, by
// size, mode and modification time, and shared by every Load of it, a failed load included,
// whatever opt-outs each Load names.
func Load(options ...Option) (Code, error) {
	call := "Load(" + strings.Join(rendered(options), ", ") + ")"
	d, problems := declare(options)
	if len(problems) > 0 {
		return Code{}, LoadError{call: call, problems: problems}
	}
	modules, imports, rel, err := load.Load(d.dir, d.configs, defaultRefusals, d.optOuts)
	if err != nil {
		return Code{}, LoadError{call: call, problems: problemsOf(err)}
	}
	return Code{modules: modules, builds: d.builds, imports: imports, rel: rel}, nil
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

// Packages starts a rule on every loaded package, of every build configuration.
func (c Code) Packages() Packages {
	return Packages{start(c, "Packages()", func(pkgs []model.Package) []model.Package { return pkgs })}
}

// Files starts a rule on every loaded file, test files included.
func (c Code) Files() Files {
	return Files{start(c, "Files()", filesOf)}
}

// Funcs starts a rule on every function and method of every loaded file, test files included: a
// TestXxx is a function of its file as well as a test. NonTest() keeps those of the non-test files.
func (c Code) Funcs() Funcs {
	return Funcs{start(c, "Funcs()", func(pkgs []model.Package) []funcUnit { return funcsOf(filesOf(pkgs)) })}
}

// Types starts a rule on every package-level type of every loaded file, test files included.
func (c Code) Types() Types {
	return Types{start(c, "Types()", func(pkgs []model.Package) []typeUnit { return typesOf(filesOf(pkgs)) })}
}

// Tests starts a rule on every test function and fuzz target: TestXxx(*testing.T) and
// FuzzXxx(*testing.F) in a test file.
func (c Code) Tests() Tests {
	return Tests{start(c, "Tests()", func(pkgs []model.Package) []testUnit { return testsOf(filesOf(pkgs)) })}
}

// The units rules are about, and what a step down finds inside them.

type fileUnit struct {
	pkg  model.Package
	file model.File
}

type funcUnit struct {
	pkg  model.Package
	file model.File
	decl *ast.FuncDecl
	info *types.Info // of the function's file
}

type typeUnit struct {
	pkg  model.Package
	file model.File
	gen  *ast.GenDecl
	spec *ast.TypeSpec
}

type testUnit struct {
	pkg  model.Package
	file model.File
	decl *ast.FuncDecl
}

// filesOf returns every file of the packages, test files included.
func filesOf(pkgs []model.Package) []fileUnit {
	var units []fileUnit
	for _, pkg := range pkgs {
		for _, file := range pkg.Files() {
			units = append(units, fileUnit{pkg: pkg, file: file})
		}
	}
	return units
}

// funcsOf returns every function and method the files declare.
func funcsOf(files []fileUnit) []funcUnit {
	var units []funcUnit
	for _, u := range files {
		for _, decl := range u.file.Syntax().Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				units = append(units, funcUnit{pkg: u.pkg, file: u.file, decl: fn, info: u.file.Info()})
			}
		}
	}
	return units
}

// typesOf returns every package-level type the files declare.
func typesOf(files []fileUnit) []typeUnit {
	var units []typeUnit
	for _, u := range files {
		for _, decl := range u.file.Syntax().Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					units = append(units, typeUnit{pkg: u.pkg, file: u.file, gen: gen, spec: ts})
				}
			}
		}
	}
	return units
}

// testsOf returns every test function and fuzz target of the files.
func testsOf(files []fileUnit) []testUnit {
	var units []testUnit
	for _, u := range files {
		if !u.file.IsTest() {
			continue
		}
		for _, decl := range u.file.Syntax().Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && isTest(u.file, fn) {
				units = append(units, testUnit{pkg: u.pkg, file: u.file, decl: fn})
			}
		}
	}
	return units
}

func nonTestFiles(pkg model.Package) []model.File {
	var files []model.File
	for _, file := range pkg.Files() {
		if !file.IsTest() {
			files = append(files, file)
		}
	}
	return files
}

// packagePos is where a package is reported: the package clause of its first non-test file, or of
// its first file when it has only test files.
func packagePos(pkg model.Package) token.Pos {
	files := nonTestFiles(pkg)
	if len(files) == 0 {
		files = pkg.Files()
	}
	if len(files) == 0 {
		return token.NoPos
	}
	return files[0].Syntax().Package
}

func fileBase(file model.File) string { return path.Base(file.Name()) }

// funcLabel names a function as a report does: "function Run" or "method Engine.Start".
func funcLabel(info *types.Info, fn *ast.FuncDecl) string {
	if base := receiverBase(info, fn); base != "" {
		return "method " + base + "." + fn.Name.Name
	}
	return "function " + fn.Name.Name
}

// receiverBase is the name of the type a method's receiver has, without pointer and type
// parameters, the type an alias names when the receiver is written by one; "" for a function. It
// is the receiver as written when info holds no type for the method.
func receiverBase(info *types.Info, fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	if method, ok := info.Defs[fn.Name].(*types.Func); ok && method.Signature().Recv() != nil {
		if named, ok := embeddedNamed(method.Signature().Recv().Type()); ok {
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

// isTest reports whether fn is a test go test runs, a test function or a fuzz target: TestXxx with
// one *testing.T parameter or FuzzXxx with one *testing.F, Xxx not starting with a lower-case
// letter, no receiver, no result.
func isTest(file model.File, fn *ast.FuncDecl) bool {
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
	return isTestingPointer(sig.Params().At(0).Type(), param)
}

// isTestName follows go test: the prefix, then nothing or a character that is not a lower-case
// letter, judged as a character, not as a byte.
func isTestName(name, prefix string) bool {
	rest, found := strings.CutPrefix(name, prefix)
	return found && (rest == "" || !unicode.IsLower([]rune(rest)[0]))
}

// isTestingPointer reports whether t is *testing.<name>.
func isTestingPointer(t types.Type, name string) bool {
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
