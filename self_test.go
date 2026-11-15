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
		"aaa", "calls", "docs", "exports", "init", "members", "names", "notimport", "onlyimport", "subtests", "table",
		"testcalls", "vars",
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

func Test_gptvta45_OwnTestsFollowTheTestRules(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Tests().Must().HaveIDInName().HaveAAAMarkers().HaveUniqueIDs()

	// Assert
	rule.Check(t)
}

func Test_ej3fva9v_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion tnrqct1t of ssca's interface decision states.
	code := ssca.Load(t, "./...")
	surface := []string{
		"Load",
		"Code", "Code.Packages", "Code.Files", "Code.Funcs", "Code.Types", "Code.Tests",
		"Packages", "Packages.That", "Packages.HaveImportPath", "Packages.HaveNameSuffix", "Packages.AllowEmpty",
		"Packages.Must",
		"PackageRule", "PackageRule.NotImport", "PackageRule.OnlyImport", "PackageRule.NotCall",
		"PackageRule.HaveNoVarsExcept", "PackageRule.HaveNameMatching", "PackageRule.ExportExactly", "PackageRule.Check",
		"Files", "Files.That", "Files.InPackage", "Files.AreTests", "Files.AreNotTests", "Files.AllowEmpty", "Files.Must",
		"FileRule", "FileRule.NotImport", "FileRule.OnlyImport", "FileRule.NotCall", "FileRule.HaveNoVarsExcept",
		"FileRule.HaveNameMatching", "FileRule.Check",
		"Funcs", "Funcs.That", "Funcs.InPackage", "Funcs.AreExported", "Funcs.AllowEmpty", "Funcs.Must",
		"FuncRule", "FuncRule.HaveDocComment", "FuncRule.HaveNameMatching", "FuncRule.Check",
		"Types", "Types.That", "Types.InPackage", "Types.AreExported", "Types.AllowEmpty", "Types.Must",
		"TypeRule", "TypeRule.HaveDocComment", "TypeRule.HaveNameMatching", "TypeRule.Check",
		"Tests", "Tests.That", "Tests.InPackage", "Tests.AllowEmpty", "Tests.Must",
		"TestRule", "TestRule.HaveIDInName", "TestRule.HaveAAAMarkers", "TestRule.HaveUniqueIDs", "TestRule.Check",
		"VarKind", "VarKind.String", "SentinelError", "CompiledRegexp", "Embedded",
	}

	// Act
	rule := code.Packages().That().HaveImportPath("10kpm/ssca").Must().ExportExactly(surface...)

	// Assert
	rule.Check(t)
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

func Test_s4jjg9ea_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion w44xy1ca of ssca's interface decision states.
	code := ssca.Load(t, "./...")
	surface := []string{
		"Load",
		"Code", "Code.Packages", "Code.Files", "Code.Funcs", "Code.Types", "Code.Tests",
		"Packages", "Packages.That", "Packages.HaveImportPath", "Packages.HaveNameSuffix", "Packages.AllowEmpty",
		"Packages.Must",
		"PackageRule", "PackageRule.NotImport", "PackageRule.OnlyImport", "PackageRule.NotCall",
		"PackageRule.HaveNoVarsExcept", "PackageRule.HaveNoInit", "PackageRule.HaveNameMatching",
		"PackageRule.ExportExactly", "PackageRule.Check",
		"Files", "Files.That", "Files.InPackage", "Files.AreTests", "Files.AreNotTests", "Files.AllowEmpty", "Files.Must",
		"FileRule", "FileRule.NotImport", "FileRule.OnlyImport", "FileRule.NotCall", "FileRule.HaveNoVarsExcept",
		"FileRule.HaveNoInit", "FileRule.HaveNameMatching", "FileRule.Check",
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

func Test_xjzekzvs_OwnCodeHasOnlyAllowedVars(t *testing.T) {
	t.Parallel()
	// Arrange
	code := ssca.Load(t, "./...")

	// Act
	rule := code.Files().Must().HaveNoVarsExcept(ssca.SentinelError, ssca.CompiledRegexp)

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
