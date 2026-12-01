package ssca_test

import (
	"errors"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// givenWhenThen is a test body in shape under Markers(GivenWhenThen).
func givenWhenThen() string {
	return "\t// given\n\twant := 1\n\n\t// when\n\tgot := len(\"a\")\n\n" +
		"\t// then\n\tif got != want {\n\t\tt.Errorf(\"got %d\", got)\n\t}\n"
}

// tryLoad loads with options and returns the error alone.
func tryLoad(options ...ssca.Option) error {
	_, err := ssca.Load(options...)
	return err
}

func Test_sf7dwebzzf_ArrangeActAssertIsTheDefault(t *testing.T) {
	t.Parallel()
	aaaBad := []string{
		"testdata/conditions/aaa/bad/aaa_test.go:5:6: test Test_aaaaaaaa_Missing: no // Act marker [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:16:2: test Test_bbbbbbbb_Twice: // Arrange more than once [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:28:2: test Test_cccccccc_Order: // Arrange after // Act [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Arrange marker [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Act marker [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:35:6: test Test_dddddddd_None: no // Assert marker [AAAMarkers]",
		"testdata/conditions/aaa/bad/aaa_test.go:43:2: test Test_eeeeeeee_Late: // Act after // Assert [AAAMarkers]",
	}
	gwtGood := []string{
		"testdata/gwt/good/markers_test.go:5:6: test Test_aaaaaaaa_Plain: no // Arrange marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:5:6: test Test_aaaaaaaa_Plain: no // Act marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:5:6: test Test_aaaaaaaa_Plain: no // Assert marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:16:6: test Test_bbbbbbbb_Notes: no // Arrange marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:16:6: test Test_bbbbbbbb_Notes: no // Act marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:16:6: test Test_bbbbbbbb_Notes: no // Assert marker [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:29:17: test Test_cccccccc_Cases: no // Arrange marker in the t.Run literal [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:29:17: test Test_cccccccc_Cases: no // Act marker in the t.Run literal [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:29:17: test Test_cccccccc_Cases: no // Assert marker in the t.Run literal [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:44:9: test Fuzz_dddddddd_Cases: no // Arrange marker in the f.Fuzz literal [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:44:9: test Fuzz_dddddddd_Cases: no // Act marker in the f.Fuzz literal [AAAMarkers]",
		"testdata/gwt/good/markers_test.go:44:9: test Fuzz_dddddddd_Cases: no // Assert marker in the f.Fuzz literal [AAAMarkers]",
	}
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"an Arrange-Act-Assert fixture, selected", []ssca.Option{ssca.Module("./testdata/conditions/aaa/bad"), ssca.Markers(ssca.ArrangeActAssert)}, aaaBad},
		{"an Arrange-Act-Assert fixture, by default", []ssca.Option{ssca.Module("./testdata/conditions/aaa/bad")}, aaaBad},
		{"an Arrange-Act-Assert fixture in shape, selected", []ssca.Option{ssca.Module("./testdata/conditions/aaa/good"), ssca.Markers(ssca.ArrangeActAssert)}, nil},
		{"a given-when-then fixture, selected", []ssca.Option{ssca.Module("./testdata/gwt/good"), ssca.Markers(ssca.ArrangeActAssert)}, gwtGood},
		{"a given-when-then fixture, by default", []ssca.Option{ssca.Module("./testdata/gwt/good")}, gwtGood},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is.

			// Act
			err := tryLoad(tc.options...)

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_sf7dwebzzf_GivenWhenThenWordsAreNoMarkersByDefault(t *testing.T) {
	t.Parallel()
	// Arrange: a test in shape whose Arrange holds a comment that starts with then, as a module
	// that adopted ssca before writes one.
	dir := writeModule(t, map[string]string{
		"go.mod":    "module words\n\ngo 1.27\n",
		"a.go":      "package words\n",
		"a_test.go": "package words\n\nimport \"testing\"\n\nfunc TestWords(t *testing.T) {\n" + shaped("\t// then, in turn: the value\n") + "}\n",
	})

	// Act
	err := tryLoad(ssca.Module(dir))

	// Assert
	wantProblems(t, err, nil)
}

func Test_e4svf1bmqr_LoadsUnderEitherConventionShareOneModule(t *testing.T) {
	t.Parallel()
	missing := []string{
		"/a_test.go:5:6: test TestShape: no // Arrange marker [AAAMarkers]",
		"/a_test.go:5:6: test TestShape: no // Act marker [AAAMarkers]",
		"/a_test.go:5:6: test TestShape: no // Assert marker [AAAMarkers]",
	}
	gwt := []ssca.Option{ssca.Markers(ssca.GivenWhenThen)}
	cases := []struct {
		name                      string
		firstMarkers, thenMarkers []ssca.Option
		wantFirst, wantThen       []string
	}{
		{"given-when-then first", gwt, nil, nil, missing},
		{"the default first", nil, gwt, missing, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a fresh module, so that no other test loaded it, whose one test is in shape
			// under GivenWhenThen.
			dir := writeModule(t, map[string]string{
				"go.mod":    "module either\n\ngo 1.27\n",
				"a.go":      "package either\n",
				"a_test.go": "package either\n\nimport \"testing\"\n\nfunc TestShape(t *testing.T) {\n" + givenWhenThen() + "}\n",
			})
			module := []ssca.Option{ssca.Module(dir)}

			// Act
			first, then := tryLoad(append(module, tc.firstMarkers...)...), tryLoad(append(module, tc.thenMarkers...)...)

			// Assert
			wantProblemsEndingIn(t, first, tc.wantFirst)
			wantProblemsEndingIn(t, then, tc.wantThen)
		})
	}
}

