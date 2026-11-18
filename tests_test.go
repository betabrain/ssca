package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

func Test_gy5gc35w_TestsSelectsTestAndFuzzFunctions(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/tests holds TestMain, a benchmark, an example, helpers, a method, names
	// whose rest starts with a lower-case letter (Testlower, Testzed, Testaé), functions of the
	// wrong shape (a parameter of another type, two parameters, a result, type parameters,
	// testing.T by value, a fuzz target taking *testing.T, a pointer to a local T, to error and to
	// a slice), and a test function in a non-test file. TestÄrger is a test: Ä is upper case. The
	// tests carry the markers, so that the module loads, and no name matches ^$.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/tests"))

	// Act
	code.Tests().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/tests/a_test.go:9:6: test TestPlain: name does not match ^$ [MatchName]",
		"ssca: testdata/tests/a_test.go:21:6: test Test: name does not match ^$ [MatchName]",
		"ssca: testdata/tests/a_test.go:35:6: test FuzzThing: name does not match ^$ [MatchName]",
		"ssca: testdata/tests/a_test.go:67:6: test TestÄrger: name does not match ^$ [MatchName]",
	})
}

func Test_xc1y668x_TestsLeavesOutTestsWithoutABody(t *testing.T) {
	t.Parallel()
	// Arrange: TestNoBody is declared without a body, as one a //go:wasmimport directive imports,
	// the one function without a body a load holds.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module nobody\n\ngo 1.27\n",
		"a_test.go": "package nobody\n\nimport \"testing\"\n\n//go:wasmimport env nobody\nfunc TestNoBody(t *testing.T)\n\n" +
			"func TestWithBody(t *testing.T) {\n" + shaped("") + "}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Tests().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{"/a_test.go:8:6: test TestWithBody: name does not match ^$ [MatchName]"})
}

