package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

func Test_nd694tcnkc_LoadHoldsTestsToTheGivenWhenThenMarkers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/gwt/bad", []string{
			"testdata/gwt/bad/markers_test.go:5:6: test Test_aaaaaaaa_Missing: no // when marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:16:2: test Test_bbbbbbbb_Twice: // given more than once [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:28:2: test Test_cccccccc_Order: // given after // when [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:35:6: test Test_dddddddd_None: no // given marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:35:6: test Test_dddddddd_None: no // when marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:35:6: test Test_dddddddd_None: no // then marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:43:2: test Test_eeeeeeee_Late: // when after // then [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:48:2: test Test_ffffffff_Outside: // given outside the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:71:18: test Test_gggggggg_SecondUnmarked: no // given marker in the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:71:18: test Test_gggggggg_SecondUnmarked: no // when marker in the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:71:18: test Test_gggggggg_SecondUnmarked: no // then marker in the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:78:6: test Test_hhhhhhhh_Capitalised: no // given marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:78:6: test Test_hhhhhhhh_Capitalised: no // when marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:78:6: test Test_hhhhhhhh_Capitalised: no // then marker [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:94:15: test Test_iiiiiiii_CapitalisedCase: no // given marker in the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:94:15: test Test_iiiiiiii_CapitalisedCase: no // when marker in the t.Run literal [AAAMarkers]",
			"testdata/gwt/bad/markers_test.go:94:15: test Test_iiiiiiii_CapitalisedCase: no // then marker in the t.Run literal [AAAMarkers]",
		}},
		{"good", "./testdata/gwt/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module), ssca.Markers(ssca.GivenWhenThen))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_dp0pbg8wjp_LoadJudgesTheWhenAndThenPhases(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"when", "./testdata/gwt/act", []string{
			"testdata/gwt/act/act_test.go:8:2: test Test_aaaaaaaa_Two: the when phase holds 2 statements, want one [OneAct]",
			"testdata/gwt/act/act_test.go:20:2: test Test_bbbbbbbb_None: the when phase holds 0 statements, want one [OneAct]",
			"testdata/gwt/act/act_test.go:31:2: test Test_cccccccc_Loop: the when is no assignment, var declaration or call [OneAct]",
			"testdata/gwt/act/act_test.go:44:2: test Test_dddddddd_Literal: the when calls a function literal [OneAct]",
			"testdata/gwt/act/act_test.go:57:4: test Test_eeeeeeee_Increment: the when in the t.Run literal is no assignment, var declaration or call [OneAct]",
			"testdata/gwt/act/act_test.go:70:3: test Test_ffffffff_WhenInLoop: the // when marker lies in a nested block, not in the body beside // then [OneAct]",
			"testdata/gwt/act/act_test.go:85:3: test Test_gggggggg_ThenInBlock: the // then marker lies in a nested block, not in the body beside // when [OneAct]",
		}},
		{"then", "./testdata/gwt/assert", []string{
			"testdata/gwt/assert/assert_test.go:10:2: test Test_aaaaaaaa_Empty: the then phase holds no statement that can fail the test [Assertion]",
			"testdata/gwt/assert/assert_test.go:20:3: test Test_bbbbbbbb_HollowCase: the then phase in the t.Run literal holds no statement that can fail the test [Assertion]",
			"testdata/gwt/assert/assert_test.go:29:3: test Test_cccccccc_EarlyReturn: a return before the // then marker can end the test before its then [Assertion]",
			"testdata/gwt/assert/assert_test.go:50:2: test Test_dddddddd_OuterReturn: a return in the test's body, outside its case literals, can end the test before their then phases [Assertion]",
			"testdata/gwt/assert/assert_test.go:60:3: test Test_eeeeeeee_Goto: a goto can jump past the when or the then [Assertion]",
			"testdata/gwt/assert/assert_test.go:69:2: test Test_ffffffff_DeferredRecover: a deferred recover can end the test before its then [Assertion]",
			"testdata/gwt/assert/assert_test.go:80:15: recover in gwtassert.calm outside a function literal deferred where it stands: a test can defer what calls it, and end before its then [Assertion]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module), ssca.Markers(ssca.GivenWhenThen))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_ws7m6p4w47_LoadUnderGivenWhenThenRefusesArrangeActAssertMarkers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"foreign", "./testdata/gwt/foreign", []string{
			"testdata/gwt/foreign/foreign_test.go:5:6: test Test_aaaaaaaa_ArrangeActAssert: no // given marker [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:5:6: test Test_aaaaaaaa_ArrangeActAssert: no // when marker [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:5:6: test Test_aaaaaaaa_ArrangeActAssert: no // then marker [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:6:2: test Test_aaaaaaaa_ArrangeActAssert: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:8:2: test Test_aaaaaaaa_ArrangeActAssert: // Act is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:10:2: test Test_aaaaaaaa_ArrangeActAssert: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:18:2: test Test_bbbbbbbb_Both: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/gwt/foreign/foreign_test.go:34:3: test Test_cccccccc_InACase: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
		}},
		{"an Arrange-Act-Assert fixture", "./testdata/conditions/aaa/good", []string{
			"testdata/conditions/aaa/good/aaa_test.go:5:6: test Test_aaaaaaaa_Plain: no // given marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:5:6: test Test_aaaaaaaa_Plain: no // when marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:5:6: test Test_aaaaaaaa_Plain: no // then marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:6:2: test Test_aaaaaaaa_Plain: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:8:2: test Test_aaaaaaaa_Plain: // Act is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:10:2: test Test_aaaaaaaa_Plain: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:16:6: test Test_bbbbbbbb_Notes: no // given marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:16:6: test Test_bbbbbbbb_Notes: no // when marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:16:6: test Test_bbbbbbbb_Notes: no // then marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:17:2: test Test_bbbbbbbb_Notes: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:19:2: test Test_bbbbbbbb_Notes: // Act is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:21:2: test Test_bbbbbbbb_Notes: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:34:6: test Test_cccccccc_NoCaseLiterals: no // given marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:34:6: test Test_cccccccc_NoCaseLiterals: no // when marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:34:6: test Test_cccccccc_NoCaseLiterals: no // then marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:35:2: test Test_cccccccc_NoCaseLiterals: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:42:2: test Test_cccccccc_NoCaseLiterals: // Act is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:44:2: test Test_cccccccc_NoCaseLiterals: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:50:6: test Fuzz_dddddddd_NoCaseLiterals: no // given marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:50:6: test Fuzz_dddddddd_NoCaseLiterals: no // when marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:50:6: test Fuzz_dddddddd_NoCaseLiterals: no // then marker [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:51:2: test Fuzz_dddddddd_NoCaseLiterals: // Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:54:2: test Fuzz_dddddddd_NoCaseLiterals: // Act is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
			"testdata/conditions/aaa/good/aaa_test.go:56:2: test Fuzz_dddddddd_NoCaseLiterals: // Assert is a marker of ArrangeActAssert, and the Load selects GivenWhenThen [AAAMarkers]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module), ssca.Markers(ssca.GivenWhenThen))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}
