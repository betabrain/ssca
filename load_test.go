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
	// testdata/load/tree's go.mod quotes its module path and comments its lines; a imports a/b by
	// that path.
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

func Test_d2dvjtd2_LoadReadsThreeDotsAsTheWorkingDirectoryAndBelow(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	// Arrange
	t.Chdir("testdata/load/tree")
	rec := record(t)

	// Act
	code := ssca.Load(rec, "...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
		"ssca: a/a_test.go:1:1: file a_test.go: name does not match ^$ [HaveNameMatching]",
		"ssca: a/b/b.go:1:1: file b.go: name does not match ^$ [HaveNameMatching]",
		"ssca: a/x_test.go:1:1: file x_test.go: name does not match ^$ [HaveNameMatching]",
		"ssca: tree.go:1:1: file tree.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_fd33sdjk_LoadSkipsVendorDirectories(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/vendored holds a.go and a package under vendor/.
	rec := record(t)

	// Act
	code := ssca.Load(rec, "./testdata/load/vendored/...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/vendored/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_ah731fk6_LoadHonoursBuildConstraints(t *testing.T) {
	t.Parallel()
	// Arrange: besides a.go, testdata/load/constraints holds a file behind //go:build ignore, a
	// plan9-only file (_GOOS) and a mips-only file (_GOARCH), each with a type error that would fail
	// the load.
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
	// Arrange: besides a.go, testdata/load/cgo holds c.go, which imports C, and tagged.go, built
	// only with cgo and holding a type error that would fail the load.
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
		{"third-party import in two packages", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"github.com/acme/lib\"\n",
			"sub/b.go": "package sub\n\nimport _ \"github.com/acme/lib\"\n",
		}, "/...", "/sub/b.go:3:10: could not import github.com/acme/lib (github.com/acme/lib is neither"},
		{"missing package of the module", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"broken/missing\"\n",
		}, "/...", "no package broken/missing in module broken"},
		{"standard library package not built for the host", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"syscall/js\"\n",
		}, "/...", "standard library package syscall/js: "},
		{"package vendored by the standard library", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"golang.org/x/net/dns/dnsmessage\"\n",
		}, "/...", "golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module broken"},
		{"package vendored by the standard library, beside the package that vendors it", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport (\n\t_ \"net\"\n\n\t_ \"golang.org/x/net/dns/dnsmessage\"\n)\n",
		}, "/...", "golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module broken"},
		{"import cycle", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"broken/sub\"\n",
			"sub/b.go": "package sub\n\nimport _ \"broken\"\n",
		}, "/...", "import cycle through broken"},
		{"no package", map[string]string{"go.mod": goMod}, "/...", "matches no packages"},
		{"no directory", map[string]string{"go.mod": goMod}, "/missing/...", "does not exist"},
		{"no module", map[string]string{"a.go": "package a\n"}, "/...", "no go.mod"},
		{"feature of a later release", map[string]string{
			"go.mod": "module broken\n\ngo 1.21\n", "a.go": "package broken\n\nfunc f() {\n\tfor range 3 {\n\t}\n}\n",
		}, "/...", "requires go1.22"},
		{"two packages in one directory", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n", "b.go": "package other\n",
		}, "/...", "found packages broken (a.go) and other (b.go)"},
		{"no module line", map[string]string{"go.mod": "go 1.27\n", "a.go": "package a\n"}, "/...", "/go.mod: no module line"},
		{"unreadable module", map[string]string{"go.mod/keep": "", "a.go": "package a\n"}, "/...", "/go.mod: read "},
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
	// Arrange: testdata/load/typeerrors holds a type error in each of its two files, and a test file,
	// so that both files are type-checked twice: alone and with the test file.
	rec := record(t)

	// Act
	ssca.Load(rec, "./testdata/load/typeerrors/...")

	// Assert
	if len(rec.fatals) != 1 {
		t.Fatalf("fatal failures %q, want exactly one", rec.fatals)
	}
	for _, want := range []string{"testdata/load/typeerrors/a.go:3:13: ", "testdata/load/typeerrors/b.go:3:16: "} {
		if n := strings.Count(rec.fatals[0], want); n != 1 {
			t.Errorf("fatal failure %q names %q %d times, want once", rec.fatals[0], want, n)
		}
	}
}