func Test_demdvhpc_LoadRefusesTestsWithoutTheirMarkersInOrder(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/aaa/bad", []string{
			"testdata/conditions/aaa/bad/aaa_test.go:5:6: test Test_aaaaaaaa_Missing: no // Act marker [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:5:6: test Test_aaaaaaaa_Missing: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/aaa/bad/aaa_test.go:5:6: test Test_aaaaaaaa_Missing: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/aaa/bad/aaa_test.go:14:6: test Test_bbbbbbbb_Twice: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/aaa/bad/aaa_test.go:14:6: test Test_bbbbbbbb_Twice: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/aaa/bad/aaa_test.go:16:2: test Test_bbbbbbbb_Twice: // Arrange more than once [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:25:6: test Test_cccccccc_Order: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/aaa/bad/aaa_test.go:25:6: test Test_cccccccc_Order: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/aaa/bad/aaa_test.go:28:2: test Test_cccccccc_Order: // Arrange after // Act [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Arrange marker [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Act marker [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Assert marker [AAAMarkers]",
			"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/aaa/bad/aaa_test.go:37:6: test Test_eeeeeeee_Late: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/aaa/bad/aaa_test.go:37:6: test Test_eeeeeeee_Late: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/aaa/bad/aaa_test.go:43:2: test Test_eeeeeeee_Late: // Act after // Assert [AAAMarkers]",
		}},
		{"good", "./testdata/conditions/aaa/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_yvmam7f1_LoadRefusesMarkersOutsideTheCaseLiterals(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/table/bad", []string{
			"testdata/conditions/table/bad/table_test.go:6:2: test Test_aaaaaaaa_ActOutside: // Arrange outside the t.Run literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:9:3: test Test_aaaaaaaa_ActOutside: // Act outside the t.Run literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:11:17: test Test_aaaaaaaa_ActOutside: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:11:17: test Test_aaaaaaaa_ActOutside: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/table/bad/table_test.go:21:2: test Fuzz_bbbbbbbb_AssertOutside: // Arrange outside the f.Fuzz literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:24:9: test Fuzz_bbbbbbbb_AssertOutside: no Act phase to judge in the f.Fuzz literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:24:9: test Fuzz_bbbbbbbb_AssertOutside: no Assert phase to judge in the f.Fuzz literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/table/bad/table_test.go:28:2: test Fuzz_bbbbbbbb_AssertOutside: // Assert outside the f.Fuzz literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:33:2: test Test_cccccccc_ArrangeOutside: // Arrange outside the t.Run literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:36:17: test Test_cccccccc_ArrangeOutside: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:36:17: test Test_cccccccc_ArrangeOutside: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/table/bad/table_test.go:48:2: test Test_dddddddd_RunInsideOtherCalls: // Arrange outside the t.Run literal [AAAMarkers]",
			"testdata/conditions/table/bad/table_test.go:51:38: test Test_dddddddd_RunInsideOtherCalls: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:51:38: test Test_dddddddd_RunInsideOtherCalls: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/table/bad/table_test.go:60:42: test Test_dddddddd_RunInsideOtherCalls: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:60:42: test Test_dddddddd_RunInsideOtherCalls: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/table/bad/table_test.go:66:34: test Test_dddddddd_RunInsideOtherCalls: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/table/bad/table_test.go:66:34: test Test_dddddddd_RunInsideOtherCalls: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
		}},
		{"good", "./testdata/conditions/table/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_xy4pfscg_LoadJudgesTheMarkersOfEachCaseLiteral(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/subtests/bad", []string{
			"testdata/conditions/subtests/bad/subtests_test.go:15:18: test Test_aaaaaaaa_SecondUnmarked: no // Arrange marker in the t.Run literal [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:15:18: test Test_aaaaaaaa_SecondUnmarked: no // Act marker in the t.Run literal [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:15:18: test Test_aaaaaaaa_SecondUnmarked: no // Assert marker in the t.Run literal [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:15:18: test Test_aaaaaaaa_SecondUnmarked: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/subtests/bad/subtests_test.go:15:18: test Test_aaaaaaaa_SecondUnmarked: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/subtests/bad/subtests_test.go:21:16: test Test_bbbbbbbb_Twice: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/subtests/bad/subtests_test.go:21:16: test Test_bbbbbbbb_Twice: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/subtests/bad/subtests_test.go:25:3: test Test_bbbbbbbb_Twice: // Act more than once [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:44:18: test Test_cccccccc_Order: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/subtests/bad/subtests_test.go:44:18: test Test_cccccccc_Order: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/subtests/bad/subtests_test.go:47:3: test Test_cccccccc_Order: // Arrange after // Act [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:56:17: test Test_dddddddd_NestedSplit: no Act phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/subtests/bad/subtests_test.go:56:17: test Test_dddddddd_NestedSplit: no Assert phase to judge in the t.Run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/subtests/bad/subtests_test.go:67:4: test Test_dddddddd_NestedSplit: // Act more than once [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:69:4: test Test_dddddddd_NestedSplit: // Assert more than once [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:79:9: test Fuzz_eeeeeeee_Missing: no // Arrange marker in the f.Fuzz literal [AAAMarkers]",
			"testdata/conditions/subtests/bad/subtests_test.go:79:9: test Fuzz_eeeeeeee_Missing: no Act phase to judge in the f.Fuzz literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/subtests/bad/subtests_test.go:79:9: test Fuzz_eeeeeeee_Missing: no Assert phase to judge in the f.Fuzz literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
		}},
		{"good", "./testdata/conditions/subtests/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_dfk611fv_TestsJudgesLowerCaseByTheFirstRune(t *testing.T) {
	t.Parallel()
	// Arrange: é is a lower-case letter outside ASCII, so go test does not run Testé; É is upper
	// case, so it runs TestÉtat, which carries the markers.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module runes\n\ngo 1.27\n",
		"a_test.go": "package runes\n\nimport \"testing\"\n\nfunc Testé(t *testing.T) {}\n\n" +
			"func TestÉtat(t *testing.T) {\n" + shaped("") + "}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Tests().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{"/a_test.go:7:6: test TestÉtat: name does not match ^$ [MatchName]"})
}

