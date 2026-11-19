package ssca_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// ssca applied to itself: the rules of its decisions, checked on its own module. The fixture tests
// prove that each condition fires on code that breaks it, so a pass here is evidence.

func Test_z3ydpykt_OnlyTheLoaderTouchesTheFileSystem(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca", "d9s.ch/golang-stack/ssca/internal/model").
		Must().NotImport("os", "io/fs", "os/exec", "go/build", "net/...")

	// Assert
	rule.Check(t)
}

func Test_vj6j1prn_NoFileImportsC(t *testing.T) {
	t.Parallel()
	// Arrange: nothing, the files are read as they are, as go/parser reads them.

	// Act
	imports, err := importsOf(".")
	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(imports) == 0 {
		t.Fatal("no Go file found")
	}
	for file, paths := range imports {
		if slices.Contains(paths, "C") {
			t.Errorf("%s imports C", file)
		}
	}
}

func Test_bq1eqvdm_LoadOfSscaRefusesNothingButTheCacheItOptsOutOf(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"with its opt-out", []ssca.Option{cacheOptOut()}, nil},
		{"without it", nil, []string{
			"internal/load/stdlib.go:28:5: declares var d9s.ch/golang-stack/ssca/internal/load.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, ssca's module as it is.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_mvnakzvh_EveryConditionFixtureHasGoodAndBad(t *testing.T) {
	t.Parallel()
	// Arrange
	want := []string{
		"aaa", "act", "assert", "calls", "docs", "early", "exports", "funccalls", "implements", "importedby", "init", "inside",
		"members", "names", "notimport", "onlyimport", "references", "skip", "subtests", "table", "testcalls", "vars",
	}

	// Act
	entries, err := os.ReadDir("testdata/conditions")
	// Assert
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
		for _, side := range []string{"good", "bad"} {
			if _, err := os.Stat(filepath.Join("testdata", "conditions", entry.Name(), side, "go.mod")); err != nil {
				t.Errorf("fixture %s has no module %s: %v", entry.Name(), side, err)
			}
		}
	}
	if !slices.Equal(names, want) {
		t.Errorf("fixtures %q, want %q", names, want)
	}
}

func Test_bf8nnsfa_OwnTestFilesCallNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotCall("time.Sleep", "os.Setenv", "os.TempDir", "reflect.DeepEqual")

	// Assert
	rule.Check(t)
}

func Test_wmkhtyp9_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion wkyhhn84 of ssca's interface decision states.
	code := own(t)
	surface := []string{
		"Load", "Option", "Module", "Build", "OptOut", "LoadError", "LoadError.Error", "LoadError.Problems",
		"Default", "Default.String", "Plugin", "Templates", "Skip", "Fallthrough", "NakedReturn", "Goto", "PackageVar", "Init", "DocComment", "Ignored",
		"Code", "Code.Packages", "Code.Files", "Code.Funcs", "Code.Types", "Code.Tests", "Code.Area", "Code.Areas",
		"Area", "Surface", "AreaSurface", "AreaSurface.For", "AreaSurface.Public", "AreaSurface.ImplementedBy", "Selection", "SurfaceNames", "Areas", "Areas.AllowCycle", "Areas.Check",
		"Packages", "Packages.At", "Packages.Inside", "Packages.NameStartsWith", "Packages.NameEndsWith", "Packages.NameContains", "Packages.NameMatches", "Packages.Or", "Packages.And", "Packages.Except",
		"Packages.Files", "Packages.Funcs", "Packages.Types", "Packages.Tests", "Packages.AllowEmpty", "Packages.Must",
		"PackageRule", "PackageRule.NotImport", "PackageRule.OnlyImport", "PackageRule.NotCall", "PackageRule.NotReference",
		"PackageRule.NotBeImportedBy", "PackageRule.OnlyBeImportedBy", "PackageRule.MatchName", "PackageRule.ExportExactly", "PackageRule.Check",
		"Files", "Files.Test", "Files.NonTest", "Files.NameStartsWith", "Files.NameEndsWith", "Files.NameContains", "Files.NameMatches", "Files.Or", "Files.And", "Files.Except",
		"Files.Funcs", "Files.Types", "Files.Tests", "Files.AllowEmpty", "Files.Must",
		"FileRule", "FileRule.NotImport", "FileRule.OnlyImport", "FileRule.NotCall", "FileRule.NotReference", "FileRule.MatchName", "FileRule.Check",
		"Funcs", "Funcs.Test", "Funcs.NonTest", "Funcs.Exported", "Funcs.Unexported", "Funcs.NameStartsWith", "Funcs.NameEndsWith", "Funcs.NameContains", "Funcs.NameMatches", "Funcs.Or", "Funcs.And", "Funcs.Except",
		"Funcs.AllowEmpty", "Funcs.Must",
		"FuncRule", "FuncRule.NotCall", "FuncRule.NotReference", "FuncRule.BeInside", "FuncRule.MatchName", "FuncRule.Check",
		"Types", "Types.Test", "Types.NonTest", "Types.Exported", "Types.Unexported", "Types.Implementing", "Types.NotImplementing",
		"Types.Embedding", "Types.NotEmbedding", "Types.Interfaces", "Types.NonInterfaces",
		"Types.NameStartsWith", "Types.NameEndsWith", "Types.NameContains", "Types.NameMatches", "Types.Or", "Types.And", "Types.Except",
		"Types.AllowEmpty", "Types.Must",
		"TypeRule", "TypeRule.Implement", "TypeRule.NotImplement", "TypeRule.BeInside", "TypeRule.MatchName", "TypeRule.Check",
		"Tests", "Tests.NameStartsWith", "Tests.NameEndsWith", "Tests.NameContains", "Tests.NameMatches", "Tests.Or", "Tests.And", "Tests.Except", "Tests.AllowEmpty", "Tests.Must",
		"TestRule", "TestRule.MatchName", "TestRule.Check",
	}

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
}

