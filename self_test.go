package ssca_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"10kpm/ssca"
)

// ssca applied to itself: the rules of its decisions, checked on its own module. The fixture tests
// prove that each condition fires on code that breaks it, so a pass here is evidence.

func Test_z3ydpykt_OnlyTheLoaderTouchesTheFileSystem(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca", "10kpm/ssca/internal/model").
		Must().NotImport("os", "io/fs", "os/exec", "go/build", "net/...")

	// Assert
	rule.Check(t)
}

func Test_vj6j1prn_NoFileImportsC(t *testing.T) {
	t.Parallel()
	// Arrange: nothing, the files are read as they are; Load cannot see a cgo file.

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

func Test_mvnakzvh_EveryConditionFixtureHasGoodAndBad(t *testing.T) {
	t.Parallel()
	// Arrange
	want := []string{
		"aaa", "act", "assert", "calls", "docs", "exports", "init", "members", "names", "notimport", "onlyimport", "skip",
		"subtests", "table", "testcalls", "vars",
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

func Test_ndfmdvts_OwnTestsCarryTheMarkers(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Tests().Must().HaveAAAMarkers()

	// Assert
	rule.Check(t)
}

func Test_y0g5hs4d_OwnTestsSkipNothingActOnceAndAssert(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Tests().Must().NotSkip().HaveOneAct().HaveAssertion()

	// Assert
	rule.Check(t)
}

func Test_k37gz4gc_OwnFilesDeclareNoInit(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().HaveNoInit()

	// Assert
	rule.Check(t)
}

func Test_bf8nnsfa_OwnTestFilesCallNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().That().AreTests().Must().NotCall("time.Sleep", "os.Setenv", "os.TempDir", "reflect.DeepEqual")

	// Assert
	rule.Check(t)
}

func Test_fg4s661g_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion kcckrz6m of ssca's interface decision states.
	code := ssca.Load(t, "./...")
	surface := []string{
		"Load",
		"Code", "Code.Packages", "Code.Files", "Code.Funcs", "Code.Types", "Code.Tests",
		"Packages", "Packages.That", "Packages.HaveImportPath", "Packages.HaveNameSuffix", "Packages.AllowEmpty",
		"Packages.Must",
		"PackageRule", "PackageRule.NotImport", "PackageRule.OnlyImport", "PackageRule.NotCall",
		"PackageRule.HaveNoVarsExcept", "PackageRule.AllowingVar", "PackageRule.HaveNoInit",
		"PackageRule.HaveNameMatching", "PackageRule.ExportExactly", "PackageRule.Check",
		"Files", "Files.That", "Files.InPackage", "Files.AreTests", "Files.AreNotTests", "Files.AllowEmpty", "Files.Must",
		"FileRule", "FileRule.NotImport", "FileRule.OnlyImport", "FileRule.NotCall", "FileRule.HaveNoVarsExcept",
		"FileRule.AllowingVar", "FileRule.HaveNoInit", "FileRule.HaveNameMatching", "FileRule.Check",
		"Funcs", "Funcs.That", "Funcs.InPackage", "Funcs.AreExported", "Funcs.AllowEmpty", "Funcs.Must",
		"FuncRule", "FuncRule.HaveDocComment", "FuncRule.HaveNameMatching", "FuncRule.Check",
		"Types", "Types.That", "Types.InPackage", "Types.AreExported", "Types.AllowEmpty", "Types.Must",
		"TypeRule", "TypeRule.HaveDocComment", "TypeRule.HaveNameMatching", "TypeRule.Check",
		"Tests", "Tests.That", "Tests.InPackage", "Tests.AllowEmpty", "Tests.Must",
		"TestRule", "TestRule.HaveAAAMarkers", "TestRule.Check",
		"VarKind", "VarKind.String", "SentinelError", "CompiledRegexp", "Embedded",
	}

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
}

func Test_wmkhtyp9_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion tymcszy2 of ssca's interface decision states.
	code := ssca.Load(t, "./...")
	surface := []string{
		"Load",
		"Code", "Code.Packages", "Code.Files", "Code.Funcs", "Code.Types", "Code.Tests",
		"Packages", "Packages.That", "Packages.HaveImportPath", "Packages.HaveEachImportPath", "Packages.HaveNameSuffix",
		"Packages.AllowEmpty", "Packages.Must",
		"PackageRule", "PackageRule.NotImport", "PackageRule.OnlyImport", "PackageRule.NotCall",
		"PackageRule.HaveNoVarsExcept", "PackageRule.AllowingVar", "PackageRule.HaveNoInit",
		"PackageRule.HaveNameMatching", "PackageRule.ExportExactly", "PackageRule.Check",
		"Files", "Files.That", "Files.InPackage", "Files.AreTests", "Files.AreNotTests", "Files.AllowEmpty", "Files.Must",
		"FileRule", "FileRule.NotImport", "FileRule.OnlyImport", "FileRule.NotCall", "FileRule.HaveNoVarsExcept",
		"FileRule.AllowingVar", "FileRule.HaveNoInit", "FileRule.HaveNameMatching", "FileRule.Check",
		"Funcs", "Funcs.That", "Funcs.InPackage", "Funcs.AreExported", "Funcs.AllowEmpty", "Funcs.Must",
		"FuncRule", "FuncRule.HaveDocComment", "FuncRule.HaveNameMatching", "FuncRule.Check",
		"Types", "Types.That", "Types.InPackage", "Types.AreExported", "Types.AllowEmpty", "Types.Must",
		"TypeRule", "TypeRule.HaveDocComment", "TypeRule.HaveNameMatching", "TypeRule.Check",
		"Tests", "Tests.That", "Tests.InPackage", "Tests.AllowEmpty", "Tests.Must",
		"TestRule", "TestRule.HaveAAAMarkers", "TestRule.NotSkip", "TestRule.AllowingSkip", "TestRule.HaveOneAct",
		"TestRule.HaveAssertion", "TestRule.Check",
		"VarKind", "VarKind.String", "SentinelError", "CompiledRegexp", "Embedded",
	}

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
}