func Test_www8fges_LoadReportsSyntaxErrorsAlone(t *testing.T) {
	t.Parallel()
	// Arrange: a.go holds two syntax errors, and b.go uses what a.go would declare.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module broken\n\ngo 1.27\n",
		"a.go":   "package broken\n\nfunc A() { return ) }\n\nfunc B() { return ) }\n",
		"b.go":   "package broken\n\nvar b = A\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	if len(rec.fatals) != 1 {
		t.Fatalf("fatal failures %q, want exactly one", rec.fatals)
	}
	for _, want := range []string{"/a.go:3:19: ", "/a.go:5:12: "} {
		if n := strings.Count(rec.fatals[0], want); n != 1 {
			t.Errorf("fatal failure %q names %q %d times, want once", rec.fatals[0], want, n)
		}
	}
	if n := strings.Count(rec.fatals[0], ".go:"); n != 2 {
		t.Errorf("fatal failure %q names %d positions, want a.go's two syntax errors alone", rec.fatals[0], n)
	}
}

func Test_eyazerq4_LoadTellsTheModuleFromAPrefixOfItsPath(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/prefix is module str, and its a.go imports strings.
	rec := record(t)

	// Act
	code := ssca.Load(rec, "./testdata/load/prefix/...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/prefix/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
	})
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

func Test_e551m5wt_LoadChecksHelpersOfExternalTestsAgainstTheTestVariant(t *testing.T) {
	t.Parallel()
	// Arrange: package a has an in-package test file; package helper imports a; a's external test
	// imports both and uses helper's a.T where a.T is wanted, which go test builds: it compiles
	// helper anew against a with its in-package test files.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":           "module xhelper\n\ngo 1.27\n",
		"a/a.go":           "package a\n\n// T is a type.\ntype T struct{}\n",
		"a/a_test.go":      "package a\n\nfunc helperOfA() T { return T{} }\n",
		"a/x_test.go":      "package a_test\n\nimport (\n\t\"xhelper/a\"\n\t\"xhelper/helper\"\n)\n\nvar _ a.T = helper.Make()\n",
		"helper/helper.go": "package helper\n\nimport \"xhelper/a\"\n\n// Make makes an a.T.\nfunc Make() a.T { return a.T{} }\n",
	})

	// Act
	code := ssca.Load(rec, dir+"/...")

	// Assert
	code.Files().That().AreTests().Must().HaveNameMatching("^$").Check(rec)
	if len(rec.fatals) != 0 || len(rec.errors) != 2 {
		t.Errorf("fatal failures %q and errors %q, want no fatal one and one error for each of a's two test files", rec.fatals, rec.errors)
	}
}

func Test_ngf0zp9a_LoadFailsOnImportsFromANestedModule(t *testing.T) {
	t.Parallel()
	// Arrange: module outer holds the nested module outer/inner, which go build does not resolve as
	// a part of outer.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":          "module outer\n\ngo 1.27\n",
		"a.go":            "package outer\n\nimport _ \"outer/inner/deep\"\n",
		"inner/go.mod":    "module outer/inner\n\ngo 1.27\n",
		"inner/deep/b.go": "package deep\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], "/a.go:3:10: ") ||
		!strings.Contains(rec.fatals[0], "outer/inner/deep is in the nested module inner/go.mod") {
		t.Errorf("fatal failures %q, want one naming a.go:3:10 and the nested module inner/go.mod", rec.fatals)
	}
}