func Test_ve34d8aj_OwnCodeCallsNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotCall("panic", "time.Now", "os.Getenv")

	// Assert
	rule.Check(t)
}

func Test_y38xrfqx_OwnCodeImportsOnlyTheStandardLibrary(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().OnlyImport("std", "d9s.ch/golang-stack/ssca/...")

	// Assert
	rule.Check(t)
}

func Test_xkh5tqss_OwnCodeStartsNoProcess(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotImport("os/exec")

	// Assert
	rule.Check(t)
}

func Test_fhw1480x_EachPackageImportsOnlyItsListedPackagesUnicodeIncluded(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pkg     string
		allowed []string
	}{
		{"d9s.ch/golang-stack/ssca/internal/model", []string{"go/ast", "go/token", "go/types", "maps", "slices"}},
		{"d9s.ch/golang-stack/ssca", []string{
			"cmp", "errors", "fmt", "go/ast", "go/token", "go/types", "path", "regexp", "slices", "strconv", "strings",
			"testing", "unicode", "d9s.ch/golang-stack/ssca/internal/load", "d9s.ch/golang-stack/ssca/internal/model",
		}},
		{"d9s.ch/golang-stack/ssca/internal/load", []string{"std", "d9s.ch/golang-stack/ssca/internal/model"}},
	}
	for _, tc := range cases {
		t.Run(tc.pkg, func(t *testing.T) {
			t.Parallel()
			// Arrange
			code := own(t)

			// Act
			rule := code.Packages().At(tc.pkg).Must().OnlyImport(tc.allowed...)

			// Assert
			rule.Check(t)
		})
	}
}

func Test_cpzc07bh_OwnTestFilesImportOnlyTheStandardLibraryAndThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange: internal/load's in-package tests import the standard library alone, as every other
	// test file of ssca does besides d9s.ch/golang-stack/ssca (nehegqjq).
	code := own(t)

	// Act
	rule := code.Files().Test().Must().OnlyImport("std", "d9s.ch/golang-stack/ssca").NotImport("reflect", "unsafe")

	// Assert
	rule.Check(t)
}

func Test_vnvj93hj_OwnCodeReadsNoClockEnvironmentOrGlobalRandomness(t *testing.T) {
	t.Parallel()
	// Arrange: the clock, the environment, and every top-level function of math/rand and
	// math/rand/v2 that draws from the global source; their constructors are not hidden inputs.
	code := own(t)
	hidden := []string{
		"time.Now", "time.Since", "time.Until", "os.Getenv", "os.LookupEnv", "os.Environ",
		"math/rand.ExpFloat64", "math/rand.Float32", "math/rand.Float64", "math/rand.Int", "math/rand.Int31",
		"math/rand.Int31n", "math/rand.Int63", "math/rand.Int63n", "math/rand.Intn", "math/rand.NormFloat64",
		"math/rand.Perm", "math/rand.Read", "math/rand.Seed", "math/rand.Shuffle", "math/rand.Uint32",
		"math/rand.Uint64",
		"math/rand/v2.ExpFloat64", "math/rand/v2.Float32", "math/rand/v2.Float64", "math/rand/v2.Int",
		"math/rand/v2.Int32", "math/rand/v2.Int32N", "math/rand/v2.Int64", "math/rand/v2.Int64N",
		"math/rand/v2.IntN", "math/rand/v2.N", "math/rand/v2.NormFloat64", "math/rand/v2.Perm",
		"math/rand/v2.Shuffle", "math/rand/v2.Uint", "math/rand/v2.Uint32", "math/rand/v2.Uint32N",
		"math/rand/v2.Uint64", "math/rand/v2.Uint64N", "math/rand/v2.UintN",
	}

	// Act
	rule := code.Files().Must().NotCall(hidden...)

	// Assert
	rule.Check(t)
}

