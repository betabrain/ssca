package ssca_test

import (
	"strings"
	"testing"

	"10kpm/ssca"
)

func Test_gy5gc35w_TestsSelectsTestAndFuzzFunctions(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/tests holds TestMain, a benchmark, an example, helpers, a method, names
	// whose rest starts with a lower-case letter (Testlower, Testzed, Testaé), functions of the
	// wrong shape (a parameter of another type, two parameters, a result, type parameters,
	// testing.T by value, a fuzz target taking *testing.T, a pointer to a local T, to error and to
	// a slice), and a test function in a non-test file. TestÄrger is a test: Ä is upper case. None
	// carries a marker, so HaveAAAMarkers reports every test selected.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/tests/...")

	// Act
	code.Tests().Must().HaveAAAMarkers().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/tests/a_test.go:9:6: test TestPlain: no // Act marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:9:6: test TestPlain: no // Arrange marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:9:6: test TestPlain: no // Assert marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:11:6: test Test: no // Act marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:11:6: test Test: no // Arrange marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:11:6: test Test: no // Assert marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:15:6: test FuzzThing: no // Act marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:15:6: test FuzzThing: no // Arrange marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:15:6: test FuzzThing: no // Assert marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:37:6: test TestÄrger: no // Act marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:37:6: test TestÄrger: no // Arrange marker [HaveAAAMarkers]",
		"ssca: testdata/tests/a_test.go:37:6: test TestÄrger: no // Assert marker [HaveAAAMarkers]",
	})
}

func Test_xc1y668x_TestsLeavesOutTestsWithoutABody(t *testing.T) {
	t.Parallel()
	// Arrange: TestNoBody is declared without a body, as a test written in assembly would be.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":    "module nobody\n\ngo 1.27\n",
		"a_test.go": "package nobody\n\nimport \"testing\"\n\nfunc TestNoBody(t *testing.T)\n\nfunc TestWithBody(t *testing.T) {}\n",
	})
	code := ssca.Load(rec, dir)

	// Act
	code.Tests().Must().HaveAAAMarkers().Check(rec)

	// Assert
	if len(rec.fatals) > 0 || len(rec.errors) != 3 {
		t.Fatalf("errors %q, fatal failures %q, want three errors and no fatal one", rec.errors, rec.fatals)
	}
	for _, e := range rec.errors {
		if !strings.Contains(e, "a_test.go:7:6: test TestWithBody: no // ") {
			t.Errorf("error %q, want one about TestWithBody alone", e)
		}
	}
}

func Test_demdvhpc_HaveAAAMarkersReportsMarkerFaults(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/aaa/bad/...", []string{
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:5:6: test Test_aaaaaaaa_Missing: no // Act marker [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:16:2: test Test_bbbbbbbb_Twice: // Arrange more than once [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:23:2: test Test_cccccccc_Order: // Arrange after // Act [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:27:6: test Test_dddddddd_None: no // Act marker [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:27:6: test Test_dddddddd_None: no // Arrange marker [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:27:6: test Test_dddddddd_None: no // Assert marker [HaveAAAMarkers]",
			"ssca: testdata/conditions/aaa/bad/aaa_test.go:32:2: test Test_eeeeeeee_Late: // Act after // Assert [HaveAAAMarkers]",
		}},
		{"good", "./testdata/conditions/aaa/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveAAAMarkers().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_yvmam7f1_HaveAAAMarkersWantsEveryMarkerInACaseLiteral(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/table/bad/...", []string{
			"ssca: testdata/conditions/table/bad/table_test.go:6:2: test Test_aaaaaaaa_ActOutside: // Arrange outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:9:3: test Test_aaaaaaaa_ActOutside: // Act outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:21:2: test Fuzz_bbbbbbbb_AssertOutside: // Arrange outside the f.Fuzz literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:28:2: test Fuzz_bbbbbbbb_AssertOutside: // Assert outside the f.Fuzz literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:33:2: test Test_cccccccc_ArrangeOutside: // Arrange outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:48:2: test Test_dddddddd_RunInsideOtherCalls: // Arrange outside the t.Run literal [HaveAAAMarkers]",
		}},
		{"good", "./testdata/conditions/table/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveAAAMarkers().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_xy4pfscg_HaveAAAMarkersJudgesEachCaseLiteral(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/subtests/bad/...", []string{
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:11:18: test Test_aaaaaaaa_SecondUnmarked: no // Act marker in the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:11:18: test Test_aaaaaaaa_SecondUnmarked: no // Arrange marker in the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:11:18: test Test_aaaaaaaa_SecondUnmarked: no // Assert marker in the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:20:3: test Test_bbbbbbbb_Twice: // Act more than once [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:33:3: test Test_cccccccc_Order: // Arrange after // Act [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:46:4: test Test_dddddddd_NestedSplit: // Act more than once [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:47:4: test Test_dddddddd_NestedSplit: // Assert more than once [HaveAAAMarkers]",
			"ssca: testdata/conditions/subtests/bad/subtests_test.go:54:9: test Fuzz_eeeeeeee_Missing: no // Arrange marker in the f.Fuzz literal [HaveAAAMarkers]",
		}},
		{"good", "./testdata/conditions/subtests/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveAAAMarkers().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_dfk611fv_TestsJudgesLowerCaseByTheFirstRune(t *testing.T) {
	t.Parallel()
	// Arrange: é is a lower-case letter outside ASCII, so go test does not run Testé; É is upper
	// case, so it runs TestÉtat. Neither carries a marker.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":    "module runes\n\ngo 1.27\n",
		"a_test.go": "package runes\n\nimport \"testing\"\n\nfunc Testé(t *testing.T) {}\n\nfunc TestÉtat(t *testing.T) {}\n",
	})
	code := ssca.Load(rec, dir)

	// Act
	code.Tests().Must().HaveAAAMarkers().Check(rec)

	// Assert
	if len(rec.fatals) != 0 || len(rec.errors) != 3 {
		t.Fatalf("fatal failures %q and errors %q, want three errors and no fatal one", rec.fatals, rec.errors)
	}
	for _, e := range rec.errors {
		if !strings.Contains(e, "/a_test.go:7:6: test TestÉtat: no // ") {
			t.Errorf("error %q, want one about TestÉtat alone", e)
		}
	}
}