func Test_zae0md3x_LoadFollowsGosRuleForInternalPackages(t *testing.T) {
	t.Parallel()
	const goMod = "module inside\n\ngo 1.27\n"
	cases := []struct {
		name  string
		files map[string]string
		want  string // a part of the one fatal failure, "" for none
	}{
		{"internal package of the standard library", map[string]string{
			"go.mod": goMod, "a.go": "package inside\n\nimport _ \"internal/goarch\"\n",
		}, "/a.go:3:10: use of internal package internal/goarch not allowed"},
		{"nested internal package of the standard library", map[string]string{
			"go.mod": goMod, "a.go": "package inside\n\nimport _ \"crypto/internal/constanttime\"\n",
		}, "/a.go:3:10: use of internal package crypto/internal/constanttime not allowed"},
		{"internal package of the standard library, from a module whose path starts with its parent", map[string]string{
			"go.mod": "module crypto/inside\n\ngo 1.27\n", "a.go": "package inside\n\nimport _ \"crypto/internal/constanttime\"\n",
		}, "/a.go:3:10: use of internal package crypto/internal/constanttime not allowed"},
		{"internal package of the module, imported from outside its parent", map[string]string{
			"go.mod": goMod, "a/internal/x/x.go": "package x\n", "a/a.go": "package a\n\nimport _ \"inside/a/internal/x\"\n",
			"ab/ab_test.go": "package ab\n\nimport _ \"inside/a/internal/x\"\n",
		}, "/ab/ab_test.go:3:10: use of internal package inside/a/internal/x not allowed"},
		{"internal package of the module, imported from inside its parent", map[string]string{
			"go.mod": goMod, "internal/x/x.go": "package x\n", "a/internal/y/y.go": "package y\n",
			"a/a.go":      "package a\n\nimport (\n\t_ \"inside/a/internal/y\"\n\t_ \"inside/internal/x\"\n)\n",
			"a/c/c.go":    "package c\n\nimport _ \"inside/a/internal/y\"\n",
			"a/x_test.go": "package a_test\n\nimport _ \"inside/a/internal/y\"\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			pattern := writeModule(t, tc.files) + "/..."

			// Act
			ssca.Load(rec, pattern)

			// Assert
			switch {
			case tc.want == "" && len(rec.fatals) != 0:
				t.Errorf("fatal failures %q, want none", rec.fatals)
			case tc.want != "" && (len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.want)):
				t.Errorf("fatal failures %q, want one containing %q", rec.fatals, tc.want)
			}
		})
	}
}

func Test_zanhzyjr_LoadResolvesRequiredModulesToOpaquePackages(t *testing.T) {
	t.Parallel()
	// Arrange: module req requires example.com/dep by a require line and example.com/blockdep in a
	// require block; a.go and its test file use both beside one call of time.Now.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module req\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n\nrequire (\n\texample.com/blockdep v1.2.0 // indirect\n)\n",
		"a.go": "package req\n\nimport (\n\t\"time\"\n\n\tb \"example.com/blockdep/sub\"\n\t\"example.com/dep\"\n)\n\n" +
			"// Stamp stamps.\nfunc Stamp() any {\n\tb.Use(dep.Value)\n\treturn dep.Make(time.Now()).Field\n}\n",
		"a_test.go": "package req\n\nimport (\n\t\"testing\"\n\n\t\"example.com/dep\"\n)\n\nfunc TestStamp(t *testing.T) { dep.Check(t, Stamp()) }\n",
	})
	code := ssca.Load(rec, dir+"/...")

	// Act
	code.Packages().Must().NotCall("time.Now").Check(rec)

	// Assert
	if len(rec.fatals) != 0 || len(rec.errors) != 1 || !strings.HasSuffix(rec.errors[0], "/a.go:13:18: uses time.Now [NotCall]") {
		t.Errorf("fatal failures %q and errors %q, want none and one at a.go:13:18 for time.Now", rec.fatals, rec.errors)
	}
}