func Test_c94xvz7f_OwnExportedFuncsAreDocumented(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Funcs().That().AreExported().Must().HaveDocComment()

	// Assert
	rule.Check(t)
}

func Test_cr87mm5c_OwnExportedTypesAreDocumented(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Types().That().AreExported().Must().HaveDocComment()

	// Assert
	rule.Check(t)
}

func Test_ve34d8aj_OwnCodeCallsNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().NotCall("panic", "time.Now", "os.Getenv")

	// Assert
	rule.Check(t)
}

func Test_kdcv0ype_OwnCodeHasOnlyAllowedVarsAndTheCache(t *testing.T) {
	t.Parallel()
	// Arrange: internal/load's stdlibs, the standard-library cache, is the one var the rule allows
	// by name (nehegqjq); every other var must be a sentinel error or a compiled regexp.
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().HaveNoVarsExcept(ssca.SentinelError, ssca.CompiledRegexp).
		AllowingVar("10kpm/ssca/internal/load.stdlibs", "decision nehegqjq")

	// Assert
	rule.Check(t)
}

func Test_y38xrfqx_OwnCodeImportsOnlyTheStandardLibrary(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().OnlyImport("std", "10kpm/ssca/...")

	// Assert
	rule.Check(t)
}

func Test_xkh5tqss_OwnCodeStartsNoProcess(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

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
		{"10kpm/ssca/internal/model", []string{"go/ast", "go/token", "go/types", "maps", "slices"}},
		{"10kpm/ssca", []string{
			"cmp", "errors", "fmt", "go/ast", "go/token", "go/types", "path", "regexp", "slices", "strconv", "strings",
			"testing", "unicode", "10kpm/ssca/internal/load", "10kpm/ssca/internal/model",
		}},
		{"10kpm/ssca/internal/load", []string{"std", "10kpm/ssca/internal/model"}},
	}
	for _, tc := range cases {
		t.Run(tc.pkg, func(t *testing.T) {
			t.Parallel()
			// Arrange
			code := ssca.Load(t, "./...")

			// Act
			rule := code.Packages().That().HaveImportPath(tc.pkg).Must().OnlyImport(tc.allowed...)

			// Assert
			rule.Check(t)
		})
	}
}

func Test_cpzc07bh_OwnTestFilesImportOnlyTheStandardLibraryAndThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange: internal/load's in-package tests import the standard library alone, as every other
	// test file of ssca does besides 10kpm/ssca (nehegqjq).
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().That().AreTests().Must().OnlyImport("std", "10kpm/ssca").NotImport("reflect", "unsafe")

	// Assert
	rule.Check(t)
}

func Test_vnvj93hj_OwnCodeReadsNoClockEnvironmentOrGlobalRandomness(t *testing.T) {
	t.Parallel()
	// Arrange: the clock, the environment, and every top-level function of math/rand and
	// math/rand/v2 that draws from the global source; their constructors are not hidden inputs.
	code := ssca.Load(t, "./...")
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
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().NotCall("print", "println", "fmt.Print", "fmt.Printf", "fmt.Println", "os.Exit")

	// Assert
	rule.Check(t)
}

func Test_f0v7e3cw_OwnTestFilesDeclareNoVars(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().That().AreTests().Must().HaveNoVarsExcept()

	// Assert
	rule.Check(t)
}

func Test_zcjk9ags_ModelSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion y2s1zj1y states.
	code := ssca.Load(t, "./...")
	surface := []string{
		"Module", "Module.Fset", "Module.Packages", "Module.IsStandard", "NewModule",
		"Package", "Package.Path", "Package.Name", "Package.Files", "NewPackage",
		"File", "File.Name", "File.Syntax", "File.Info", "File.IsTest", "NewFile",
	}

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca/internal/model").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
}

func Test_tr5dhmbk_LoaderSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion s102j9fg states.
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca/internal/load").Must().ExportExactly("Load")

	// Assert
	rule.Check(t)
}

func Test_sq3q64p2_OwnPackageNamesAreOneLowerCaseWord(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Packages().Must().HaveNameMatching("^[a-z]+$")

	// Assert
	rule.Check(t)
}

func Test_vhz1ejj2_OwnFileNamesAreLowerCaseWords(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().HaveNameMatching(`^[a-z]+(_test)?\.go$`)

	// Assert
	rule.Check(t)
}

func Test_da43n3eq_OwnFuncNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Funcs().Must().HaveNameMatching("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_kfwsms5x_OwnTypeNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Types().Must().HaveNameMatching("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_vhwarqk2_OwnTestFilesLeaveDirectoryAndTemporaryFilesToTheTest(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().That().AreTests().Must().NotCall("os.Chdir", "os.Unsetenv", "os.Clearenv", "os.MkdirTemp")

	// Assert
	rule.Check(t)
}