func Test_rz1fpv4e_LoadJudgesCasesRunThroughHelpers(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/helpers runs subtests through helpers of its package: run passes its
	// literal to t.Run, wrapped calls it inside a t.Run literal, through hands it to run, and the
	// method each passes it to t.Run; direct calls its literal itself, so that is no case. A t.Run in
	// a literal that run runs belongs to that literal, and a function without a body runs no case.

	// Act
	_, err := ssca.Load(ssca.Module("./testdata/helpers"))

	// Assert
	wantProblems(t, err, []string{
		"testdata/helpers/h_test.go:65:16: test Test_bbbbbbbb_HelperCaseMissesAMarker: no // Assert marker in the run literal [AAAMarkers]",
		"testdata/helpers/h_test.go:65:16: test Test_bbbbbbbb_HelperCaseMissesAMarker: no Act phase to judge in the run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
		"testdata/helpers/h_test.go:65:16: test Test_bbbbbbbb_HelperCaseMissesAMarker: no Assert phase to judge in the run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
		"testdata/helpers/h_test.go:73:2: test Test_cccccccc_MarkerOutsideAHelperCase: // Arrange outside the run literal [AAAMarkers]",
		"testdata/helpers/h_test.go:74:16: test Test_cccccccc_MarkerOutsideAHelperCase: no Act phase to judge in the run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
		"testdata/helpers/h_test.go:74:16: test Test_cccccccc_MarkerOutsideAHelperCase: no Assert phase to judge in the run literal: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
	})
}

func Test_ev4mprty_NotSkipReportsSkipsOfTestsAndTheirHelpers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/skip/bad", []string{
			"ssca: testdata/conditions/skip/bad/skip_test.go:7:2: test Test_aaaaaaaa_Direct skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:20:2: test Test_bbbbbbbb_Formatted skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:60:3: test Test_eeeeeeee_InCase skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:89:33: test Test_cccccccc_ThroughHelpers skips in skip.requireIt [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:89:33: test Test_dddddddd_SameHelper skips in skip.requireIt [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:94:27: test Test_ffffffff_Method skips in skip.fixture.need [NotSkip]",
		}},
		{"good", "./testdata/conditions/skip/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Tests().Must().NotSkip().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_ksb5kgxa_AllowingSkipAllowsOneFunctionsSkips(t *testing.T) {
	t.Parallel()
	const bad = "./testdata/conditions/skip/bad"
	const chain = `ssca: Tests().Must().NotSkip()`
	cases := []struct {
		name   string
		module string
		rule   func(ssca.Code) ssca.TestRule
		want   []string
	}{
		{"allowed helper and method", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("skip.requireIt", "the tool").AllowingSkip("skip.fixture.need", "the method")
		}, []string{
			"ssca: testdata/conditions/skip/bad/skip_test.go:7:2: test Test_aaaaaaaa_Direct skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:20:2: test Test_bbbbbbbb_Formatted skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:60:3: test Test_eeeeeeee_InCase skips [NotSkip]",
		}},
		{"allowed test", bad, func(c ssca.Code) ssca.TestRule {
			return c.Packages().At("skip").Tests().Must().NotSkip().AllowingSkip("skip.Test_aaaaaaaa_Direct", "a test of its own").
				AllowingSkip("skip.Test_bbbbbbbb_Formatted", "formatted").AllowingSkip("skip.Test_eeeeeeee_InCase", "a case").
				AllowingSkip("skip.requireIt", "the tool").AllowingSkip("skip.fixture.need", "the method")
		}, nil},
		{"stale on ssca's own tests", ".", func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("10kpm/ssca_test.requireTool", "no such skip")
		}, []string{
			chain + `.AllowingSkip("10kpm/ssca_test.requireTool", "no such skip"): AllowingSkip("10kpm/ssca_test.requireTool", "no such skip"): stale: no test judged skips in 10kpm/ssca_test.requireTool [NotSkip]`,
		}},
		{"empty reason", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("skip.requireIt", " ")
		}, []string{
			chain + `.AllowingSkip("skip.requireIt", " "): AllowingSkip("skip.requireIt", " "): an empty reason`,
		}},
		{"malformed name", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("requireIt", "no package")
		}, []string{
			chain + `.AllowingSkip("requireIt", "no package"): AllowingSkip("requireIt", "no package"): invalid name "requireIt": a function is named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name`,
		}},
		{"misplaced", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().MatchName("^Test").AllowingSkip("skip.requireIt", "after a name")
		}, []string{
			`ssca: Tests().Must().MatchName("^Test").AllowingSkip("skip.requireIt", "after a name"): AllowingSkip("skip.requireIt", "after a name"): follows no NotSkip; an allowance qualifies the one right before it`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			tc.rule(code).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_h6dqw8rn_NotSkipSeesSkipsThroughFunctionValues(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/skips/values takes Skip and SkipNow as method values, kept in a variable,
	// passed to a call or returned by a helper, and takes the helper requireTool as a value.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/skips/values"))

	// Act
	code.Tests().Must().NotSkip().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/skips/values/values_test.go:7:10: test Test_aaaaaaaa_MethodValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:20:7: test Test_bbbbbbbb_SkipNowValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:35:7: test Test_cccccccc_PassedValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:83:2: test Test_dddddddd_HelperValue skips in values.requireTool [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:87:9: test Test_eeeeeeee_ReturnedValue skips in values.later [NotSkip]",
	})
}

