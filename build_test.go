package ssca_test

import (
	"runtime"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The build configurations a Load declares (spec ADR-0008): each type-checked on its own, the
// union judged, and a file none builds refused. The modules are written to a temporary directory,
// so the problems are compared by their ends.

const (
	goMod   = "module m\n\ngo 1.27\n"
	unbuilt = ":1:1: no declared build configuration builds it [Unbuilt]"
	notInt  = `cannot use "s" (untyped string constant) as int value in variable declaration`
)

func Test_wfq2e7jwn5_LoadWithoutBuildLoadsForTheHost(t *testing.T) {
	t.Parallel()
	// Arrange: a file built only for the host's GOOS and GOARCH, holding a type error that shows it
	// is type-checked, and one built only for plan9, which no test host is.
	host := "a_" + runtime.GOOS + "_" + runtime.GOARCH + ".go"
	dir := writeModule(t, map[string]string{"go.mod": goMod, host: "package m\n\nvar x int = \"s\"\n", "b_plan9.go": "package m\n"})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/" + host + ":3:13: " + notInt, "/b_plan9.go" + unbuilt})
}

func Test_yeweks7pdq_DeclaredConfigurationsReplaceTheHosts(t *testing.T) {
	t.Parallel()
	// Arrange: files for plan9, linux and darwin, one of which every test host builds.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "a_plan9.go": "package m\n", "a_linux.go": "package m\n", "a_darwin.go": "package m\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir), ssca.Build("plan9/386"))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/a_darwin.go" + unbuilt, "/a_linux.go" + unbuilt})
}

func Test_p1gcns9twm_RulesJudgeTheUnionOfTheConfigurations(t *testing.T) {
	t.Parallel()
	// Arrange: a.go, which both configurations build, and a file for each.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "x_linux.go": "package m\n", "x_darwin.go": "package m\n",
	})
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"))
	// Assert
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
		"/x_darwin.go:1:1: file x_darwin.go: name does not match ^$ [MatchName]",
		"/x_linux.go:1:1: file x_linux.go: name does not match ^$ [MatchName]",
	})
}

func Test_vwze5v3j9k_BuildSetsItsTags(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n",
		"i.go": "//go:build integration\n\npackage m\n", "g.go": "//go:build ignore\n\npackage m\n",
	})
	cases := []struct {
		name string
		tags []string
		want []string
	}{
		{"integration", []string{"integration"}, []string{"/g.go" + unbuilt}},
		{"ignore", []string{"ignore"}, []string{"/i.go" + unbuilt}},
		{"none", nil, []string{"/g.go" + unbuilt, "/i.go" + unbuilt}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the module above, one file behind a tag of its own and one behind ignore.

			// Act
			_, err := ssca.Load(ssca.Module(dir), ssca.Build("linux/amd64", tc.tags...))

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_ms5pzw2674_AProblemNamesTheConfigurationsThatFoundIt(t *testing.T) {
	t.Parallel()
	// Arrange: a type error in a.go, which both configurations build, and one in x_linux.go.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n\nvar a int = \"s\"\n", "x_linux.go": "package m\n\nvar l int = \"s\"\n",
		"x_darwin.go": "package m\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64", "b", "a"))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/a.go:3:13: " + notInt + " (in darwin/arm64 -tags=a,b; linux/amd64)",
		"/x_linux.go:3:13: " + notInt + " (in linux/amd64)",
	})
}