func Test_vjxrs9qt_RequiredImportsTakeTheirAssumedNames(t *testing.T) {
	t.Parallel()
	// Arrange: two required packages imported without a name of their own and used by the names
	// goimports assumes for them.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module named\n\ngo 1.27\n\nrequire (\n\texample.com/go-dep/v2 v2.0.0\n\texample.com/yaml.v3 v3.0.0\n)\n",
		"a.go": "package named\n\nimport (\n\t\"example.com/go-dep/v2\"\n\t\"example.com/yaml.v3\"\n)\n\n" +
			"// Both uses both.\nfunc Both() { dep.Run(yaml.Node{}) }\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	if len(rec.fatals) != 0 {
		t.Errorf("fatal failures %q, want none", rec.fatals)
	}
}

func Test_mhnx11gc_LoadReadsNoFileOfARequiredModule(t *testing.T) {
	t.Parallel()
	// Arrange: module main requires example.com/dep and replaces it by the directory dep beside it,
	// whose only file does not type-check.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"main/go.mod": "module main\n\ngo 1.27\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n",
		"main/a.go":   "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Run() }\n",
		"dep/go.mod":  "module example.com/dep\n\ngo 1.27\n",
		"dep/dep.go":  "package dep\n\nvar x int = \"not an int\"\n",
	})

	// Act
	ssca.Load(rec, dir+"/main/...")

	// Assert
	if len(rec.fatals) != 0 {
		t.Errorf("fatal failures %q, want none", rec.fatals)
	}
}

func Test_c6g9nw54_LoadSkipsTheDirectoriesGoModIgnores(t *testing.T) {
	t.Parallel()
	// testdata/load/ignore's go.mod ignores ./junk by a line, and deep and "./quoted" in a block;
	// every directory holds one file, b holds only b/deep/c, and a/junk is no ./junk.
	cases := []struct {
		name    string
		pattern string
		want    []string // the errors of HaveNameMatching("^$"), one for each file loaded
		fatal   string   // a part of the one fatal failure, "" for none
	}{
		{"the module and below", "./testdata/load/ignore/...", []string{
			"ssca: testdata/load/ignore/a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/ignore/a/junk/k.go:1:1: file k.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/ignore/deepx/x.go:1:1: file x.go: name does not match ^$ [HaveNameMatching]",
		}, ""},
		{"a directory holding an ignored one", "./testdata/load/ignore/a/...", []string{
			"ssca: testdata/load/ignore/a/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/load/ignore/a/junk/k.go:1:1: file k.go: name does not match ^$ [HaveNameMatching]",
		}, ""},
		{"an ignored directory alone", "./testdata/load/ignore/junk", []string{
			"ssca: testdata/load/ignore/junk/j.go:1:1: file j.go: name does not match ^$ [HaveNameMatching]",
		}, ""},
		{"an ignored directory and below", "./testdata/load/ignore/junk/...", nil, "matches no packages"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			code := ssca.Load(rec, tc.pattern)

			// Assert
			if tc.fatal != "" {
				if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.fatal) {
					t.Errorf("fatal failures %q, want one containing %q", rec.fatals, tc.fatal)
				}
				return
			}
			code.Files().Must().HaveNameMatching("^$").Check(rec)
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_gjqf6jk5_LoadReadsARequireBlockWithoutASpace(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/requireparen's go.mod requires example.com/dep in a block opened by
	// require(, and a.go uses the package.
	rec := record(t)

	// Act
	code := ssca.Load(rec, "./testdata/load/requireparen/...")

	// Assert
	code.Files().Must().HaveNameMatching("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/requireparen/a.go:1:1: file a.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_vfxnrjmx_LoadFailsOnAnImportCycleThroughATestFile(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/load/testcycle, p's in-package test file imports q, which imports r,
	// which imports p; p's external test file imports q too, which go test allows.
	rec := record(t)
	const want = "testdata/load/testcycle/p/p_test.go:6:2: import cycle not allowed in test: testcycle/q imports testcycle/p"

	// Act
	ssca.Load(rec, "./testdata/load/testcycle/...")

	// Assert
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], want) || strings.Contains(rec.fatals[0], "x_test.go") {
		t.Errorf("fatal failures %q, want one containing %q and nothing of x_test.go", rec.fatals, want)
	}
}

func Test_fbeshbtb_LoadFailsOnImportsOfTheGoCommandsModule(t *testing.T) {
	t.Parallel()
	const goMod = "module importscmd\n\ngo 1.27\n"
	cases := []struct {
		name string
		path string
	}{
		{"a package cmd vendors", "cmd/vendor/golang.org/x/mod/semver"},
		{"a command", "cmd/gofmt"},
		{"cmd itself", "cmd"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			pattern := writeModule(t, map[string]string{"go.mod": goMod, "a.go": "package importscmd\n\nimport _ \"" + tc.path + "\"\n"}) + "/..."
			want := "/a.go:3:10: could not import " + tc.path + " (" + tc.path + " is in cmd, the go command's own module, which no module can import)"

			// Act
			ssca.Load(rec, pattern)

			// Assert
			if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], want) {
				t.Errorf("fatal failures %q, want one containing %q", rec.fatals, want)
			}
		})
	}
}