func Test_e4svf1bmqr_LoadsUnderEitherConventionAtOnce(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"go.mod":    "module atonce\n\ngo 1.27\n",
		"a.go":      "package atonce\n",
		"a_test.go": "package atonce\n\nimport \"testing\"\n\nfunc TestShape(t *testing.T) {\n" + givenWhenThen() + "}\n",
	})
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"given-when-then", []ssca.Option{ssca.Module(dir), ssca.Markers(ssca.GivenWhenThen)}, nil},
		{"the default", []ssca.Option{ssca.Module(dir)}, []string{
			"/a_test.go:5:6: test TestShape: no // Arrange marker [AAAMarkers]",
			"/a_test.go:5:6: test TestShape: no // Act marker [AAAMarkers]",
			"/a_test.go:5:6: test TestShape: no // Assert marker [AAAMarkers]",
		}},
		{"given-when-then again", []ssca.Option{ssca.Module(dir), ssca.Markers(ssca.GivenWhenThen)}, nil},
		{"the default selected", []ssca.Option{ssca.Module(dir), ssca.Markers(ssca.ArrangeActAssert)}, []string{
			"/a_test.go:5:6: test TestShape: no // Arrange marker [AAAMarkers]",
			"/a_test.go:5:6: test TestShape: no // Act marker [AAAMarkers]",
			"/a_test.go:5:6: test TestShape: no // Assert marker [AAAMarkers]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the one module, which every case loads at once with the others.

			// Act
			err := tryLoad(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_cjwq193e20_LoadRefusesInvalidMarkers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    string // the LoadError's text
	}{
		{
			"no convention",
			[]ssca.Option{ssca.Module("testdata/missing"), ssca.Markers(ssca.Convention(0))},
			`ssca: Load(Module("testdata/missing"), Markers(Convention(0))): Markers(Convention(0)): no convention of markers: name one of the Convention constants`,
		},
		{
			"an unknown convention",
			[]ssca.Option{ssca.Module("testdata/missing"), ssca.Markers(ssca.Convention(3))},
			`ssca: Load(Module("testdata/missing"), Markers(Convention(3))): Markers(Convention(3)): no convention of markers: name one of the Convention constants`,
		},
		{
			"two conventions",
			[]ssca.Option{ssca.Module("testdata/missing"), ssca.Markers(ssca.ArrangeActAssert), ssca.Markers(ssca.GivenWhenThen)},
			`ssca: Load(Module("testdata/missing"), Markers(ArrangeActAssert), Markers(GivenWhenThen)): 2 Markers options, and a Load holds its tests to one convention`,
		},
		{
			"one convention twice",
			[]ssca.Option{ssca.Module("testdata/missing"), ssca.Markers(ssca.GivenWhenThen), ssca.Markers(ssca.GivenWhenThen)},
			`ssca: Load(Module("testdata/missing"), Markers(GivenWhenThen), Markers(GivenWhenThen)): 2 Markers options, and a Load holds its tests to one convention`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing beyond the case; a load that read testdata/missing would report that
			// it does not exist.

			// Act
			err := tryLoad(tc.options...)

			// Assert
			var loadErr ssca.LoadError
			if !errors.As(err, &loadErr) || err.Error() != tc.want {
				t.Errorf("Load: %v, want a LoadError %q", err, tc.want)
			}
		})
	}
}
