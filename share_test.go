package ssca_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"d9s.ch/golang-stack/ssca"
)

// A loaded Code is shared: by the tests that judge one module, at once, and by every Load of the
// module while its files are unchanged (spec ADR-0007 and ADR-0004).

func Test_h2mfz0kyvb_ACodeSharedByParallelTestsJudgesAsOneOfItsOwn(t *testing.T) {
	t.Parallel()
	// One Code of testdata/skips/across, its helpers' skips opted out, on which rules of every kind
	// run at once, each several times; a rule that wrote into the Code would race with the others
	// under -race, or change what they report.
	code := loaded(t, ssca.Module("testdata/skips/across"), ssca.OptOut(ssca.Skip, "across/internal/testenv.Need", "no tool"),
		ssca.OptOut(ssca.Skip, "across/internal/testenv.Env.Require", "no tool"))
	rules := []struct {
		name string
		rule checker
		want []string
	}{
		{"packages", code.Packages().Must().MatchName("^$"), []string{
			"ssca: testdata/skips/across/a/a_test.go:1:1: package a: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/fixture/fixture.go:2:1: package fixture: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:2:1: package testenv: name does not match ^$ [MatchName]",
		}},
		{"files", code.Files().NonTest().Must().MatchName("^$").NotCall("time.Now", "os.Exit"), []string{
			"ssca: testdata/skips/across/fixture/fixture.go:2:1: file fixture.go: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:2:1: file testenv.go: name does not match ^$ [MatchName]",
		}},
		{"funcs", code.Funcs().NonTest().Must().MatchName("^$"), []string{
			"ssca: testdata/skips/across/fixture/fixture.go:11:6: function Setup: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:7:6: function Need: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:15:12: method Env.Require: name does not match ^$ [MatchName]",
		}},
		{"types", code.Types().NonTest().Must().MatchName("^$"), []string{
			"ssca: testdata/skips/across/internal/testenv/testenv.go:12:6: type Env: name does not match ^$ [MatchName]",
		}},
		{"tests", code.Packages().At("across/a").Tests().Must().MatchName("^$"), []string{
			"ssca: testdata/skips/across/a/a_test.go:10:6: test Test_aaaaaaaa_Direct: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/a/a_test.go:22:6: test Test_bbbbbbbb_Method: name does not match ^$ [MatchName]",
			"ssca: testdata/skips/across/a/a_test.go:34:6: test Test_cccccccc_Through: name does not match ^$ [MatchName]",
		}},
	}
	for round := range 4 {
		for _, tc := range rules {
			t.Run(fmt.Sprintf("%s %d", tc.name, round), func(t *testing.T) {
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
}

func Test_xkstdn9shy_ALoadFromAnotherDirectoryNamesFilesRelativeToItsOwn(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	cases := []struct {
		name   string
		module string // the module, loaded first from ssca's directory
		dir    string // the directory the test then loads it from with Load()
		want   []string
	}{
		{"Check's reports", "testdata/report", "testdata/report/a", []string{
			`ssca: a.go:4:2: imports "os", which is forbidden [NotImport]`,
			`ssca: b.go:3:8: imports "os", which is forbidden [NotImport]`,
		}},
		{"the load's errors", "testdata/load/typeerrors", "testdata/load/typeerrors", []string{
			`a.go:3:13: cannot use "a" (untyped string constant) as int value in variable declaration`,
			`b.go:3:16: cannot use 2 (untyped int constant) as string value in variable declaration`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange: the module loaded from here first, its error, if any, the case's own; then the
			// test in tc.dir.
			_, _ = ssca.Load(ssca.Module(tc.module))
			t.Chdir(tc.dir)
			rec := record(t)

			// Act
			code, err := ssca.Load()

			// Assert
			code.Packages().AllowEmpty().Must().NotImport("os").Check(rec)
			if got := slices.Concat(problemsOf(err), rec.errors); !slices.Equal(got, tc.want) {
				t.Errorf("problems and reports %q, want %q", got, tc.want)
			}
		})
	}
}

func Test_vrkaapff6k_ALoadAfterAFileChangedLoadsAfresh(t *testing.T) {
	t.Parallel()
	const goMod = "module m\n\ngo 1.27\n"
	later := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name   string
		files  map[string]string
		change func(dir string) error
		want   []string // the reports of Funcs().Must().MatchName("^$") after the change
	}{
		{"a file added", map[string]string{"go.mod": goMod, "a.go": "package m\n\n// A is one.\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "b.go"), []byte("package m\n\n// B is one.\nfunc B() {}\n"), 0o600)
		}, []string{"/a.go:4:6: function A: name does not match ^$ [MatchName]", "/b.go:4:6: function B: name does not match ^$ [MatchName]"}},
		{"a file removed", map[string]string{"go.mod": goMod, "a.go": "package m\n\n// A is one.\nfunc A() {}\n", "b.go": "package m\n\n// B is one.\nfunc B() {}\n"}, func(dir string) error {
			return os.Remove(filepath.Join(dir, "b.go"))
		}, []string{"/a.go:4:6: function A: name does not match ^$ [MatchName]"}},
		{"a file rewritten with another size", map[string]string{"go.mod": goMod, "a.go": "package m\n\n// A is one.\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "a.go"), []byte("package m\n\n// AB is one.\nfunc AB() {}\n"), 0o600)
		}, []string{"/a.go:4:6: function AB: name does not match ^$ [MatchName]"}},
		{"a file rewritten with its size, at a later time", map[string]string{"go.mod": goMod, "a.go": "package m\n\n// A is one.\nfunc A() {}\n"}, func(dir string) error {
			path := filepath.Join(dir, "a.go")
			if err := os.WriteFile(path, []byte("package m\n\n// Z is one.\nfunc Z() {}\n"), 0o600); err != nil {
				return err
			}
			return os.Chtimes(path, later, later)
		}, []string{"/a.go:4:6: function Z: name does not match ^$ [MatchName]"}},
		{"a package added in a new directory", map[string]string{"go.mod": goMod, "a.go": "package m\n\n// A is one.\nfunc A() {}\n"}, func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "sub", "s.go"), []byte("package sub\n\n// S is one.\nfunc S() {}\n"), 0o600)
		}, []string{"/a.go:4:6: function A: name does not match ^$ [MatchName]", "/sub/s.go:4:6: function S: name does not match ^$ [MatchName]"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the module loaded once, then changed.
			dir := writeModule(t, tc.files)
			loaded(t, ssca.Module(dir))
			if err := tc.change(dir); err != nil {
				t.Fatal(err)
			}
			rec := record(t)

			// Act
			code, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, "")
			code.Funcs().Must().MatchName("^$").Check(rec)
			wantErrorsEndingIn(t, rec, tc.want)
		})
	}
}

func Test_eenq3af9j1_LoadsWithOtherOptOutsShareOneLoad(t *testing.T) {
	t.Parallel()
	// Arrange: a module whose var cache only an opt-out lets load, loaded once with it.
	dir := writeModule(t, map[string]string{
		"go.mod": "module shared\n\ngo 1.27\n",
		"p/p.go": "package p\n\nvar cache = map[string]int{}\n\n// Get reads the cache.\nfunc Get(k string) int { return cache[k] }\n",
	})
	optOut := ssca.OptOut(ssca.PackageVar, "shared/p.cache", "the fixture's cache")
	first := loaded(t, ssca.Module(dir), optOut)

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert: the Load without the opt-out gets the refusal, and one with it again the first's
	// parsed function, which a set operation keeps only when both hold it.
	wantProblemsEndingIn(t, err, []string{
		"/p/p.go:3:5: declares var shared/p.cache, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
	again := loaded(t, ssca.Module(dir), optOut)
	rec := record(t)
	first.Funcs().And(again.Funcs()).Must().MatchName("^$").Check(rec)
	wantErrorsEndingIn(t, rec, []string{"/p/p.go:6:6: function Get: name does not match ^$ [MatchName]"})
}