func Test_jz25qtd1_LoadKeepsTheMembersOfOpaqueEmbeddedTypesUntyped(t *testing.T) {
	t.Parallel()
	// a.go embeds example.com/dep's Base in T, through inner in U, and its Iface in I, and uses what
	// only they declare; go build compiles it when dep declares them.
	const goMod = "module embeds\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n"
	const a = "package embeds\n\nimport (\n\t\"io\"\n\n\t\"example.com/dep\"\n)\n\n" +
		"// T embeds Base.\ntype T struct{ dep.Base }\n\ntype inner struct{ *dep.Base }\n\n// U embeds Base through inner.\ntype U struct{ inner }\n\n" +
		"// I embeds Iface.\ntype I interface{ dep.Iface }\n\n" +
		"// F uses the members only dep declares.\nfunc F(t T, u U, i I) {\n\tt.Method()\n\tu.Method()\n\t_ = u.inner.Field\n\ti.Do()\n}\n\n" +
		"var _ io.Reader = T{}\n\nvar _ io.Reader = &U{}\n"
	cases := []struct {
		name  string
		extra string
		want  string // a part of the one fatal failure, "" for none
	}{
		{"members and interfaces", "", ""},
		{"a type that is no interface", "\nvar _ int = T{}\n", "/a.go:32:13: cannot use T{}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			pattern := writeModule(t, map[string]string{"go.mod": goMod, "a.go": a + tc.extra}) + "/..."

			// Act
			ssca.Load(rec, pattern)

			// Assert
			switch {
			case tc.want == "" && len(rec.fatals) != 0:
				t.Errorf("fatal failures %q, want none", rec.fatals)
			case tc.want != "" && (len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.want)):
				t.Errorf("fatal failures %q, want one containing %q", rec.fatals, tc.want)
			}
		})
	}
}

