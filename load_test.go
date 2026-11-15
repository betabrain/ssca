package ssca_test

import (
	"strings"
	"testing"

	"10kpm/ssca"
)

// The loader tests list what Load loaded by a condition that every file breaks:
// Files().Must().HaveNameMatching("^$").

func Test_brcdnw46_LoadResolvesDirectoryPatterns(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"recursive from the module root", "./testdata/load/tree/...", []string{
			"ssca: testdata/load/tree/a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/a_test.go:1:1: file a_test.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/b/b.go:1:1: file b.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/x_test.go:1:1: file x_test.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/tree.go:1:1: file tree.go: name does not match ^$ [HaveNameMatching]",
		}},
		{"one directory", "./testdata/load/tree/a", []string{
			"ssca: testdata/load/tree/a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/a_test.go:1:1: file a_test.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/x_test.go:1:1: file x_test.go: name does not match ^$ [HaveNameMatching]",
		}},
		{"recursive from a subdirectory", "./testdata/load/tree/a/...", []string{
			"ssca: testdata/load/tree/a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/a_test.go:1:1: file a_test.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/b/b.go:1:1: file b.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/tree/a/x_test.go:1:1: file x_test.go: name does not match ^$ [HaveNameMatching]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			code := ssca.Load(rec, tc.pattern)

			// Assert
			code.Files().Must().HaveNameMatching("^$").Check(rec)
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_ah731fk6_LoadHonoursBuildConstraints(t *testing.T) {
	t.Parallel()
	// Arrange: besides a.go, testdata/load/constraints holds a file behind //go:build ignore and a
	// plan9-only file, both with type errors that would fail the load.
	rec := record(t)

	// Act
	code := ssca.Load(rec, "./testdata/load/constraints/...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/constraints/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_qyfn5ss1_LoadSkipsCgoFiles(t *testing.T) {
	t.Parallel()
	// Arrange: besides a.go, testdata/load/cgo holds c.go, which imports C.
	rec := record(t)

	// Act
	code := ssca.Load(rec, "./testdata/load/cgo/...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/cgo/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_avwn01cy_LoadFailsOnBrokenCode(t *testing.T) {
	t.Parallel()
	const goMod = "module broken\n\ngo 1.27\n"
	cases := []struct {
		name    string
		files   map[string]string
		pattern string
		want    string
	}{
		{"syntax error", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nfunc f() { return ) }\n"}, "/...", "/a.go:3:19: "},
		{"type error", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nvar x int = \"s\"\n"}, "/...", "/a.go:3:13: "},
		{"third-party import", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nimport _ \"github.com/acme/lib\"\n"}, "/...", "/a.go:3:10: "},
		{"no package", map[string]string{"go.mod": goMod}, "/...", "matches no packages"},
		{"no directory", map[string]string{"go.mod": goMod}, "/missing/...", "does not exist"},
		{"no module", map[string]string{"a.go": "package a\n"}, "/...", "no go.mod"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			pattern := writeModule(t, tc.files) + tc.pattern

			// Act
			ssca.Load(rec, pattern)

			// Assert
			if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.want) {
				t.Errorf("fatal failures %q, want one containing %q", rec.fatals, tc.want)
			}
		})
	}
}

func Test_vmg0435b_LoadFailureIsOneFatalf(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/typeerrors holds a type error in each of its two files.
	rec := record(t)

	// Act
	ssca.Load(rec, "./testdata/load/typeerrors/...")

	// Assert
	if len(rec.fatals) != 1 {
		t.Fatalf("fatal failures %q, want exactly one", rec.fatals)
	}
	for _, want := range []string{"testdata/load/typeerrors/a.go:3:13: ", "testdata/load/typeerrors/b.go:3:16: "} {
		if !strings.Contains(rec.fatals[0], want) {
			t.Errorf("fatal failure %q does not name %q", rec.fatals[0], want)
		}
	}
}

func Test_q62497et_LoadFailsOnThirdPartyImportsOfTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/load/thirdparty, a.go imports nothing, the in-package test file imports
	// testify's assert and the external test file testify's require.
	rec := record(t)

	// Act
	ssca.Load(rec, "./testdata/load/thirdparty/...")

	// Assert
	if len(rec.fatals) != 1 {
		t.Fatalf("fatal failures %q, want exactly one", rec.fatals)
	}
	for _, want := range []string{
		"testdata/load/thirdparty/a_test.go:6:2: ", "github.com/stretchr/testify/assert",
		"testdata/load/thirdparty/x_test.go:6:2: ", "github.com/stretchr/testify/require",
	} {
		if !strings.Contains(rec.fatals[0], want) {
			t.Errorf("fatal failure %q does not name %q", rec.fatals[0], want)
		}
	}
}
