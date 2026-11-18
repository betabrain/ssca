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
	// One Code of testdata/hollow, on which rules of every kind run at once, each several times; a
	// rule that wrote into the Code would race with the others under -race, or change what they
	// report.
	code := loaded(t, ssca.Module("testdata/hollow"))
	rules := []struct {
		name string
		rule checker
		want []string
	}{
		{"packages", code.Packages().Must().HaveNameMatching("^$"), []string{
			"ssca: testdata/hollow/cases/cases_test.go:1:1: package cases: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/gotos/gotos_test.go:1:1: package gotos: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/recovers/apart/apart.go:2:1: package apart: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/recovers/imports_test.go:1:1: package recovers: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/recovers/stop/stop.go:2:1: package stop: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/skips/skips_test.go:1:1: package skips: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/values/values_test.go:1:1: package values: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/writes/writes_test.go:1:1: package writes: name does not match ^$ [HaveNameMatching]",
		}},
		{"files", code.Files().That().AreNotTests().Must().HaveNameMatching("^$").NotCall("time.Now", "os.Exit"), []string{
			"ssca: testdata/hollow/recovers/apart/apart.go:2:1: file apart.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/recovers/stop/stop.go:2:1: file stop.go: name does not match ^$ [HaveNameMatching]",
		}},
		{"funcs", code.Funcs().Must().HaveNameMatching("^$"), []string{
			"ssca: testdata/hollow/recovers/apart/apart.go:5:6: function Apart: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/hollow/recovers/stop/stop.go:5:6: function Stop: name does not match ^$ [HaveNameMatching]",
		}},
		{"types", code.Types().AllowEmpty().Must().HaveDocComment(), nil},
		{"skips", code.Tests().That().InPackage("hollow/skips").Must().NotSkip(), []string{
			"ssca: testdata/hollow/skips/skips_test.go:10:23: test Test_dddddddd_ThroughAnInterfaceMethod skips in hollow/skips.env.Need [NotSkip]",
			"ssca: testdata/hollow/skips/skips_test.go:16:32: test Test_cccccccc_TypeParameter skips in hollow/skips.skipVia [NotSkip]",
			"ssca: testdata/hollow/skips/skips_test.go:20:2: test Test_aaaaaaaa_AnonymousInterface skips [NotSkip]",
			"ssca: testdata/hollow/skips/skips_test.go:25:2: test Test_bbbbbbbb_NamedInterface skips [NotSkip]",
		}},
		{"assertions", code.Tests().That().InPackage("hollow/gotos").Must().HaveAssertion(), []string{
			"ssca: testdata/hollow/gotos/gotos_test.go:9:3: test Test_aaaaaaaa_GotoPastTheAssert: a goto can jump past the Act or the Assert [HaveAssertion]",
			"ssca: testdata/hollow/gotos/gotos_test.go:27:4: test Test_bbbbbbbb_GotoInASubtest: a goto can jump past the Act or the Assert [HaveAssertion]",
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
		want   []string // the reports of Funcs().Must().HaveNameMatching("^$") after the change
	}{
		{"a file added", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "b.go"), []byte("package m\n\nfunc B() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function A: name does not match ^$ [HaveNameMatching]", "/b.go:3:6: function B: name does not match ^$ [HaveNameMatching]"}},
		{"a file removed", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n", "b.go": "package m\n\nfunc B() {}\n"}, func(dir string) error {
			return os.Remove(filepath.Join(dir, "b.go"))
		}, []string{"/a.go:3:6: function A: name does not match ^$ [HaveNameMatching]"}},
		{"a file rewritten with another size", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "a.go"), []byte("package m\n\nfunc AB() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function AB: name does not match ^$ [HaveNameMatching]"}},
		{"a file rewritten with its size, at a later time", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			path := filepath.Join(dir, "a.go")
			if err := os.WriteFile(path, []byte("package m\n\nfunc Z() {}\n"), 0o600); err != nil {
				return err
			}
			return os.Chtimes(path, later, later)
		}, []string{"/a.go:3:6: function Z: name does not match ^$ [HaveNameMatching]"}},
		{"a package added in a new directory", map[string]string{"go.mod": goMod, "a.go": "package m\n\nfunc A() {}\n"}, func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "sub", "s.go"), []byte("package sub\n\nfunc S() {}\n"), 0o600)
		}, []string{"/a.go:3:6: function A: name does not match ^$ [HaveNameMatching]", "/sub/s.go:3:6: function S: name does not match ^$ [HaveNameMatching]"}},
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
			code.Funcs().Must().HaveNameMatching("^$").Check(rec)
			wantErrorsEndingIn(t, rec, tc.want)
		})
	}
}
