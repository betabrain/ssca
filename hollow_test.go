package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

// Hollow tests that round 3 of the self-checking loop review passed (backlog p2y26eva, finding 9),
// each read from a package of testdata/hollow: a skip behind an interface, a goto past the Assert, a
// deferred recover, and an Assert through a testing value that is not the test's own.

func Test_af343ayp_NotSkipSeesSkipsThroughInterfaces(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/skips skips through an anonymous interface, a named one, a type
	// parameter's constraint, and an interface whose method the module implements with a skip; its
	// last test calls an interface's method that skips nowhere.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/hollow/skips")

	// Act
	code.Tests().Must().NotSkip().Check(rec)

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
	code := ssca.Load(rec, "./testdata/hollow/gotos")

	// Act
	code.Tests().Must().HaveAssertion().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/gotos/gotos_test.go:9:3: test Test_aaaaaaaa_GotoPastTheAssert: a goto can jump past the Act or the Assert [HaveAssertion]",
		"ssca: testdata/hollow/gotos/gotos_test.go:27:4: test Test_bbbbbbbb_GotoInASubtest: a goto can jump past the Act or the Assert [HaveAssertion]",
	})
}

func Test_wrk2vq9p_HaveAssertionReportsDeferredRecover(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/recovers defers a literal that recovers, a helper that does and recover
	// itself; its last test calls a helper whose own deferred recover ends the helper alone.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/hollow/recovers")

	// Act
	code.Tests().Must().HaveAssertion().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/recovers/recovers_test.go:16:2: test Test_aaaaaaaa_DeferredLiteral: a deferred recover can end the test before its Assert [HaveAssertion]",
		"ssca: testdata/hollow/recovers/recovers_test.go:30:2: test Test_bbbbbbbb_DeferredHelper: a deferred recover can end the test before its Assert [HaveAssertion]",
		"ssca: testdata/hollow/recovers/recovers_test.go:44:2: test Test_cccccccc_DeferredRecoverItself: a deferred recover can end the test before its Assert [HaveAssertion]",
	})
}

func Test_p2bt20gj_HaveAssertionCountsOnlyTheTestsOwnTestingValue(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/hollow/values asserts through a testing.TB that drops failures, hands one to a
	// helper, and reassigns t; its last two assert through a subtest's t and a fuzz case's.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/hollow/values")

	// Act
	code.Tests().Must().HaveAssertion().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/hollow/values/values_test.go:25:2: test Test_aaaaaaaa_QuietTB: the Assert phase holds no statement that can fail the test [HaveAssertion]",
		"ssca: testdata/hollow/values/values_test.go:39:2: test Test_bbbbbbbb_HelperGivenAQuietTB: the Assert phase holds no statement that can fail the test [HaveAssertion]",
		"ssca: testdata/hollow/values/values_test.go:51:2: test Test_cccccccc_ReassignedT: the Assert phase holds no statement that can fail the test [HaveAssertion]",
	})
}