func Test_g4s484tw_OwnCodeNeitherPrintsNorExits(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotCall("print", "println", "fmt.Print", "fmt.Printf", "fmt.Println", "os.Exit")

	// Assert
	rule.Check(t)
}

func Test_zcjk9ags_ModelSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion veba0pr9 states.
	code := own(t)
	surface := []string{
		"Module", "Module.Fset", "Module.Packages", "Module.Imported", "Module.IsStandard", "NewModule",
		"Package", "Package.Path", "Package.Name", "Package.Files", "NewPackage",
		"File", "File.Name", "File.Syntax", "File.Info", "File.IsTest", "NewFile",
	}

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/model").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
}

func Test_tr5dhmbk_LoaderSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion m3eggd7k states.
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/load").Must().ExportExactly("Load", "Config", "NewConfig", "Refusal", "Refusal.Text", "Refusal.Rule", "Refusal.Scope",
		"OptOut", "OptOut.Rule", "OptOut.Scope", "OptOut.Paths", "OptOut.Text")

	// Assert
	rule.Check(t)
}

func Test_sq3q64p2_OwnPackageNamesAreOneLowerCaseWord(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().Must().MatchName("^[a-z]+$")

	// Assert
	rule.Check(t)
}

func Test_vhz1ejj2_OwnFileNamesAreLowerCaseWords(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().MatchName(`^[a-z]+(_test)?\.go$`)

	// Assert
	rule.Check(t)
}

func Test_da43n3eq_OwnFuncNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Must().MatchName("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_kfwsms5x_OwnTypeNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().Must().MatchName("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_vhwarqk2_OwnTestFilesLeaveDirectoryAndTemporaryFilesToTheTest(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotCall("os.Chdir", "os.Unsetenv", "os.Clearenv", "os.MkdirTemp")

	// Assert
	rule.Check(t)
}

func Test_t3ry8s5z_TheModelImportsNeitherTheLoaderNorThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca", "d9s.ch/golang-stack/ssca/internal/load").
		Must().NotBeImportedBy(code.Packages().At("d9s.ch/golang-stack/ssca/internal/model"))

	// Assert
	rule.Check(t)
}

func Test_v4vh3q9q_OnlyThePublicPackageImportsTheLoader(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/load").Must().OnlyBeImportedBy(code.Packages().At("d9s.ch/golang-stack/ssca"))

	// Assert
	rule.Check(t)
}

func Test_nbkvmhwh_OwnPackagesReferenceNeitherArgumentsNorStandardStreams(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().Must().NotReference("os.Args", "os.Stdin", "os.Stdout", "os.Stderr")

	// Assert
	rule.Check(t)
}

func Test_d8sbb8hj_OwnTestFilesReferenceNeitherArgumentsNorStandardStreams(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotReference("os.Args", "os.Stdin", "os.Stdout", "os.Stderr")

	// Assert
	rule.Check(t)
}

func Test_f7mnvjtc_OwnFunctionsRecoverFromNothing(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Must().NotCall("recover")

	// Assert
	rule.Check(t)
}

func Test_rzhgxkst_OnlyTheConfigurationsContextReadsTheDefaultBuildContext(t *testing.T) {
	t.Parallel()
	// Arrange: go/build.Default holds what go/build read from the environment, GOROOT and
	// CGO_ENABLED among it; the loader's Config.context, the one place it enters, turns cgo off.
	code := own(t)
	context := code.Packages().At("d9s.ch/golang-stack/ssca/internal/load").Funcs().NonTest().NameMatches("^context$")

	// Act
	rule := code.Funcs().NonTest().Except(context).Must().NotReference("go/build.Default")

	// Assert
	rule.Check(t)
}

func Test_x6m4wdqn_OwnConstructorsLieInTheInternalPackages(t *testing.T) {
	t.Parallel()
	// Arrange: the public package has no constructor; Load is the one way to a Code.
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Exported().NameStartsWith("New").Must().BeInside("d9s.ch/golang-stack/ssca/internal")

	// Assert
	rule.Check(t)
}

func Test_v7csag6b_OwnErrorTypesLieInThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().Implementing("error").Must().BeInside("d9s.ch/golang-stack/ssca")

	// Assert
	rule.Check(t)
}

func Test_chzs8wzv_OwnTypesNamedErrorImplementError(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().NameEndsWith("Error").Must().Implement("error")

	// Assert
	rule.Check(t)
}

func Test_mhhaew6f_ModelTypesAreNeitherErrorsNorStringers(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/model").Types().Must().NotImplement("error").NotImplement("fmt.Stringer")

	// Assert
	rule.Check(t)
}