func Test_hwk7r60vrd_LoadRefusesAnInvalidOrRepeatedBuild(t *testing.T) {
	t.Parallel()
	const call = `ssca: Load(Module("testdata/missing"), `
	const target = ` is no target the Go release lists: want GOOS/GOARCH as go tool dist list lists them, such as linux/amd64`
	cases := []struct {
		name   string
		builds []ssca.Option
		want   string // the LoadError's text
	}{
		{"an unknown target", []ssca.Option{ssca.Build("linux/sparc")}, call + `Build("linux/sparc")): Build("linux/sparc"): "linux/sparc"` + target},
		{"no architecture", []ssca.Option{ssca.Build("linux")}, call + `Build("linux")): Build("linux"): "linux"` + target},
		{"an empty target", []ssca.Option{ssca.Build("")}, call + `Build("")): Build(""): ""` + target},
		{"an empty tag", []ssca.Option{ssca.Build("linux/amd64", "")}, call + `Build("linux/amd64", "")): Build("linux/amd64", ""): an empty tag`},
		{
			"a malformed tag",
			[]ssca.Option{ssca.Build("linux/amd64", "a b")},
			call + `Build("linux/amd64", "a b")): Build("linux/amd64", "a b"): invalid tag "a b": a tag holds ASCII letters, digits, _ and . alone`,
		},
		{
			"a tag twice",
			[]ssca.Option{ssca.Build("linux/amd64", "a", "a")},
			call + `Build("linux/amd64", "a", "a")): Build("linux/amd64", "a", "a"): tag "a" listed twice`,
		},
		{
			"one configuration twice",
			[]ssca.Option{ssca.Build("linux/amd64", "a", "b"), ssca.Build("linux/amd64", "b", "a")},
			call + `Build("linux/amd64", "a", "b"), Build("linux/amd64", "b", "a")): Build("linux/amd64", "a", "b") and ` +
				`Build("linux/amd64", "b", "a") declare one configuration, and a Load type-checks each once`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a directory that does not exist, which a load that read it would report.
			options := append([]ssca.Option{ssca.Module("testdata/missing")}, tc.builds...)

			// Act
			_, err := ssca.Load(options...)

			// Assert
			wantLoadErrorText(t, err, tc.want)
		})
	}
}

func Test_nnq4ex6wqp_LoadsProblemsAreSortedByPosition(t *testing.T) {
	t.Parallel()
	// Arrange: package m/b, which m imports and so is type-checked first, holds a type error, as do
	// m's a.go; a_plan9.go is refused.
	dir := writeModule(t, map[string]string{
		"go.mod":     goMod,
		"a.go":       "package m\n\nimport \"m/b\"\n\nvar x int = \"s\"\n\nvar _ = b.B\n",
		"a_plan9.go": "package m\n",
		"b/b.go":     "package b\n\nvar B int = \"s\"\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{"/a.go:5:13: " + notInt, "/a_plan9.go" + unbuilt, "/b/b.go:3:13: " + notInt})
}

func Test_c6pthv2zzt_ExportExactlyReadsTheUnionOfTheConfigurations(t *testing.T) {
	t.Parallel()
	// Arrange: A exported by a.go, L by x_linux.go alone.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n\n// A is a.\nfunc A() {}\n", "x_linux.go": "package m\n\n// L is l.\nfunc L() {}\n",
		"x_darwin.go": "package m\n",
	})
	code := loaded(t, ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"))
	rec := record(t)

	// Act
	code.Packages().Must().ExportExactly("A", "L", "Z").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{"/a.go:1:1: package m: does not export Z, which is listed [ExportExactly]"})
}

func Test_p6vyezkwg5_AnOptOutOfOneConfigurationsVarIsNotStale(t *testing.T) {
	t.Parallel()
	// Arrange: the var cache, which x_linux.go alone declares, opted out of PackageVar.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n", "x_linux.go": "package m\n\nvar cache = 1\n", "x_darwin.go": "package m\n",
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"), ssca.OptOut(ssca.PackageVar, "m.cache", "linux keeps a cache"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblems(t, err, nil)
}

func Test_p6vyezkwg5_AnOptOutOfOneConfigurationsSkipIsNotStale(t *testing.T) {
	t.Parallel()
	// Arrange: the helper skip and the test that calls it, both of x_linux_test.go, which darwin
	// leaves out; skip is opted out of Skip.
	dir := writeModule(t, map[string]string{
		"go.mod": goMod, "a.go": "package m\n",
		"x_linux_test.go": "package m\n\nimport \"testing\"\n\nfunc skip(t *testing.T) { t.Skip() }\n\nfunc TestL(t *testing.T) {\n" +
			shaped("\tskip(t)\n") + "}\n",
	})
	options := []ssca.Option{
		ssca.Module(dir), ssca.Build("linux/amd64"), ssca.Build("darwin/arm64"), ssca.OptOut(ssca.Skip, "m.skip", "linux skips"),
	}

	// Act
	_, err := ssca.Load(options...)

	// Assert
	wantProblems(t, err, nil)
}