func Test_nk5a95zc_NotSkipFollowsHelpersIntoTheModulesOtherPackages(t *testing.T) {
	t.Parallel()
	// testdata/skips/across: a's tests call testenv.Need and the method testenv.Env.Require, both of
	// across/internal/testenv, directly and through fixture.Setup; each skips.
	reported := []string{
		"ssca: testdata/skips/across/internal/testenv/testenv.go:8:2: test Test_aaaaaaaa_Direct skips in across/internal/testenv.Need [NotSkip]",
		"ssca: testdata/skips/across/internal/testenv/testenv.go:8:2: test Test_cccccccc_Through skips in across/internal/testenv.Need [NotSkip]",
		"ssca: testdata/skips/across/internal/testenv/testenv.go:16:2: test Test_bbbbbbbb_Method skips in across/internal/testenv.Env.Require [NotSkip]",
	}
	cases := []struct {
		name string
		rule func(ssca.Code) ssca.TestRule
		want []string
	}{
		{"every package selected", func(c ssca.Code) ssca.TestRule { return c.Tests().Must().NotSkip() }, reported},
		{"the helpers' packages unselected", func(c ssca.Code) ssca.TestRule {
			return c.Packages().At("across/a").Tests().Must().NotSkip()
		}, reported},
		{"the helpers allowed", func(c ssca.Code) ssca.TestRule {
			return c.Packages().At("across/a").Tests().Must().NotSkip().AllowingSkip("across/internal/testenv.Need", "no tool").
				AllowingSkip("across/internal/testenv.Env.Require", "no tool")
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module("./testdata/skips/across"))

			// Act
			tc.rule(code).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_mh2m90mp_LoadRefusesActPhasesOfOtherThanOneOperation(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/act/bad", []string{
			"testdata/conditions/act/bad/act_test.go:8:2: test Test_aaaaaaaa_Two: the Act phase holds 2 statements, want one [OneAct]",
			"testdata/conditions/act/bad/act_test.go:20:2: test Test_bbbbbbbb_None: the Act phase holds 0 statements, want one [OneAct]",
			"testdata/conditions/act/bad/act_test.go:31:2: test Test_cccccccc_Loop: the Act is no assignment, var declaration or call [OneAct]",
			"testdata/conditions/act/bad/act_test.go:44:2: test Test_dddddddd_Branch: the Act is no assignment, var declaration or call [OneAct]",
			"testdata/conditions/act/bad/act_test.go:57:2: test Test_eeeeeeee_Literal: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:70:4: test Test_ffffffff_Increment: the Act in the t.Run literal is no assignment, var declaration or call [OneAct]",
			"testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no // Arrange marker [AAAMarkers]",
			"testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no // Act marker [AAAMarkers]",
			"testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no // Assert marker [AAAMarkers]",
			"testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/act/bad/act_test.go:87:2: test Test_hhhhhhhh_LiteralInArgument: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:98:3: test Test_jjjjjjjj_ActInLoop: the // Act marker lies in a nested block, not in the body beside // Assert [OneAct]",
			"testdata/conditions/act/bad/act_test.go:113:3: test Test_kkkkkkkk_AssertInBlock: the // Assert marker lies in a nested block, not in the body beside // Act [OneAct]",
			"testdata/conditions/act/bad/act_test.go:131:2: test Test_mmmmmmmm_LiteralThroughAConversion: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:142:2: test Test_nnnnnnnn_LiteralThroughACall: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:153:2: test Test_pppppppp_LiteralThroughAMethod: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:164:2: test Test_qqqqqqqq_LiteralInAVarDeclaration: the Act calls a function literal [OneAct]",
			"testdata/conditions/act/bad/act_test.go:174:2: test Test_rrrrrrrr_ConstDeclaration: the Act is no assignment, var declaration or call [OneAct]",
		}},
		{"good", "./testdata/conditions/act/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_fx6ze2je_LoadRefusesAssertPhasesThatCannotFail(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/assert/bad", []string{
			"testdata/conditions/assert/bad/assert_test.go:10:2: test Test_aaaaaaaa_Empty: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:19:2: test Test_bbbbbbbb_LogOnly: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:28:2: test Test_cccccccc_Nothing: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:37:3: test Test_dddddddd_HollowCase: the Assert phase in the t.Run literal holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no // Arrange marker [AAAMarkers]",
			"testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no // Act marker [AAAMarkers]",
			"testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no // Assert marker [AAAMarkers]",
			"testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [OneAct]",
			"testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:53:2: test Test_ffffffff_DiscardedLiteral: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:62:2: test Test_gggggggg_LiteralCalledByName: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:76:2: test Test_hhhhhhhh_LiteralPassedOn: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:89:2: test Test_jjjjjjjj_HelperInLiteral: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:98:2: test Test_kkkkkkkk_GoStatement: the Assert phase holds no statement that can fail the test [Assertion]",
			"testdata/conditions/assert/bad/assert_test.go:108:3: test Test_mmmmmmmm_LiteralInCase: the Assert phase in the t.Run literal holds no statement that can fail the test [Assertion]",
		}},
		{"good", "./testdata/conditions/assert/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_phpjs9dt_LoadRefusesReturnsBeforeTheAssert(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/early/bad", []string{
			"testdata/conditions/early/bad/early_test.go:9:3: test Test_aaaaaaaa_ReturnInArrange: a return before the // Assert marker can end the test before its Assert [Assertion]",
			"testdata/conditions/early/bad/early_test.go:24:4: test Test_bbbbbbbb_ReturnInLoopOfArrange: a return before the // Assert marker can end the test before its Assert [Assertion]",
			"testdata/conditions/early/bad/early_test.go:39:2: test Test_cccccccc_ReturnInAct: the Act is no assignment, var declaration or call [OneAct]",
			"testdata/conditions/early/bad/early_test.go:40:3: test Test_cccccccc_ReturnInAct: a return before the // Assert marker can end the test before its Assert [Assertion]",
			"testdata/conditions/early/bad/early_test.go:51:4: test Test_dddddddd_ReturnBeforeArrangeInCase: a return before the // Assert marker in the t.Run literal can end the test before its Assert [Assertion]",
			"testdata/conditions/early/bad/early_test.go:67:4: test Test_eeeeeeee_ReturnOutsideCases: a return in the test's body, outside its case literals, can end the test before their Asserts [Assertion]",
		}},
		{"good", "./testdata/conditions/early/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_j0hvcm6h_NotSkipFollowsPackageLevelVarsIntoTheirValues(t *testing.T) {
	t.Parallel()
	// Arrange: p's export_test.go hands its external tests requireTool through the var RequireTool,
	// and a literal that skips through the var SkipLiteral.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module exportvar\n\ngo 1.27\n",
		"p/p.go": "package p\n\n// F returns one.\nfunc F() int { return 1 }\n",
		"p/export_test.go": "package p\n\nimport \"testing\"\n\nfunc requireTool(t *testing.T) { t.Skip(\"no tool\") }\n\n" +
			"// RequireTool lets the external tests require the tool.\nvar RequireTool = requireTool\n\n" +
			"// SkipLiteral skips in a literal.\nvar SkipLiteral = func(t *testing.T) { t.SkipNow() }\n",
		"p/p_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"exportvar/p\"\n)\n\n" +
			"func TestTool(t *testing.T) {\n" + shaped("\tp.RequireTool(t)\n") + "}\n\n" +
			"func TestLiteral(t *testing.T) {\n" + shaped("\tp.SkipLiteral(t)\n") + "}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Tests().Must().NotSkip().Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/p/export_test.go:5:34: test TestTool skips in exportvar/p.requireTool [NotSkip]",
		"/p/export_test.go:11:40: test TestLiteral skips in exportvar/p.SkipLiteral [NotSkip]",
	})
}

