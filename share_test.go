package ssca_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"10kpm/ssca"
)

// A loaded Code is shared: by the tests that judge one module, at once, and by every Load of the
// module while its files are unchanged (decisions b1cgakjt and nehegqjq).

func Test_kn3vx0g0_ACodeSharedByParallelTestsJudgesAsOneOfItsOwn(t *testing.T) {
	t.Parallel()
	// One Code of testdata/skips/across, on which rules of every kind run at once, each several
	// times; a rule that wrote into the Code would race with the others under -race, or change what
	// they report.
	code := loaded(t, ssca.Module("testdata/skips/across"))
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
		{"types", code.Types().NonTest().Must().HaveDocComment(), nil},
		{"skips", code.Packages().At("across/a").Tests().Must().NotSkip(), []string{
			"ssca: testdata/skips/across/internal/testenv/testenv.go:8:2: test Test_aaaaaaaa_Direct skips in across/internal/testenv.Need [NotSkip]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:8:2: test Test_cccccccc_Through skips in across/internal/testenv.Need [NotSkip]",
			"ssca: testdata/skips/across/internal/testenv/testenv.go:16:2: test Test_bbbbbbbb_Method skips in across/internal/testenv.Env.Require [NotSkip]",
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

func Test_nmsrrrh1_ALoadFromAnotherDirectoryNamesFilesRelativeToItsOwn(t *testing.T) {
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

func Test_xaavhhhr_ALoadAfterAFileChangedLoadsAfresh(t *testing.T) {
	t.Parallel()
	const goMod = "module m\n\ngo 1.27\n"
	later := time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name   string
		files  map[string]string
		change func(dir string) error
		want   []string // the reports of Funcs().Must().MatchName("^$") after the change
	}{
		{"a file added", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "b.go"), []byte("package m\n\nfunc B() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function A: name does not match ^$ [MatchName]", "/b.go:3:6: function B: name does not match ^$ [MatchName]"}},
		{"a file removed", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n", "b.go": "package m\n\nfunc B() {}\n"}, func(dir string) error {
			return os.Remove(filepath.Join(dir, "b.go"))
		}, []string{"/a.go:3:6: function A: name does not match ^$ [MatchName]"}},
		{"a file rewritten with another size", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "a.go"), []byte("package m\n\nfunc AB() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function AB: name does not match ^$ [MatchName]"}},
		{"a file rewritten with its size, at a later time", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			path := filepath.Join(dir, "a.go")
			if err := os.WriteFile(path, []byte("package m\n\nfunc Z() {}\n"), 0o600); err != nil {
				return err
			}
			return os.Chtimes(path, later, later)
		}, []string{"/a.go:3:6: function Z: name does not match ^$ [MatchName]"}},
		{"a package added in a new directory", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "sub", "s.go"), []byte("package sub\n\nfunc S() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function A: name does not match ^$ [MatchName]", "/sub/s.go:3:6: function S: name does not match ^$ [MatchName]"}},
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
