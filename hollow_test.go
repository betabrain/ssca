package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

// Hollow tests that round 3 of the self-checking loop review passed (backlog p2y26eva, finding 9),
// and round 4 of ssca's review (backlog v9a6z443), each read from a package of testdata/hollow: a
// skip behind an interface, a goto past the Assert, a recover a test can defer, an Assert through a
// testing value that is not the test's own, a write of a testing value, and a case helper that never
// runs its case.

func Test_af343ayp_NotSkipSeesSkipsThroughInterfaces(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/skips skips through an anonymous interface, a named one, a type
	// parameter's constraint, and an interface whose method the module implements with a skip; its
	// last test calls an interface's method that skips nowhere.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/skips").Must().NotSkip().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/skips/skips_test.go:10:23: test Test_dddddddd_ThroughAnInterfaceMethod skips in hollow/skips.env.Need [NotSkip]",
		"ssca: testdata/hollow/skips/skips_test.go:16:32: test Test_cccccccc_TypeParameter skips in hollow/skips.skipVia [NotSkip]",
		"ssca: testdata/hollow/skips/skips_test.go:20:2: test Test_aaaaaaaa_AnonymousInterface skips [NotSkip]",
		"ssca: testdata/hollow/skips/skips_test.go:25:2: test Test_bbbbbbbb_NamedInterface skips [NotSkip]",
	})
}

func Test_x8kv6hy8_HaveAssertionReportsGoto(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/gotos jumps past the Act and the Assert in a test's body and in a
	// subtest's; its last test has no goto.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/gotos").Must().HaveAssertion().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/gotos/gotos_test.go:9:3: test Test_aaaaaaaa_GotoPastTheAssert: a goto can jump past the Act or the Assert [HaveAssertion]",
		"ssca: testdata/hollow/gotos/gotos_test.go:27:4: test Test_bbbbbbbb_GotoInASubtest: a goto can jump past the Act or the Assert [HaveAssertion]",
	})
}

func Test_wrk2vq9p_HaveAssertionReportsDeferredRecover(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/recovers defers a literal that recovers, parenthesised or not, and
	// recover itself; it recovers in a function, a method, a var's literal, a returned literal, a
	// literal bound to a name, and a literal that a deferred one holds. Its tests also call a helper
	// whose own deferred literal recovers, and defer a literal that calls a local function named
	// recover; neither is reported. Of its packages, the tests' binary holds stop's non-test file,
	// which recovers, and neither stop's test file nor apart, which recover too.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/recovers").Must().HaveAssertion().Check(rec)

	// Assert
	const recovers = "ssca: testdata/hollow/recovers/recovers_test.go:"
	const outside = " outside a function literal deferred where it stands: a test can defer what calls it, and end before its Assert [HaveAssertion]"
	wantErrors(t, rec, []string{
		recovers + "5:21: recover in hollow/recovers.ignore" + outside,
		recovers + "16:2: test Test_aaaaaaaa_DeferredLiteral: a deferred recover can end the test before its Assert [HaveAssertion]",
		recovers + "44:2: test Test_cccccccc_DeferredRecoverItself: a deferred recover can end the test before its Assert [HaveAssertion]",
		recovers + "72:29: recover in hollow/recovers.stopper.Stop" + outside,
		recovers + "74:28: recover in hollow/recovers.stopVar" + outside,
		recovers + "77:48: recover in hollow/recovers.recovering" + outside,
		recovers + "81:23: recover in hollow/recovers.Test_eeeeeeee_ByName" + outside,
		recovers + "125:2: test Test_hhhhhhhh_Parenthesised: a deferred recover can end the test before its Assert [HaveAssertion]",
		recovers + "154:34: recover in hollow/recovers.Test_kkkkkkkk_InALiteralOfTheDeferred" + outside,
		"ssca: testdata/hollow/recovers/stop/stop.go:5:19: recover in hollow/recovers/stop.Stop" + outside,
	})
}