func Test_rz1fpv4e_HaveAAAMarkersJudgesCasesRunThroughHelpers(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/helpers runs subtests through helpers of its package: run passes its
	// literal to t.Run, wrapped calls it inside a t.Run literal, through hands it to run, and the
	// method each passes it to t.Run; direct calls its literal itself, so that is no case.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/helpers/...")

	// Act
	code.Tests().Must().HaveAAAMarkers().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/helpers/h_test.go:49:16: test Test_bbbbbbbb_HelperCaseMissesAMarker: no // Assert marker in the run literal [HaveAAAMarkers]",
		"ssca: testdata/helpers/h_test.go:56:2: test Test_cccccccc_MarkerOutsideAHelperCase: // Arrange outside the run literal [HaveAAAMarkers]",
	})
}

func Test_ev4mprty_NotSkipReportsSkipsOfTestsAndTheirHelpers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/skip/bad/...", []string{
			"ssca: testdata/conditions/skip/bad/skip_test.go:6:2: test Test_aaaaaaaa_Direct skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:10:2: test Test_bbbbbbbb_Formatted skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:23:3: test Test_eeeeeeee_InCase skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:35:33: test Test_cccccccc_ThroughHelpers skips in skip.requireIt [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:35:33: test Test_dddddddd_SameHelper skips in skip.requireIt [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:40:27: test Test_ffffffff_Method skips in skip.fixture.need [NotSkip]",
		}},
		{"good", "./testdata/conditions/skip/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().NotSkip().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_ksb5kgxa_AllowingSkipAllowsOneFunctionsSkips(t *testing.T) {
	t.Parallel()
	const bad = "./testdata/conditions/skip/bad/..."
	const chain = `ssca: Tests().Must().NotSkip()`
	cases := []struct {
		name    string
		pattern string
		rule    func(ssca.Code) ssca.TestRule
		want    []string
	}{
		{"allowed helper and method", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("skip.requireIt", "the tool").AllowingSkip("skip.fixture.need", "the method")
		}, []string{
			"ssca: testdata/conditions/skip/bad/skip_test.go:6:2: test Test_aaaaaaaa_Direct skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:10:2: test Test_bbbbbbbb_Formatted skips [NotSkip]",
			"ssca: testdata/conditions/skip/bad/skip_test.go:23:3: test Test_eeeeeeee_InCase skips [NotSkip]",
		}},
		{"allowed test", bad, func(c ssca.Code) ssca.TestRule {
			return c.Tests().That().InPackage("skip").Must().NotSkip().AllowingSkip("skip.Test_aaaaaaaa_Direct", "a test of its own").
				AllowingSkip("skip.Test_bbbbbbbb_Formatted", "formatted").AllowingSkip("skip.Test_eeeeeeee_InCase", "a case").
				AllowingSkip("skip.requireIt", "the tool").AllowingSkip("skip.fixture.need", "the method")
		}, nil},
		{"stale on ssca's own tests", "./...", func(c ssca.Code) ssca.TestRule {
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
			return c.Tests().Must().HaveAAAMarkers().AllowingSkip("skip.requireIt", "after markers")
		}, []string{
			`ssca: Tests().Must().HaveAAAMarkers().AllowingSkip("skip.requireIt", "after markers"): AllowingSkip("skip.requireIt", "after markers"): follows no NotSkip; an allowance qualifies the one right before it`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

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
	code := ssca.Load(rec, "./testdata/skips/values/...")

	// Act
	code.Tests().Must().NotSkip().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/skips/values/values_test.go:6:10: test Test_aaaaaaaa_MethodValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:11:7: test Test_bbbbbbbb_SkipNowValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:16:7: test Test_cccccccc_PassedValue skips [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:35:2: test Test_dddddddd_HelperValue skips in values.requireTool [NotSkip]",
		"ssca: testdata/skips/values/values_test.go:39:9: test Test_eeeeeeee_ReturnedValue skips in values.later [NotSkip]",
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
		name    string
		pattern string
		rule    func(ssca.Code) ssca.TestRule
		want    []string
	}{
		{"every package matched", "./testdata/skips/across/...", func(c ssca.Code) ssca.TestRule { return c.Tests().Must().NotSkip() }, reported},
		{"the helpers' packages unmatched", "./testdata/skips/across/a", func(c ssca.Code) ssca.TestRule { return c.Tests().Must().NotSkip() }, reported},
		{"the helpers allowed", "./testdata/skips/across/a", func(c ssca.Code) ssca.TestRule {
			return c.Tests().Must().NotSkip().AllowingSkip("across/internal/testenv.Need", "no tool").
				AllowingSkip("across/internal/testenv.Env.Require", "no tool")
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			tc.rule(code).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_mh2m90mp_HaveOneActReportsActPhasesOfOtherThanOneOperation(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/act/bad/...", []string{
			"ssca: testdata/conditions/act/bad/act_test.go:8:2: test Test_aaaaaaaa_Two: the Act phase holds 2 statements, want one [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:20:2: test Test_bbbbbbbb_None: the Act phase holds 0 statements, want one [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:31:2: test Test_cccccccc_Loop: the Act is no assignment, var declaration or call [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:44:2: test Test_dddddddd_Branch: the Act is no assignment, var declaration or call [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:57:2: test Test_eeeeeeee_Literal: the Act calls a function literal [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:70:4: test Test_ffffffff_Increment: the Act in the t.Run literal is no assignment, var declaration or call [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:79:6: test Test_gggggggg_NoMarkers: no Act phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:87:2: test Test_hhhhhhhh_LiteralInArgument: the Act calls a function literal [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:98:3: test Test_jjjjjjjj_ActInLoop: the // Act marker lies in a nested block, not in the body beside // Assert [HaveOneAct]",
			"ssca: testdata/conditions/act/bad/act_test.go:113:3: test Test_kkkkkkkk_AssertInBlock: the // Assert marker lies in a nested block, not in the body beside // Act [HaveOneAct]",
		}},
		{"good", "./testdata/conditions/act/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveOneAct().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_fx6ze2je_HaveAssertionReportsAssertPhasesThatCannotFail(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/assert/bad/...", []string{
			"ssca: testdata/conditions/assert/bad/assert_test.go:10:2: test Test_aaaaaaaa_Empty: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:19:2: test Test_bbbbbbbb_LogOnly: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:28:2: test Test_cccccccc_Nothing: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:37:3: test Test_dddddddd_HollowCase: the Assert phase in the t.Run literal holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:42:6: test Test_eeeeeeee_NoMarkers: no Assert phase to judge: its markers are not // Arrange, // Act and // Assert, once each and in order [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:53:2: test Test_ffffffff_DiscardedLiteral: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:62:2: test Test_gggggggg_LiteralCalledByName: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:76:2: test Test_hhhhhhhh_LiteralPassedOn: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:89:2: test Test_jjjjjjjj_HelperInLiteral: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:98:2: test Test_kkkkkkkk_GoStatement: the Assert phase holds no statement that can fail the test [HaveAssertion]",
			"ssca: testdata/conditions/assert/bad/assert_test.go:108:3: test Test_mmmmmmmm_LiteralInCase: the Assert phase in the t.Run literal holds no statement that can fail the test [HaveAssertion]",
		}},
		{"good", "./testdata/conditions/assert/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveAssertion().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_phpjs9dt_HaveAssertionReportsReturnsBeforeTheAssert(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/early/bad/...", []string{
			"ssca: testdata/conditions/early/bad/early_test.go:9:3: test Test_aaaaaaaa_ReturnInArrange: a return before the // Assert marker can end the test before its Assert [HaveAssertion]",
			"ssca: testdata/conditions/early/bad/early_test.go:24:4: test Test_bbbbbbbb_ReturnInLoopOfArrange: a return before the // Assert marker can end the test before its Assert [HaveAssertion]",
			"ssca: testdata/conditions/early/bad/early_test.go:40:3: test Test_cccccccc_ReturnInAct: a return before the // Assert marker can end the test before its Assert [HaveAssertion]",
			"ssca: testdata/conditions/early/bad/early_test.go:51:4: test Test_dddddddd_ReturnBeforeArrangeInCase: a return before the // Assert marker in the t.Run literal can end the test before its Assert [HaveAssertion]",
			"ssca: testdata/conditions/early/bad/early_test.go:67:4: test Test_eeeeeeee_ReturnOutsideCases: a return in the test's body, outside its case literals, can end the test before their Asserts [HaveAssertion]",
		}},
		{"good", "./testdata/conditions/early/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveAssertion().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
