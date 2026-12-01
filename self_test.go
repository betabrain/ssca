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

func Test_yszvae8e23_OnlyTheLoaderTouchesTheFileSystem(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca", "d9s.ch/golang-stack/ssca/internal/model").
		Must().NotImport("os", "io/fs", "os/exec", "go/build", "net/...")

	// Assert
	rule.Check(t)
}

func Test_jabtfcew4q_NoFileImportsC(t *testing.T) {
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

func Test_deqbvzemtf_LoadOfSscaRefusesNothingButTheCacheItOptsOutOf(t *testing.T) {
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

func Test_hzhh1m1hft_EveryConditionFixtureHasGoodAndBad(t *testing.T) {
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

func Test_a3kcs6p7s8_OwnTestFilesCallNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotCall("time.Sleep", "os.Setenv", "os.TempDir", "reflect.DeepEqual")

	// Assert
	rule.Check(t)
}

func Test_bbf3vc2wkv_OwnSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion bbf3vc2wkv of ssca's interface decision states.
	code := own(t)
	surface := []string{
		"Load", "Option", "Module", "Build", "OptOut", "Markers", "LoadError", "LoadError.Error", "LoadError.Problems",
		"Default", "Default.String", "Plugin", "Templates", "Skip", "Fallthrough", "NakedReturn", "Goto", "PackageVar", "Init", "DocComment", "Ignored", "Unsafe",
		"Convention", "Convention.String", "ArrangeActAssert", "GivenWhenThen",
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

func Test_kac8p0rvwd_OwnCodeCallsNoForbiddenFunctions(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotCall("panic", "time.Now", "os.Getenv")

	// Assert
	rule.Check(t)
}

func Test_x4n25dncgq_OwnCodeImportsOnlyTheStandardLibrary(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().OnlyImport("std", "d9s.ch/golang-stack/ssca/...")

	// Assert
	rule.Check(t)
}

func Test_qf96vxk3hd_OwnCodeStartsNoProcess(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotImport("os/exec")

	// Assert
	rule.Check(t)
}

func Test_fsm97vxvz4_EachPackageImportsOnlyItsListedPackagesUnicodeIncluded(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pkg     string
		allowed []string
	}{
		{"d9s.ch/golang-stack/ssca/internal/model", []string{"go/ast", "go/token", "go/types", "maps", "slices"}},
		{"d9s.ch/golang-stack/ssca", []string{
			"cmp", "errors", "fmt", "go/ast", "go/token", "go/types", "path", "regexp", "slices", "strconv", "strings",
			"testing", "unicode", "d9s.ch/golang-stack/ssca/internal/engine/chain", "d9s.ch/golang-stack/ssca/internal/engine/rules",
			"d9s.ch/golang-stack/ssca/internal/engine/arch", "d9s.ch/golang-stack/ssca/internal/load", "d9s.ch/golang-stack/ssca/internal/model",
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

func Test_nr4cz98y40_OwnTestFilesImportOnlyTheStandardLibraryAndThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange: internal/load's in-package tests import the standard library alone, as every other
	// test file of ssca does besides d9s.ch/golang-stack/ssca (spec ADR-0004).
	code := own(t)

	// Act
	rule := code.Files().Test().Must().OnlyImport("std", "d9s.ch/golang-stack/ssca").NotImport("reflect", "unsafe")

	// Assert
	rule.Check(t)
}

func Test_ymrdty3he7_OwnCodeReadsNoClockEnvironmentOrGlobalRandomness(t *testing.T) {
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

func Test_y0y2htrz1x_OwnCodeNeitherPrintsNorExits(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().NotCall("print", "println", "fmt.Print", "fmt.Printf", "fmt.Println", "os.Exit")

	// Assert
	rule.Check(t)
}

func Test_x10pzqw39k_ModelSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion x10pzqw39k states.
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

func Test_y1x5nfhs8a_LoaderSurfaceIsTheDecidedOne(t *testing.T) {
	t.Parallel()
	// Arrange: the surface criterion y1x5nfhs8a states.
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/load").Must().ExportExactly("Load", "Config", "NewConfig", "Refusal", "Refusal.Text", "Refusal.Rule", "Refusal.Scope", "Refusal.Markers",
		"OptOut", "OptOut.Rule", "OptOut.Scope", "OptOut.Paths", "OptOut.Text")

	// Assert
	rule.Check(t)
}

func Test_mfs09jx8ea_OwnPackageNamesAreOneLowerCaseWord(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().Must().MatchName("^[a-z]+$")

	// Assert
	rule.Check(t)
}

func Test_mfs09jx8ea_OwnFileNamesAreLowerCaseWords(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Must().MatchName(`^[a-z]+(_test)?\.go$`)

	// Assert
	rule.Check(t)
}

func Test_mfs09jx8ea_OwnFuncNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Must().MatchName("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_mfs09jx8ea_OwnTypeNamesAreMixedCaps(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().Must().MatchName("^[A-Za-z][A-Za-z0-9]*$")

	// Assert
	rule.Check(t)
}

func Test_b192xgbmw5_OwnTestFilesLeaveDirectoryAndTemporaryFilesToTheTest(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotCall("os.Chdir", "os.Unsetenv", "os.Clearenv", "os.MkdirTemp")

	// Assert
	rule.Check(t)
}

func Test_es0jtr0b7g_TheModelImportsNeitherTheLoaderNorThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca", "d9s.ch/golang-stack/ssca/internal/load").
		Must().NotBeImportedBy(code.Packages().At("d9s.ch/golang-stack/ssca/internal/model"))

	// Assert
	rule.Check(t)
}

func Test_es0jtr0b7g_OnlyThePublicPackageImportsTheLoader(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/load").Must().OnlyBeImportedBy(code.Packages().At("d9s.ch/golang-stack/ssca"))

	// Assert
	rule.Check(t)
}

func Test_xbgws5k30t_OwnPackagesReferenceNeitherArgumentsNorStandardStreams(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().Must().NotReference("os.Args", "os.Stdin", "os.Stdout", "os.Stderr")

	// Assert
	rule.Check(t)
}

func Test_xbgws5k30t_OwnTestFilesReferenceNeitherArgumentsNorStandardStreams(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Files().Test().Must().NotReference("os.Args", "os.Stdin", "os.Stdout", "os.Stderr")

	// Assert
	rule.Check(t)
}

func Test_czqsgmddj8_OwnFunctionsRecoverFromNothing(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Must().NotCall("recover")

	// Assert
	rule.Check(t)
}

func Test_b1h4hqdx75_OnlyTheConfigurationsContextReadsTheDefaultBuildContext(t *testing.T) {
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

func Test_mer9f1wmba_OwnConstructorsLieInTheInternalPackages(t *testing.T) {
	t.Parallel()
	// Arrange: the public package has no constructor; Load is the one way to a Code.
	code := own(t)

	// Act
	rule := code.Funcs().NonTest().Exported().NameStartsWith("New").Must().BeInside("d9s.ch/golang-stack/ssca/internal")

	// Assert
	rule.Check(t)
}

func Test_c31mhbkypg_OwnErrorTypesLieInThePublicPackage(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().Implementing("error").Must().BeInside("d9s.ch/golang-stack/ssca")

	// Assert
	rule.Check(t)
}

func Test_c31mhbkypg_OwnTypesNamedErrorImplementError(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Types().NonTest().NameEndsWith("Error").Must().Implement("error")

	// Assert
	rule.Check(t)
}

func Test_wyby9psrnb_ModelTypesAreNeitherErrorsNorStringers(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At("d9s.ch/golang-stack/ssca/internal/model").Types().Must().NotImplement("error").NotImplement("fmt.Stringer")

	// Assert
	rule.Check(t)
}

// ssca's own areas (spec ADR-0019): the public package over the engine, whose packages are areas
// nested in it, the loader and the model.

const (
	sscaPath   = "d9s.ch/golang-stack/ssca"
	enginePath = sscaPath + "/internal/engine"
	loaderPath = sscaPath + "/internal/load"
	modelPath  = sscaPath + "/internal/model"
)

// ownAreas declares ssca's areas with their surfaces, each granted by grant to the areas named;
// the model's surface is public.
func ownAreas(code ssca.Code, grant func(s ssca.AreaSurface, names ...string) ssca.AreaSurface) []ssca.Area {
	at := func(path string) ssca.Packages { return code.Packages().At(path) }
	return []ssca.Area{
		code.Area("api", at(sscaPath)),
		code.Area("engine", code.Packages().Inside(enginePath), grant(ssca.Surface("api", code.Packages().Inside(enginePath)), "api")),
		code.Area("chain", at(enginePath+"/chain"), grant(ssca.Surface("chain", at(enginePath+"/chain")), "api", "rules", "arch")),
		code.Area("rules", at(enginePath+"/rules"), grant(ssca.Surface("rules", at(enginePath+"/rules")), "api", "arch")),
		code.Area("arch", at(enginePath+"/arch"), grant(ssca.Surface("arch", at(enginePath+"/arch")), "api")),
		code.Area("load", at(loaderPath), grant(ssca.Surface("loader", at(loaderPath)), "api")),
		code.Area("model", at(modelPath), ssca.Surface("model", at(modelPath)).Public()),
	}
}

func Test_cgjcahjq3f_OwnAreasHoldEveryReferenceToTheirSurfaces(t *testing.T) {
	t.Parallel()
	// Arrange: the grants the decision states.
	code := own(t)
	areas := ownAreas(code, ssca.AreaSurface.For)

	// Act
	rule := code.Areas(areas...)

	// Assert
	rule.Check(t)
}

func Test_theag559my_EveryOwnPackageLiesInAnArea(t *testing.T) {
	t.Parallel()
	// Arrange: no package is named "", so the condition reports every package the areas leave out.
	code := own(t)
	declared := code.Packages().At(sscaPath, enginePath+"/chain", enginePath+"/rules", enginePath+"/arch", loaderPath, modelPath)

	// Act
	rule := code.Packages().Except(declared).AllowEmpty().Must().MatchName("^$")

	// Assert
	rule.Check(t)
}

func Test_zv0qc6ttty_NoTwoOwnSiblingAreasReachEachOther(t *testing.T) {
	t.Parallel()
	// Arrange: every surface public, so that the rule refuses no reference by its grants and only
	// a cycle, or a package in no area, fails it.
	code := own(t)
	areas := ownAreas(code, func(s ssca.AreaSurface, _ ...string) ssca.AreaSurface { return s.Public() })

	// Act
	rule := code.Areas(areas...)

	// Assert
	rule.Check(t)
}

func Test_sx7qd01vk4_ThePublicPackageImportsOnlyWhatItDelegatesTo(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At(sscaPath).Must().OnlyImport("testing", enginePath+"/chain", enginePath+"/rules", enginePath+"/arch", loaderPath, modelPath)

	// Assert
	rule.Check(t)
}

func Test_q8n7z26703_ThePublicPackageDeclaresNoHelper(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().At(sscaPath).Funcs().NonTest().Unexported().Must().MatchName("^engine$")

	// Assert
	rule.Check(t)
}

func Test_sb4wmv433h_EachEnginePackageIsImportedByItsGranteesAlone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pkg       string
		importers []string
	}{
		{enginePath + "/chain", []string{sscaPath, enginePath + "/rules", enginePath + "/arch"}},
		{enginePath + "/rules", []string{sscaPath, enginePath + "/arch"}},
		{enginePath + "/arch", []string{sscaPath}},
	}
	for _, tc := range cases {
		t.Run(tc.pkg, func(t *testing.T) {
			t.Parallel()
			// Arrange
			code := own(t)

			// Act
			rule := code.Packages().At(tc.pkg).Must().OnlyBeImportedBy(code.Packages().At(tc.importers...))

			// Assert
			rule.Check(t)
		})
	}
}

func Test_rpc6qdqykp_TheEngineImportsNeitherTheFileSystemNorTheLoader(t *testing.T) {
	t.Parallel()
	// Arrange
	code := own(t)

	// Act
	rule := code.Packages().Inside(enginePath).Must().OnlyImport("std", enginePath+"/...", modelPath).
		NotImport("os", "io/fs", "os/exec", "go/build", "net/...")

	// Assert
	rule.Check(t)
}
