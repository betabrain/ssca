package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The selection tests run on one fixture module, testdata/select, and list what a selection holds
// by a condition that every unit breaks: MatchName("^$").
//
// testdata/select holds the packages select/appcore, select/core, select/web and select/web/api;
// its root, the module's path select, holds none. core has an in-package test file, web an
// external one.

const selectFixture = "./testdata/select"

// selectCase is a case of a selection test: a rule, and what its Check reports.
type selectCase struct {
	name string
	rule checker
	want []string
}

// unmatched is what Check reports for an argument of At or Inside that matched nothing.
func unmatched(chain, step, path string) string {
	return "ssca: " + chain + ": " + step + `: path "` + path +
		`" matches no package of the selection, and a rule that names what it does not find proves less than it says`
}

// The units of testdata/select as MatchName("^$") reports them.
const (
	pkgAppcore = "ssca: testdata/select/appcore/appcore.go:1:1: package appcore: name does not match ^$ [MatchName]"
	pkgCore    = "ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [MatchName]"
	pkgAPI     = "ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [MatchName]"
	pkgWeb     = "ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [MatchName]"

	fileAppcore  = "ssca: testdata/select/appcore/appcore.go:1:1: file appcore.go: name does not match ^$ [MatchName]"
	fileCore     = "ssca: testdata/select/core/core.go:1:1: file core.go: name does not match ^$ [MatchName]"
	fileCoreTest = "ssca: testdata/select/core/core_test.go:1:1: file core_test.go: name does not match ^$ [MatchName]"
	fileAPI      = "ssca: testdata/select/web/api/api.go:1:1: file api.go: name does not match ^$ [MatchName]"
	fileWeb      = "ssca: testdata/select/web/web.go:1:1: file web.go: name does not match ^$ [MatchName]"
	fileWebTest  = "ssca: testdata/select/web/web_test.go:1:1: file web_test.go: name does not match ^$ [MatchName]"

	funcServe        = "ssca: testdata/select/appcore/appcore.go:4:6: function Serve: name does not match ^$ [MatchName]"
	funcRun          = "ssca: testdata/select/core/core.go:4:6: function Run: name does not match ^$ [MatchName]"
	funcHelper       = "ssca: testdata/select/core/core.go:6:6: function helper: name does not match ^$ [MatchName]"
	funcStart        = "ssca: testdata/select/core/core.go:12:15: method Engine.Start: name does not match ^$ [MatchName]"
	funcStop         = "ssca: testdata/select/core/core.go:14:18: method Engine.stop: name does not match ^$ [MatchName]"
	funcNext         = "ssca: testdata/select/core/core.go:19:14: method state.Next: name does not match ^$ [MatchName]"
	funcTestCore     = "ssca: testdata/select/core/core_test.go:5:6: function TestCore: name does not match ^$ [MatchName]"
	funcHelperInTest = "ssca: testdata/select/core/core_test.go:17:6: function helperInTest: name does not match ^$ [MatchName]"
	funcFuzzCore     = "ssca: testdata/select/core/core_test.go:21:6: function FuzzCore: name does not match ^$ [MatchName]"
	funcGet          = "ssca: testdata/select/web/api/api.go:4:6: function Get: name does not match ^$ [MatchName]"
	funcHandle       = "ssca: testdata/select/web/web.go:4:6: function Handle: name does not match ^$ [MatchName]"
	funcTestWeb      = "ssca: testdata/select/web/web_test.go:5:6: function TestWeb: name does not match ^$ [MatchName]"

	typeServer  = "ssca: testdata/select/appcore/appcore.go:7:6: type Server: name does not match ^$ [MatchName]"
	typeEngine  = "ssca: testdata/select/core/core.go:9:6: type Engine: name does not match ^$ [MatchName]"
	typeState   = "ssca: testdata/select/core/core.go:16:6: type state: name does not match ^$ [MatchName]"
	typeFixture = "ssca: testdata/select/core/core_test.go:19:6: type fixture: name does not match ^$ [MatchName]"
	typePage    = "ssca: testdata/select/web/web.go:7:6: type Page: name does not match ^$ [MatchName]"

	testCore = "ssca: testdata/select/core/core_test.go:5:6: test TestCore: name does not match ^$ [MatchName]"
	testFuzz = "ssca: testdata/select/core/core_test.go:21:6: test FuzzCore: name does not match ^$ [MatchName]"
	testWeb  = "ssca: testdata/select/web/web_test.go:5:6: test TestWeb: name does not match ^$ [MatchName]"
)