func Test_p2bt20gj_HaveAssertionCountsOnlyTheTestsOwnTestingValue(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/values asserts through a testing.TB that drops failures: called,
	// handed to a helper and given to a method expression. Its other tests assert through a
	// subtest's t, a fuzz case's, the test's t given to a method expression or converted to
	// testing.TB, a name bound to such a conversion, and a fuzz target's own F; the last converts t
	// and calls nothing.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/values").Must().HaveAssertion().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/values/values_test.go:25:2: test Test_aaaaaaaa_QuietTB: the Assert phase holds no statement that can fail the test [HaveAssertion]",
		"ssca: testdata/hollow/values/values_test.go:39:2: test Test_bbbbbbbb_HelperGivenAQuietTB: the Assert phase holds no statement that can fail the test [HaveAssertion]",
		"ssca: testdata/hollow/values/values_test.go:51:2: test Test_cccccccc_MethodExpressionOnAQuietTB: the Assert phase holds no statement that can fail the test [HaveAssertion]",
		"ssca: testdata/hollow/values/values_test.go:145:2: test Test_kkkkkkkk_OnlyAConversion: the Assert phase holds no statement that can fail the test [HaveAssertion]",
	})
}

func Test_e830qm9s_HaveAssertionReportsEveryWriteOfATestingValue(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/writes assigns t, assigns it by a range clause, takes its address,
	// redeclares a case's t, and assigns a name bound to t and a package-level testing var; its
	// last two tests bind names to t and shadow it, and write nothing.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/writes").Must().HaveAssertion().Check(rec)

	// Assert
	const writes = "ssca: testdata/hollow/writes/writes_test.go:"
	const value = ", a testing value, which can then hold one whose failures fail no test [HaveAssertion]"
	wantErrors(t, rec, []string{
		writes + "9:2: test Test_aaaaaaaa_Assigned: writes t" + value,
		writes + "23:9: test Test_bbbbbbbb_AssignedByARange: writes t" + value,
		writes + "38:7: test Test_cccccccc_AddressTaken: takes the address of t, a testing value, through which it can be written [HaveAssertion]",
		writes + "54:3: test Test_dddddddd_RedeclaredInACase: writes t" + value,
		writes + "70:2: test Test_eeeeeeee_BoundNameAssigned: writes tb" + value,
		writes + "83:2: test Test_ffffffff_AnotherTestingVarAssigned: writes kept" + value,
	})
}

func Test_r2v7mecm_CaseHelpersCallTheirBodyWithTheCasesOwnValue(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/cases hands its literals to helpers that only name the body in a t.Run
	// literal, call it on a testing value of their own, new, bound to a name or written into the
	// case's, run another function in its place, call it in a literal never run, or hand it on in
	// one; so none is a case, and its markers lie in a nested block, its failing call through a value
	// that is not the test's own.
	// Its last two tests hand theirs to helpers that run them as cases.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/hollow"))

	// Act
	code.Tests().That().InPackage("hollow/cases").Must().HaveOneAct().HaveAssertion().Check(rec)

	// Assert
	const cases = "ssca: testdata/hollow/cases/cases_test.go:"
	const nested = ": the // Act marker lies in a nested block, not in the body beside // Assert [HaveOneAct]"
	const hollow = ": the Assert phase holds no statement that can fail the test [HaveAssertion]"
	wantErrors(t, rec, []string{
		cases + "67:3: test Test_aaaaaaaa_Mentioned" + nested,
		cases + "70:3: test Test_aaaaaaaa_Mentioned" + hollow,
		cases + "82:3: test Test_bbbbbbbb_Throwaway" + nested,
		cases + "85:3: test Test_bbbbbbbb_Throwaway" + hollow,
		cases + "97:3: test Test_gggggggg_Stranger" + nested,
		cases + "100:3: test Test_gggggggg_Stranger" + hollow,
		cases + "112:3: test Test_hhhhhhhh_Swapped" + nested,
		cases + "115:3: test Test_hhhhhhhh_Swapped" + hollow,
		cases + "127:3: test Test_jjjjjjjj_Rewritten" + nested,
		cases + "130:3: test Test_jjjjjjjj_Rewritten" + hollow,
		cases + "142:3: test Test_cccccccc_CalledInALiteralNeverRun" + nested,
		cases + "145:3: test Test_cccccccc_CalledInALiteralNeverRun" + hollow,
		cases + "157:3: test Test_dddddddd_HandedOnInALiteralNeverRun" + nested,
		cases + "160:3: test Test_dddddddd_HandedOnInALiteralNeverRun" + hollow,
	})
}