func Test_a4md9kgp_NotSkipReportsEverySkipNoTestIsFollowedTo(t *testing.T) {
	t.Parallel()
	// testdata/skips/unreached: fmt calls the String method that skips; a skip in a plain function
	// and one in a method named as testing.TB's Helper are reached by no call NotSkip follows, an
	// interface's other than testing's going to methods alone; the helper whose result the test
	// closes, and the call that declares two vars, are followed.
	const file = "ssca: testdata/skips/unreached/unreached_test.go:"
	const unfollowed = " that no judged test is followed into: a call that is not followed, such as one the standard library makes through an interface, can reach it [NotSkip]"
	const chain = `ssca: Tests().Must().NotSkip().AllowingSkip("unreached.Need", "plain").AllowingSkip("unreached.need", "a tool")`
	cases := []struct {
		name string
		rule func(ssca.Code) ssca.TestRule
		want []string
	}{
		{"not allowed", func(c ssca.Code) ssca.TestRule { return c.Tests().Must().NotSkip() }, []string{
			file + "11:34: a skip in unreached.named.String" + unfollowed,
			file + "14:34: test Test_bbbbbbbb_ThroughAReceiver skips in unreached.need [NotSkip]",
			file + "23:68: test Test_cccccccc_ThroughAVarOfTwo skips in unreached.pair [NotSkip]",
			file + "26:27: a skip in unreached.Need" + unfollowed,
			file + "37:28: a skip in unreached.helper.Helper" + unfollowed,
		}},
		{"allowed", func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("unreached.Need", "plain").AllowingSkip("unreached.need", "a tool")
		}, []string{
			chain + `: AllowingSkip("unreached.Need", "plain"): stale: no test judged skips in unreached.Need [NotSkip]`,
			file + "11:34: a skip in unreached.named.String" + unfollowed,
			file + "23:68: test Test_cccccccc_ThroughAVarOfTwo skips in unreached.pair [NotSkip]",
			file + "37:28: a skip in unreached.helper.Helper" + unfollowed,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module("./testdata/skips/unreached"))

			// Act
			tc.rule(code).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_wb4jq37h_NotSkipNamesNoFunctionForAnExternalTestsOwnSkip(t *testing.T) {
	t.Parallel()
	// Arrange: an external test skips in its own body.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":      "module xskip\n\ngo 1.27\n",
		"p/p.go":      "package p\n",
		"p/p_test.go": "package p_test\n\nimport \"testing\"\n\nfunc TestDirect(t *testing.T) {\n" + shaped("\tt.Skip(\"x\")\n") + "}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Tests().Must().NotSkip().Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{"/p/p_test.go:7:2: test TestDirect skips [NotSkip]"})
}

func Test_j53yfwrm_LoadFindsLiteralsInWhatTheActAssignsTo(t *testing.T) {
	t.Parallel()
	// Arrange: the Act calls a function literal in the index it assigns to.
	dir := writeModule(t, map[string]string{
		"go.mod": "module lhs\n\ngo 1.27\n",
		"a_test.go": "package lhs\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\t// Arrange\n\tgot := map[int]int{}\n\n" +
			"\t// Act\n\tgot[func() int { return len(got) }()] = 1\n\n\t// Assert\n\tif len(got) != 1 {\n\t\tt.Errorf(\"got %v\", got)\n\t}\n}\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/a_test.go:10:2: test TestX: the Act calls a function literal [OneAct]"})
}

func Test_be7p0p24_LoadReadsTheAssertOfACaseClause(t *testing.T) {
	t.Parallel()
	// Arrange: TestSwitch holds its phases in a switch's case clause and asserts; TestHollow holds
	// them in a select's clause and only logs.
	dir := writeModule(t, map[string]string{
		"go.mod": "module clause\n\ngo 1.27\n",
		"a_test.go": "package clause\n\nimport \"testing\"\n\nfunc TestSwitch(t *testing.T) {\n" +
			"\tfor _, mode := range []string{\"a\"} {\n\t\tswitch mode {\n\t\tcase \"a\":\n" +
			"\t\t\t// Arrange\n\t\t\twant := 1\n\n\t\t\t// Act\n\t\t\tgot := len(mode)\n\n" +
			"\t\t\t// Assert\n\t\t\tif got != want {\n\t\t\t\tt.Errorf(\"got %d\", got)\n\t\t\t}\n\t\t}\n\t}\n}\n\n" +
			"func TestHollow(t *testing.T) {\n\tselect {\n\tdefault:\n\t\t// Arrange\n\t\twant := 1\n\n" +
			"\t\t// Act\n\t\tgot := want\n\n\t\t// Assert\n\t\tt.Log(got)\n\t}\n}\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/a_test.go:12:4: test TestSwitch: the // Act marker lies in a nested block, not in the body beside // Assert [OneAct]",
		"/a_test.go:29:3: test TestHollow: the // Act marker lies in a nested block, not in the body beside // Assert [OneAct]",
		"/a_test.go:32:3: test TestHollow: the Assert phase holds no statement that can fail the test [Assertion]",
	})
}

func Test_x1j8c1nn_LoadAsksAHelperAboutEachParameter(t *testing.T) {
	t.Parallel()
	// Arrange: both hands its parameter to pick twice, first as pick's skip, which pick does not
	// run, then as its run, which pick passes to t.Run; TestTwo passes both two literals.
	body := "func(t *testing.T) {\n\t\t// Arrange\n\t\twant := 1\n\n\t\t// Act\n\t\tgot := len(\"a\")\n\n" +
		"\t\t// Assert\n\t\tif got != want {\n\t\t\tt.Errorf(\"got %d\", got)\n\t\t}\n\t})\n"
	dir := writeModule(t, map[string]string{
		"go.mod": "module params\n\ngo 1.27\n",
		"a_test.go": "package params\n\nimport \"testing\"\n\n" +
			"func pick(t *testing.T, skip, run func(*testing.T)) {\n\tif skip == nil {\n\t\tt.Run(\"case\", run)\n\t}\n}\n\n" +
			"func both(t *testing.T, body func(*testing.T)) {\n\tpick(t, body, nil)\n\tpick(t, nil, body)\n}\n\n" +
			"func TestTwo(t *testing.T) {\n\tboth(t, " + body + "\tboth(t, " + body + "}\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblems(t, err, nil)
}

func Test_fv7p7ee5_LoadJudgesEveryTestOfTheModuleUnderEveryConfiguration(t *testing.T) {
	t.Parallel()
	// Arrange: a's test is in shape; b's TestB, in a file both configurations build, has no Act, and
	// its TestL, in a file linux/amd64 alone builds, an Assert that fails nothing.
	dir := writeModule(t, map[string]string{
		"go.mod":      "module every\n\ngo 1.27\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n" + shaped("") + "}\n",
		"b/b.go":      "package b\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {\n\t// Arrange\n\twant := 1\n\n" +
			"\t// Act\n\n\t// Assert\n\tif len(\"a\") != want {\n\t\tt.Error(\"len\")\n\t}\n}\n",
		"b/x_linux_test.go": "package b\n\nimport \"testing\"\n\nfunc TestL(t *testing.T) {\n\t// Arrange\n\twant := 1\n\n" +
			"\t// Act\n\tgot := len(\"a\")\n\n\t// Assert\n\tt.Log(got == want)\n}\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/b/b_test.go:9:2: test TestB: the Act phase holds 0 statements, want one [OneAct]",
		"/b/x_linux_test.go:12:2: test TestL: the Assert phase holds no statement that can fail the test [Assertion]",
	})
}