func Test_sts3w9pf1a_AtKeepsExactlyTheNamedPackages(t *testing.T) {
	t.Parallel()
	// Arrange: select/web/api lies below select/web; select/appcore only starts with core's letters
	// after select/.
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().At("select/core", "select/web").Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{pkgCore, pkgWeb})
}

func Test_gefxskp2c1_InsideKeepsEachNamedPackageAndThoseBelowIt(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	const letters = `Packages().Inside("select/app").AllowEmpty().Must().MatchName("^$")`
	cases := []selectCase{
		{"a package and the one below it", code.Packages().Inside("select/web").Must().MatchName("^$"), []string{pkgAPI, pkgWeb}},
		{"several paths", code.Packages().Inside("select/core", "select/web/api").Must().MatchName("^$"), []string{pkgCore, pkgAPI}},
		{"a path that shares letters only", code.Packages().Inside("select/app").AllowEmpty().Must().MatchName("^$"), []string{
			unmatched(letters, `Inside("select/app")`, "select/app"),
		}},
		{"the module's path, its root holding no package", code.Packages().Inside("select").Must().MatchName("^$"), []string{
			pkgAppcore, pkgCore, pkgAPI, pkgWeb,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_p347z3je1j_AtAndInsideFailOnAnArgumentThatMatchesNothing(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	const (
		two     = `Packages().At("select/core", "select/gone").Inside("select/app").AllowEmpty().Must().MatchName("^$")`
		before  = `Packages().NameEndsWith("core").At("select/core", "select/web").Must().MatchName("^$")`
		carried = `Packages().At("select/gone").Or(Packages().At("select/core")).Files().NonTest().Must().MatchName("^$")`
		operand = `Packages().At("select/core").Or(Packages().At("select/gone")).Tests().Must().MatchName("^$")`
		root    = `Packages().At("select").Must().MatchName("^$")`
		nothing = `Packages().At("select/gone").Must().MatchName("^$")`
	)
	cases := []selectCase{
		{"every argument matched", code.Packages().Inside("select/core", "select/web").At("select/core", "select/web/api").
			Must().MatchName("^$"), []string{pkgCore, pkgAPI}},
		{"two arguments matched nothing", code.Packages().At("select/core", "select/gone").Inside("select/app").AllowEmpty().
			Must().MatchName("^$"), []string{
			unmatched(two, `At("select/core", "select/gone")`, "select/gone"),
			unmatched(two, `Inside("select/app")`, "select/app"),
		}},
		{"a package the selection before left out", code.Packages().NameEndsWith("core").At("select/core", "select/web").
			Must().MatchName("^$"), []string{
			unmatched(before, `At("select/core", "select/web")`, "select/web"),
		}},
		{"carried through a set operation and steps down", code.Packages().At("select/gone").Or(code.Packages().At("select/core")).
			Files().NonTest().Must().MatchName("^$"), []string{
			unmatched(carried, `At("select/gone")`, "select/gone"),
		}},
		{"in an operand", code.Packages().At("select/core").Or(code.Packages().At("select/gone")).Tests().Must().MatchName("^$"), []string{
			unmatched(operand, `At("select/gone")`, "select/gone"),
		}},
		{"the module's path, its root holding no package", code.Packages().At("select").Must().MatchName("^$"), []string{
			unmatched(root, `At("select")`, "select"),
		}},
		{"nothing matched at all", code.Packages().At("select/gone").Must().MatchName("^$"), []string{
			unmatched(nothing, `At("select/gone")`, "select/gone"),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_js99yh7spe_AtAndInsideMatchOnlyTheModulesOwnPackages(t *testing.T) {
	t.Parallel()
	// The loaded packages are the module's own, so neither a package of the standard library nor
	// std, the standard library, matches one of them.
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"At fmt", code.Packages().At("fmt").Must().MatchName("^$"), []string{
			unmatched(`Packages().At("fmt").Must().MatchName("^$")`, `At("fmt")`, "fmt"),
		}},
		{"At std", code.Packages().At("std").Must().MatchName("^$"), []string{
			unmatched(`Packages().At("std").Must().MatchName("^$")`, `At("std")`, "std"),
		}},
		{"Inside std", code.Packages().Inside("std").Must().MatchName("^$"), []string{
			unmatched(`Packages().Inside("std").Must().MatchName("^$")`, `Inside("std")`, "std"),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_j5jmjn7bnt_AtAndInsideTakePathsNotPatterns(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))
	const chain = `ssca: Packages().At("select/...").Inside("select/web/...").At().Inside().At("./trace", "os ", "a//b").Must().MatchName("^$"): `

	// Act
	code.Packages().At("select/...").Inside("select/web/...").At().Inside().At("./trace", "os ", "a//b").Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		chain + `At("select/..."): "select/..." is a pattern, and At takes a path: Inside("select") keeps select and every package below it`,
		chain + `Inside("select/web/..."): "select/web/..." is a pattern, and Inside takes a path: Inside("select/web") keeps select/web and every package below it`,
		chain + "At(): no path",
		chain + "Inside(): no path",
		chain + `At("./trace", "os ", "a//b"): invalid path "./trace"`,
		chain + `At("./trace", "os ", "a//b"): invalid path "os "`,
		chain + `At("./trace", "os ", "a//b"): invalid path "a//b"`,
	})
}

func Test_a19bzsrm8p_FilesHoldEveryFileOfTheSelectedPackages(t *testing.T) {
	t.Parallel()
	// Arrange: core's test file is of package core, web's of package web_test.
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().At("select/core", "select/web").Files().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{fileCore, fileCoreTest, fileWeb, fileWebTest})
}

func Test_a19bzsrm8p_FuncsHoldEveryFunctionOfTheSelectedFiles(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	all := []string{funcRun, funcHelper, funcStart, funcStop, funcNext, funcTestCore, funcHelperInTest, funcFuzzCore}
	cases := []selectCase{
		{"through Files", code.Packages().At("select/core").Files().Funcs().Must().MatchName("^$"), all},
		{"Files skipped", code.Packages().At("select/core").Funcs().Must().MatchName("^$"), all},
		{"of the selected files", code.Packages().At("select/core").Files().Test().Funcs().Must().MatchName("^$"), []string{
			funcTestCore, funcHelperInTest, funcFuzzCore,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_a19bzsrm8p_TypesHoldEveryTypeOfTheSelectedFiles(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	all := []string{typeEngine, typeState, typeFixture}
	cases := []selectCase{
		{"through Files", code.Packages().At("select/core").Files().Types().Must().MatchName("^$"), all},
		{"Files skipped", code.Packages().At("select/core").Types().Must().MatchName("^$"), all},
		{"of the selected files", code.Packages().At("select/core").Files().NonTest().Types().Must().MatchName("^$"), []string{
			typeEngine, typeState,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_a19bzsrm8p_TestsHoldEveryTestOfTheSelectedFiles(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	all := []string{testCore, testFuzz, testWeb}
	cases := []selectCase{
		{"through Files", code.Packages().At("select/core", "select/web").Files().Tests().Must().MatchName("^$"), all},
		{"Files skipped", code.Packages().At("select/core", "select/web").Tests().Must().MatchName("^$"), all},
		{"of the selected files", code.Packages().At("select/core", "select/web").Files().NameStartsWith("web").Tests().
			Must().MatchName("^$"), []string{testWeb}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_jd0sg179b4_FuncsStartFromEveryFile(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Funcs().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		funcServe, funcRun, funcHelper, funcStart, funcStop, funcNext, funcTestCore, funcHelperInTest, funcFuzzCore,
		funcGet, funcHandle, funcTestWeb,
	})
}

func Test_jd0sg179b4_TypesStartFromEveryFile(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Types().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{typeServer, typeEngine, typeState, typeFixture, typePage})
}

func Test_xhjz3hydpy_TestKeepsTestFilesAndWhatTheyDeclare(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"files", code.Files().Test().Must().MatchName("^$"), []string{fileCoreTest, fileWebTest}},
		{"funcs", code.Funcs().Test().Must().MatchName("^$"), []string{funcTestCore, funcHelperInTest, funcFuzzCore, funcTestWeb}},
		{"types", code.Types().Test().Must().MatchName("^$"), []string{typeFixture}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_xhjz3hydpy_NonTestKeepsTheOthers(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"files", code.Files().NonTest().Must().MatchName("^$"), []string{fileAppcore, fileCore, fileAPI, fileWeb}},
		{"funcs", code.Funcs().NonTest().Must().MatchName("^$"), []string{
			funcServe, funcRun, funcHelper, funcStart, funcStop, funcNext, funcGet, funcHandle,
		}},
		{"types", code.Types().NonTest().Must().MatchName("^$"), []string{typeServer, typeEngine, typeState, typePage}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_y1z5j5g47n_ExportedKeepsExportedFuncs(t *testing.T) {
	t.Parallel()
	// Arrange: state.Next has an exported name on an unexported receiver.
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Funcs().Exported().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{funcServe, funcRun, funcStart, funcTestCore, funcFuzzCore, funcGet, funcHandle, funcTestWeb})
}

func Test_y1z5j5g47n_ExportedReadsAliasReceivers(t *testing.T) {
	t.Parallel()
	// Arrange: Close is declared on alias, an unexported alias of the exported T, and Peek on Shown,
	// an exported alias of the unexported hidden, and Show on Shown in parentheses; hide is declared on
	// hidden itself.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module aliasrecv\n\ngo 1.27\n",
		"a.go": "package aliasrecv\n\n// T is a type.\ntype T struct{}\n\ntype alias = T\n\n// Close closes.\nfunc (alias) Close() {}\n\n" +
			"type hidden struct{}\n\n// Shown shows hidden.\ntype Shown = hidden\n\n// Peek peeks.\nfunc (Shown) Peek() {}\n\nfunc (hidden) Hide() {}\n\n" +
			"// Show shows.\nfunc (s (Shown)) Show() {}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Funcs().Exported().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:9:14: method T.Close: name does not match ^$ [MatchName]",
		"/a.go:17:14: method hidden.Peek: name does not match ^$ [MatchName]",
		"/a.go:22:18: method hidden.Show: name does not match ^$ [MatchName]",
	})
}

func Test_y1z5j5g47n_ExportedKeepsExportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Types().Exported().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{typeServer, typeEngine, typePage})
}

func Test_y1z5j5g47n_UnexportedKeepsTheOthers(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"funcs", code.Funcs().Unexported().Must().MatchName("^$"), []string{funcHelper, funcStop, funcNext, funcHelperInTest}},
		{"types", code.Types().Unexported().Must().MatchName("^$"), []string{typeState, typeFixture}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_nycwymx31r_NameSelectorsKeepByTheUnitsName(t *testing.T) {
	t.Parallel()
	// A package by its name, not its path (api lies in select/web/api); a file by its base name; a
	// method by its own name, not Type.Method.
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"packages ending", code.Packages().NameEndsWith("core").Must().MatchName("^$"), []string{pkgAppcore, pkgCore}},
		{"packages starting", code.Packages().NameStartsWith("a", "w").Must().MatchName("^$"), []string{pkgAppcore, pkgAPI, pkgWeb}},
		{"packages containing", code.Packages().NameContains("pc").Must().MatchName("^$"), []string{pkgAppcore}},
		{"packages matching", code.Packages().NameMatches("^c", "^w").Must().MatchName("^$"), []string{pkgCore, pkgWeb}},
		{"files ending", code.Files().NameEndsWith("_test.go").Must().MatchName("^$"), []string{fileCoreTest, fileWebTest}},
		{"files starting", code.Files().NameStartsWith("core").Must().MatchName("^$"), []string{fileCore, fileCoreTest}},
		{"funcs starting", code.Funcs().NameStartsWith("S").Must().MatchName("^$"), []string{funcServe, funcStart}},
		{"funcs matching", code.Funcs().NameMatches("^(Start|Next)$").Must().MatchName("^$"), []string{funcStart, funcNext}},
		{"types containing", code.Types().NameContains("ngi").Must().MatchName("^$"), []string{typeEngine}},
		{"tests starting", code.Tests().NameStartsWith("Fuzz").Must().MatchName("^$"), []string{testFuzz}},
		{"tests ending", code.Tests().NameEndsWith("Web").Must().MatchName("^$"), []string{testWeb}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_z75cyt7694_NameSelectorsFailNothingOfTheirOwn(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	const invalid = `ssca: Funcs().NameStartsWith().NameEndsWith("").NameContains("a", "").NameMatches("(").NameMatches().Must().MatchName("^$"): `
	cases := []selectCase{
		{"a string that matches nothing", code.Packages().NameStartsWith("Zz").Must().MatchName("^$"), []string{
			`ssca: Packages().NameStartsWith("Zz").Must().MatchName("^$"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
		{"a string that matches nothing, allowed", code.Packages().NameStartsWith("Zz").AllowEmpty().Must().MatchName("^$"), nil},
		{"one of several strings", code.Files().NameContains("zz", "api").Must().MatchName("^$"), []string{fileAPI}},
		{"invalid arguments", code.Funcs().NameStartsWith().NameEndsWith("").NameContains("a", "").NameMatches("(").NameMatches().
			Must().MatchName("^$"), []string{
			invalid + "NameStartsWith(): no string",
			invalid + `NameEndsWith(""): an empty string`,
			invalid + `NameContains("a", ""): an empty string`,
			invalid + "NameMatches(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
			invalid + "NameMatches(): no string",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_fdy67rb8e8_SetOperationsCombineSelectionsOfOneKind(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	cases := []selectCase{
		{"Or", code.Packages().At("select/core").Or(code.Packages().At("select/web")).Must().MatchName("^$"), []string{pkgCore, pkgWeb}},
		{"Or of a unit in both", code.Packages().Inside("select/web").Or(code.Packages().At("select/web", "select/core")).
			Must().MatchName("^$"), []string{pkgCore, pkgAPI, pkgWeb}},
		{"And", code.Packages().Inside("select/web").And(code.Packages().NameEndsWith("b")).Must().MatchName("^$"), []string{pkgWeb}},
		{"Except", code.Packages().Except(code.Packages().Inside("select/web")).Must().MatchName("^$"), []string{pkgAppcore, pkgCore}},
		{"Or of files", code.Files().Test().Or(code.Files().NameStartsWith("core")).Must().MatchName("^$"), []string{
			fileCore, fileCoreTest, fileWebTest,
		}},
		{"And of funcs", code.Funcs().Exported().And(code.Funcs().Test()).Must().MatchName("^$"), []string{
			funcTestCore, funcFuzzCore, funcTestWeb,
		}},
		{"Except of types", code.Types().Except(code.Types().Exported()).Must().MatchName("^$"), []string{typeState, typeFixture}},
		{"Or of tests", code.Tests().NameStartsWith("Fuzz").Or(code.Tests().NameEndsWith("Web")).Must().MatchName("^$"), []string{
			testFuzz, testWeb,
		}},
		{"Or with an empty operand", code.Packages().At("select/core").Or(code.Packages().NameStartsWith("Zz")).Must().MatchName("^$"), []string{
			pkgCore,
		}},
		{"And of no unit in common", code.Packages().At("select/core").And(code.Packages().At("select/web")).Must().MatchName("^$"), []string{
			`ssca: Packages().At("select/core").And(Packages().At("select/web")).Must().MatchName("^$"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
