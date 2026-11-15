package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

func Test_gy5gc35w_TestsSelectsTestAndFuzzFunctions(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/tests holds TestMain, a benchmark, an example, helpers, a method, a
	// misnamed and a mistyped function, and a test function in a non-test file.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/tests/...")

	// Act
	code.Tests().Must().HaveIDInName().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/tests/a_test.go:9:6: test TestPlain: name is not Test_{id}_{Slug} [HaveIDInName]",
		"ssca: testdata/tests/a_test.go:11:6: test Test: name is not Test_{id}_{Slug} [HaveIDInName]",
		"ssca: testdata/tests/a_test.go:15:6: test FuzzThing: name is not Fuzz_{id}_{Slug} [HaveIDInName]",
	})
}

func Test_r71qn0ff_HaveIDInNameReportsMalformedNames(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/testids/bad/...", []string{
			"ssca: testdata/conditions/testids/bad/ids_test.go:5:6: test TestPlain: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:9:6: test Test_0bcdefgh_DigitFirst: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:11:6: test Test_abcdefgi_BadLetter: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:13:6: test Test_abcdefg_Short: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:15:6: test Test_abcdefgh_lowerSlug: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:17:6: test Test_abcdefgh: name is not Test_{id}_{Slug} [HaveIDInName]",
			"ssca: testdata/conditions/testids/bad/ids_test.go:19:6: test FuzzPlain: name is not Fuzz_{id}_{Slug} [HaveIDInName]",
		}},
		{"good", "./testdata/conditions/testids/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveIDInName().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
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

func Test_tga0yjhk_HaveAAAMarkersWantsActAndAssertInCaseLiteral(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/table/bad/...", []string{
			"ssca: testdata/conditions/table/bad/table_test.go:9:3: test Test_aaaaaaaa_ActOutside: // Act outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:28:2: test Fuzz_bbbbbbbb_AssertOutside: // Assert outside the f.Fuzz literal [HaveAAAMarkers]",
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

func Test_yvmam7f1_HaveAAAMarkersWantsEveryMarkerInACaseLiteral(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/table/bad/...", []string{
			"ssca: testdata/conditions/table/bad/table_test.go:6:2: test Test_aaaaaaaa_ActOutside: // Arrange outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:9:3: test Test_aaaaaaaa_ActOutside: // Act outside the t.Run literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:21:2: test Fuzz_bbbbbbbb_AssertOutside: // Arrange outside the f.Fuzz literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:28:2: test Fuzz_bbbbbbbb_AssertOutside: // Assert outside the f.Fuzz literal [HaveAAAMarkers]",
			"ssca: testdata/conditions/table/bad/table_test.go:33:2: test Test_cccccccc_ArrangeOutside: // Arrange outside the t.Run literal [HaveAAAMarkers]",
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

func Test_gpy22t5p_HaveUniqueIDsReportsSharedIDs(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/unique/bad/...", []string{
			"ssca: testdata/conditions/unique/bad/b/b_test.go:5:6: test Test_aaaaaaaa_Again: ID aaaaaaaa already carried by Test_aaaaaaaa_One at testdata/conditions/unique/bad/a/a_test.go:5:6 [HaveUniqueIDs]",
			"ssca: testdata/conditions/unique/bad/b/b_test.go:7:6: test Fuzz_bbbbbbbb_Fuzzed: ID bbbbbbbb already carried by Test_bbbbbbbb_Two at testdata/conditions/unique/bad/a/a_test.go:7:6 [HaveUniqueIDs]",
		}},
		{"good", "./testdata/conditions/unique/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Tests().Must().HaveUniqueIDs().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