func Test_p21tydck_LoadFailsOnMalformedImportPaths(t *testing.T) {
	t.Parallel()
	// Beside the module m in mod lies outside, whose only file does not type-check: a load that reads
	// it reports that.
	cases := []struct {
		name string
		path string
		want string
	}{
		{"an element ..", "m/../outside", `malformed import path "m/../outside": invalid path element ".."`},
		{"a double slash", "m//outside", `malformed import path "m//outside": double slash`},
		{"a trailing dot", "m/x.", `malformed import path "m/x.": trailing dot in path element`},
		{"a name Windows reserves", "m/aux.d", `malformed import path "m/aux.d": "aux" disallowed as path element component on Windows`},
		{"a character outside ASCII", "m/é", `malformed import path "m/é": invalid char 'é'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			dir := writeModule(t, map[string]string{
				"outside/o.go": "package outside\n\nvar x int = \"not an int\"\n",
				"mod/go.mod":   "module m\n\ngo 1.27\n",
				"mod/a.go":     "package m\n\nimport _ \"" + tc.path + "\"\n",
			})

			// Act
			ssca.Load(rec, dir+"/mod")

			// Assert
			if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], "/mod/a.go:3:10: could not import "+tc.path+" ("+tc.want+")") ||
				strings.Contains(rec.fatals[0], "o.go") {
				t.Errorf("fatal failures %q, want one at mod/a.go:3:10 containing %q and nothing of outside", rec.fatals, tc.want)
			}
		})
	}
}

func Test_c50r3yfx_LoadFailsOnImportsOfPrograms(t *testing.T) {
	t.Parallel()
	// Arrange: lib imports the command tool; tool's external test imports it too, from its own
	// directory.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":       "module m\n\ngo 1.27\n",
		"tool/main.go": "package main\n\n// Helper helps.\nfunc Helper() int { return 1 }\n\nfunc main() {}\n",
		"tool/main_test.go": "package main_test\n\nimport (\n\t\"testing\"\n\n\ttool \"m/tool\"\n)\n\n" +
			"func TestHelper(t *testing.T) { _ = tool.Helper() }\n",
		"lib/lib.go": "package lib\n\nimport tool \"m/tool\"\n\n// Use uses the tool.\nvar Use = tool.Helper\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	const want = "/lib/lib.go:3:8: import \"m/tool\" is a program, not an importable package"
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], want) || strings.Contains(rec.fatals[0], "main_test.go") {
		t.Errorf("fatal failures %q, want one containing %q and nothing of main_test.go", rec.fatals, want)
	}
}

func Test_s9jkts8c_LoadReportsSyntaxErrorsOfImportedPackagesAlone(t *testing.T) {
	t.Parallel()
	// Arrange: the pattern matches a, which imports b; b.go does not parse, and c.go uses what it
	// would declare.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module broken\n\ngo 1.27\n",
		"b/b.go": "package b\n\nfunc F() int { return 1 \n",
		"b/c.go": "package b\n\nfunc G() int { return F() }\n",
		"a/a.go": "package a\n\nimport \"broken/b\"\n\nfunc A() int { return b.F() + b.G() }\n",
	})

	// Act
	ssca.Load(rec, dir+"/a")

	// Assert
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], "/b/b.go:4:1: ") || strings.Count(rec.fatals[0], ".go:") != 1 {
		t.Errorf("fatal failures %q, want one naming b.go's syntax error alone", rec.fatals)
	}
}

func Test_cbw3raqv_RequiredImportsTakeTheNameGoimportsAssumesAfterAnyVersion(t *testing.T) {
	t.Parallel()
	// Arrange: three required packages whose paths end in v1, v0 and v01, used by the names before.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module versions\n\ngo 1.27\n\nrequire (\n\texample.com/foo v1.0.0\n\texample.com/bar v0.1.0\n\texample.com/baz v0.1.0\n)\n",
		"a.go": "package versions\n\nimport (\n\t\"example.com/bar/v0\"\n\t\"example.com/baz/v01\"\n\t\"example.com/foo/v1\"\n)\n\n" +
			"// Use uses all three.\nfunc Use() { foo.Run(bar.Value, baz.Value) }\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	if len(rec.fatals) != 0 {
		t.Errorf("fatal failures %q, want none", rec.fatals)
	}
}

func Test_nssc3psq_LoadDropsUndefinedNamesOfAFileThatDotImportsARequiredPackage(t *testing.T) {
	t.Parallel()
	// Arrange: a.go dot-imports the required example.com/dep and calls Answer; b.go calls missing,
	// which nothing declares.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module dots\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n",
		"a.go":   "package dots\n\nimport . \"example.com/dep\"\n\n// F uses what dep declares.\nfunc F() int { return Answer() }\n",
		"b.go":   "package dots\n\n// G uses what nothing declares.\nfunc G() int { return missing() }\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], "/b.go:4:23: undefined: missing") || strings.Contains(rec.fatals[0], "/a.go:") {
		t.Errorf("fatal failures %q, want one naming b.go's undefined missing and nothing of a.go", rec.fatals)
	}
}

func Test_qmm2tv9z_LoadFailsOnUnusedImportsOfRequiredPackages(t *testing.T) {
	t.Parallel()
	// Arrange: a.go imports the required example.com/dep and b.go imports it as d, neither using it;
	// c.go dot-imports it and e.go imports it blank, and d.go uses it.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module unused\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n",
		"a.go":   "package unused\n\nimport \"example.com/dep\"\n",
		"b.go":   "package unused\n\nimport d \"example.com/dep\"\n",
		"c.go":   "package unused\n\nimport . \"example.com/dep\"\n",
		"d.go":   "package unused\n\nimport \"example.com/dep\"\n\n// F uses dep.\nfunc F() int { return dep.Answer() }\n",
		"e.go":   "package unused\n\nimport _ \"example.com/dep\"\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	wants := []string{`/a.go:3:8: "example.com/dep" imported and not used`, `/b.go:3:8: "example.com/dep" imported as d and not used`}
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], wants[0]) || !strings.Contains(rec.fatals[0], wants[1]) ||
		strings.Count(rec.fatals[0], ".go:") != 2 {
		t.Errorf("fatal failures %q, want one naming %q and %q alone", rec.fatals, wants[0], wants[1])
	}
}

func Test_b96z6afa_LoadFailsOnFunctionsWithoutABody(t *testing.T) {
	t.Parallel()
	const goMod = "module bodies\n\ngo 1.27\n"
	cases := []struct {
		name  string
		files map[string]string
		want  string // a part of the one fatal failure, "" for none
	}{
		{"no other source", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\nfunc F() int\n",
		}, "/a.go:3:6: missing function body"},
		{"an external test file beside assembly", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n", "a.s": "", "x_test.go": "package bodies_test\n\nfunc helper() int\n",
		}, "/x_test.go:3:6: missing function body"},
		{"assembly beside it, and a linkname", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\n// F is written in assembly.\nfunc F() int\n", "a.s": "",
			"link/l.go": "package link\n\nimport _ \"unsafe\"\n\n//go:linkname now runtime.nanotime\nfunc now() int64\n",
		}, ""},
		{"a wasmimport, and no other source", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\n// host is imported from the host.\n//\n//go:wasmimport env host\nfunc host() int32\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			pattern := writeModule(t, tc.files) + "/..."

			// Act
			ssca.Load(rec, pattern)

			// Assert
			switch {
			case tc.want == "" && len(rec.fatals) != 0:
				t.Errorf("fatal failures %q, want none", rec.fatals)
			case tc.want != "" && (len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.want)):
				t.Errorf("fatal failures %q, want one containing %q", rec.fatals, tc.want)
			}
		})
	}
}

func Test_ank8r0z1_LoadFailsOnImportPathsThatDifferOnlyInCase(t *testing.T) {
	t.Parallel()
	// Arrange: a.go imports m/sub and m/Sub. Where the file system tells case, sub and Sub are two
	// directories; where it ignores it, they are one, which holds both files.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod":   "module m\n\ngo 1.27\n",
		"sub/s.go": "package sub\n\n// F is one.\nfunc F() int { return 1 }\n",
		"Sub/t.go": "package sub\n\n// G is two.\nfunc G() int { return 2 }\n",
		"a.go":     "package m\n\nimport (\n\t\"m/sub\"\n\tother \"m/Sub\"\n)\n\n// H adds.\nfunc H() int { return sub.F() + other.G() }\n",
	})

	// Act
	ssca.Load(rec, dir+"/...")

	// Assert
	const want = `case-insensitive import collision: "m/sub" and "m/Sub"`
	if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], want) {
		t.Errorf("fatal failures %q, want one containing %q", rec.fatals, want)
	}
}
