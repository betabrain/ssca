package ssca_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The loader tests list what Load loaded by a condition that every file breaks:
// Files().Must().MatchName("^$").

func Test_y2bs1kbj27_LoadLoadsEveryPackageOfTheModule(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/tree's go.mod quotes its module path and comments its lines; a imports
	// a/b by that path. Beside them lie .hidden, _skip, a/testdata and the nested module nested,
	// each holding a Go file.
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module("testdata/load/tree"))
	// Assert
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/tree/a/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/tree/a/a_test.go:1:1: file a_test.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/tree/a/b/b.go:1:1: file b.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/tree/a/x_test.go:1:1: file x_test.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/tree/tree.go:1:1: file tree.go: name does not match ^$ [MatchName]",
	})
}

func Test_rea48dda8e_LoadWithoutAnOptionLoadsTheModuleTheTestRunsIn(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	cases := []struct {
		name string
		dir  string
		want []string
	}{
		{"in the module's root", "testdata/load/tree", []string{
			"ssca: a/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
			"ssca: a/a_test.go:1:1: file a_test.go: name does not match ^$ [MatchName]",
			"ssca: a/b/b.go:1:1: file b.go: name does not match ^$ [MatchName]",
			"ssca: a/x_test.go:1:1: file x_test.go: name does not match ^$ [MatchName]",
			"ssca: tree.go:1:1: file tree.go: name does not match ^$ [MatchName]",
		}},
		{"below the module's root", "testdata/load/tree/a/b", []string{
			"ssca: ../../tree.go:1:1: file tree.go: name does not match ^$ [MatchName]",
			"ssca: ../a.go:1:1: file a.go: name does not match ^$ [MatchName]",
			"ssca: ../a_test.go:1:1: file a_test.go: name does not match ^$ [MatchName]",
			"ssca: ../x_test.go:1:1: file x_test.go: name does not match ^$ [MatchName]",
			"ssca: b.go:1:1: file b.go: name does not match ^$ [MatchName]",
		}},
		{"in a nested module", "testdata/load/tree/nested", []string{
			"ssca: n.go:1:1: file n.go: name does not match ^$ [MatchName]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			t.Chdir(tc.dir)
			rec := record(t)

			// Act
			code, err := ssca.Load()
			// Assert
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			code.Files().Must().MatchName("^$").Check(rec)
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_s3fc7sq0x3_LoadWithoutAnOptionFailsWhereNoGoModLiesAbove(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	// Arrange: a temporary directory, which lies in no module.
	t.Chdir(t.TempDir())

	// Act
	_, err := ssca.Load()

	// Assert
	if problems := problemsOf(err); !slices.Equal(problems, []string{"no go.mod in . or any directory above it"}) {
		t.Errorf("Load(): %v, want one problem: no go.mod in . or any directory above it", err)
	}
}

func Test_fby4c519m3_ModuleNamesAModulesRoot(t *testing.T) {
	t.Parallel()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	absolute := filepath.Join(wd, "testdata", "load", "prefix")
	// A temporary directory lies in no module.
	noModule := writeModule(t, map[string]string{"a.go": "package a\n"})
	noModuleName, err := filepath.Rel(wd, noModule)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		dir  string
		want string // the one problem, "" for none
	}{
		{"a root", "testdata/load/prefix", ""},
		{"a root by its absolute path", absolute, ""},
		{"a root below the directory the test runs in, by ./", "./testdata/load/prefix", ""},
		{
			"a directory below a root", "testdata/load/tree/a",
			"testdata/load/tree/a is no module root: the root of the module that holds it is testdata/load/tree",
		},
		{
			"a directory below a root, deeper", "testdata/load/tree/a/b",
			"testdata/load/tree/a/b is no module root: the root of the module that holds it is testdata/load/tree",
		},
		{"a directory that does not exist", "testdata/missing", "directory testdata/missing does not exist"},
		{"a file", "testdata/load/tree/tree.go", "testdata/load/tree/tree.go is not a directory"},
		{
			"a directory with no go.mod in it or above it", noModule,
			"no go.mod in " + filepath.ToSlash(noModuleName) + " or any directory above it",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing beyond the case.

			// Act
			_, err := ssca.Load(ssca.Module(tc.dir))

			// Assert
			want := []string{tc.want}
			if tc.want == "" {
				want = nil
			}
			if problems := problemsOf(err); !slices.Equal(problems, want) || (tc.want == "") != (err == nil) {
				t.Errorf("Load(Module(%q)): %v, want the problems %q", tc.dir, err, want)
			}
		})
	}
}

func Test_qr5p23cr0t_LoadReturnsTheCodeOrTheZeroCodeAndALoadError(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		dir      string
		wantErr  bool
		wantRule []string // what a rule on the Code reports
	}{
		{"a module that loads", "testdata/load/prefix", false, []string{
			"ssca: testdata/load/prefix/a.go:1:1: package str: name does not match ^$ [MatchName]",
		}},
		{"a module that does not", "testdata/load/typeerrors", true, []string{
			`ssca: Packages().Must().MatchName("^$"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)

			// Act
			code, err := ssca.Load(ssca.Module(tc.dir))

			// Assert
			var loadErr ssca.LoadError
			if tc.wantErr != errors.As(err, &loadErr) || tc.wantErr != (err != nil) {
				t.Errorf("Load(Module(%q)): %v, want a LoadError: %t", tc.dir, err, tc.wantErr)
			}
			if tc.wantErr && len(loadErr.Problems()) == 0 {
				t.Errorf("Load(Module(%q)): a LoadError without problems", tc.dir)
			}
			code.Packages().Must().MatchName("^$").Check(rec)
			wantErrors(t, rec, tc.wantRule)
		})
	}
}

func Test_swxmkxscd1_LoadRefusesInvalidOptions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    string // the LoadError's text
	}{
		{"a nil option", []ssca.Option{nil}, "ssca: Load(nil): an Option is nil"},
		{
			"an empty directory",
			[]ssca.Option{ssca.Module("")},
			`ssca: Load(Module("")): Module(""): an empty directory names no module`,
		},
		{
			"two modules",
			[]ssca.Option{ssca.Module("testdata/missing"), ssca.Module("testdata/gone")},
			`ssca: Load(Module("testdata/missing"), Module("testdata/gone")): 2 Module options, and a Load loads one module`,
		},
		{
			"all three",
			[]ssca.Option{ssca.Module(""), nil, ssca.Module("testdata/missing")},
			`ssca: Load(Module(""), nil, Module("testdata/missing")): Module(""): an empty directory names no module` + "\n" +
				"an Option is nil\n2 Module options, and a Load loads one module",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing beyond the case; a load that read a directory named would report that it
			// does not exist.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			var loadErr ssca.LoadError
			if !errors.As(err, &loadErr) || err.Error() != tc.want {
				t.Errorf("Load: %v, want a LoadError %q", err, tc.want)
			}
		})
	}
}

func Test_y26v6qng1w_LoadSkipsVendorDirectories(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/vendored holds a.go and a package under vendor/.
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module("testdata/load/vendored"))

	// Assert
	wantLoadError(t, err, "")
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/vendored/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
	})
}

func Test_gdvwrz8xx5_LoadRefusesAFileNoConfigurationBuilds(t *testing.T) {
	t.Parallel()
	// Arrange: besides a.go and c.go, which imports C and is refused for it alone,
	// testdata/load/constraints holds a file behind //go:build ignore, one behind //go:build cgo, a
	// plan9-only file and its test file (_GOOS) and a mips-only file (_GOARCH), each of the last
	// three with a type error; no test host is plan9 or mips.
	const refused = ": no declared build configuration builds it [Unbuilt]"

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/constraints"))

	// Assert
	want := []string{
		"testdata/load/constraints/a_mips.go:1:1" + refused,
		"testdata/load/constraints/a_plan9.go:1:1" + refused,
		"testdata/load/constraints/a_plan9_test.go:1:1" + refused,
		"testdata/load/constraints/c.go:3:8: imports C, which cgo would build with code no rule reads [Cgo]",
		"testdata/load/constraints/ignored.go:1:1" + refused,
		"testdata/load/constraints/tagged.go:1:1" + refused,
	}
	if problems := problemsOf(err); !slices.Equal(problems, want) {
		t.Errorf("Load: %v\nwant the problems:\n%s", err, strings.Join(want, "\n"))
	}
}

func Test_b4g568596y_LoadRefusesFilesImportingC(t *testing.T) {
	t.Parallel()
	// Arrange: besides a.go, testdata/load/cgo holds c.go, which imports C and would not type-check
	// with cgo disabled, an in-package and an external test file that import C, which go/build
	// fails on, and c_plan9.go, which imports C and which no configuration builds.
	const cgo = ": imports C, which cgo would build with code no rule reads [Cgo]"

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/cgo"))

	// Assert
	want := []string{
		"testdata/load/cgo/c.go:3:8" + cgo,
		"testdata/load/cgo/c_plan9.go:1:1: no declared build configuration builds it [Unbuilt]",
		"testdata/load/cgo/c_test.go:3:8" + cgo,
		"testdata/load/cgo/x_test.go:4:2" + cgo,
	}
	if problems := problemsOf(err); !slices.Equal(problems, want) {
		t.Errorf("Load: %v\nwant the problems:\n%s", err, strings.Join(want, "\n"))
	}
}

func Test_dmy929dzcg_LoadFailsOnBrokenCode(t *testing.T) {
	t.Parallel()
	const goMod = "module broken\n\ngo 1.27\n"
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"syntax error", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nfunc f() { return ) }\n"}, "/a.go:3:19: "},
		{"type error", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nvar x int = \"s\"\n"}, "/a.go:3:13: "},
		{"third-party import", map[string]string{"go.mod": goMod, "a.go": "package broken\n\nimport _ \"github.com/acme/lib\"\n"}, "/a.go:3:10: "},
		{"third-party import in two packages", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"github.com/acme/lib\"\n",
			"sub/b.go": "package sub\n\nimport _ \"github.com/acme/lib\"\n",
		}, "/sub/b.go:3:10: could not import github.com/acme/lib (github.com/acme/lib is neither"},
		{"missing package of the module", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"broken/missing\"\n",
		}, "no package broken/missing in module broken"},
		{"standard library package not built for the host", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"syscall/js\"\n",
		}, "standard library package syscall/js: "},
		{"package vendored by the standard library", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"golang.org/x/net/dns/dnsmessage\"\n",
		}, "golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module broken"},
		{"package vendored by the standard library, beside the package that vendors it", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport (\n\t_ \"net\"\n\n\t_ \"golang.org/x/net/dns/dnsmessage\"\n)\n",
		}, "golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module broken"},
		{"import cycle", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n\nimport _ \"broken/sub\"\n",
			"sub/b.go": "package sub\n\nimport _ \"broken\"\n",
		}, "import cycle through broken"},
		{"no package", map[string]string{"go.mod": goMod}, "module broken holds no package"},
		{
			"no package but in a skipped directory",
			map[string]string{"go.mod": goMod, "testdata/a.go": "package a\n"},
			"module broken holds no package",
		},
		{"feature of a later release", map[string]string{
			"go.mod": "module broken\n\ngo 1.21\n", "a.go": "package broken\n\nfunc f() {\n\tfor range 3 {\n\t}\n}\n",
		}, "requires go1.22"},
		{"two packages in one directory", map[string]string{
			"go.mod": goMod, "a.go": "package broken\n", "b.go": "package other\n",
		}, "found packages broken (a.go) and other (b.go)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			dir := writeModule(t, tc.files)

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, tc.want)
		})
	}
}

func Test_cm04w378mx_LoadFailsOnAGoModWithoutAModulePathOrUnreadable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no module line", map[string]string{"go.mod": "go 1.27\n", "a.go": "package a\n"}, "/go.mod: no module line"},
		{"a module line without a path", map[string]string{"go.mod": "module\n\ngo 1.27\n", "a.go": "package a\n"}, "/go.mod: no module line"},
		{"a module line with two paths", map[string]string{"go.mod": "module a b\n\ngo 1.27\n", "a.go": "package a\n"}, "/go.mod: no module line"},
		{"unreadable module", map[string]string{"go.mod/keep": "", "a.go": "package a\n"}, "/go.mod: read "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			dir := writeModule(t, tc.files)

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, tc.want)
		})
	}
}

func Test_af9e6k1kn3_LoadReturnsEveryErrorOnceInOneLoadError(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/typeerrors holds a type error in each of its two files, and a test file,
	// so that both files are type-checked twice: alone and with the test file.
	want := []string{
		`testdata/load/typeerrors/a.go:3:13: cannot use "a" (untyped string constant) as int value in variable declaration`,
		`testdata/load/typeerrors/b.go:3:16: cannot use 2 (untyped int constant) as string value in variable declaration`,
	}

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/typeerrors"))

	// Assert
	if problems := problemsOf(err); !slices.Equal(problems, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(problems, "\n"), strings.Join(want, "\n"))
	}
	if text := `ssca: Load(Module("testdata/load/typeerrors")): ` + strings.Join(want, "\n"); err == nil || err.Error() != text {
		t.Errorf("Load: %v, want the text %q", err, text)
	}
}

func Test_bc3g3b94fw_LoadReportsSyntaxErrorsAlone(t *testing.T) {
	t.Parallel()
	// Arrange: a.go holds two syntax errors, and b.go uses what a.go would declare.
	dir := writeModule(t, map[string]string{
		"go.mod": "module broken\n\ngo 1.27\n",
		"a.go":   "package broken\n\nfunc A() { return ) }\n\nfunc B() { return ) }\n",
		"b.go":   "package broken\n\nvar b = A\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	problems := problemsOf(err)
	if len(problems) != 2 || !strings.HasSuffix(problems[0], "/a.go:3:19: expected operand, found ')'") ||
		!strings.Contains(problems[1], "/a.go:5:12: ") {
		t.Errorf("Load: %v, want a.go's two syntax errors alone", err)
	}
}

func Test_y8ptgg1q24_LoadTellsTheModuleFromAPrefixOfItsPath(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/prefix is module str, and its a.go imports strings.
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module("testdata/load/prefix"))

	// Assert
	wantLoadError(t, err, "")
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/prefix/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
	})
}

func Test_rw6rc7vkz5_LoadFailsOnThirdPartyImportsOfTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/load/thirdparty, a.go imports nothing, the in-package test file imports
	// testify's assert and the external test file testify's require.

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/thirdparty"))

	// Assert
	for _, want := range []string{
		"testdata/load/thirdparty/a_test.go:6:2: ", "github.com/stretchr/testify/assert",
		"testdata/load/thirdparty/x_test.go:6:2: ", "github.com/stretchr/testify/require",
	} {
		wantLoadError(t, err, want)
	}
}

func Test_m5kyshp794_LoadChecksHelpersOfExternalTestsAgainstTheTestVariant(t *testing.T) {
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
	code, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantLoadError(t, err, "")
	code.Files().Test().Must().MatchName("^$").Check(rec)
	if len(rec.errors) != 2 {
		t.Errorf("errors %q, want one error for each of a's two test files", rec.errors)
	}
}

func Test_bn0x5brs23_LoadFailsOnImportsFromANestedModule(t *testing.T) {
	t.Parallel()
	// Arrange: module outer holds the nested module outer/inner, which go build does not resolve as
	// a part of outer.
	dir := writeModule(t, map[string]string{
		"go.mod":          "module outer\n\ngo 1.27\n",
		"a.go":            "package outer\n\nimport _ \"outer/inner/deep\"\n",
		"inner/go.mod":    "module outer/inner\n\ngo 1.27\n",
		"inner/deep/b.go": "package deep\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantLoadError(t, err, "/a.go:3:10: ")
	wantLoadError(t, err, "outer/inner/deep is in the nested module inner/go.mod")
}

func Test_mr3vs6dzjp_LoadFollowsGosRuleForInternalPackages(t *testing.T) {
	t.Parallel()
	const goMod = "module inside\n\ngo 1.27\n"
	cases := []struct {
		name  string
		files map[string]string
		want  string // a part of the LoadError, "" for none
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
			dir := writeModule(t, tc.files)

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, tc.want)
		})
	}
}

func Test_s38pzj0m7k_LoadResolvesRequiredModulesToOpaquePackages(t *testing.T) {
	t.Parallel()
	// Arrange: module req requires example.com/dep by a require line and example.com/blockdep in a
	// require block; a.go and its test file use both beside one call of time.Now.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module req\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n\nrequire (\n\texample.com/blockdep v1.2.0 // indirect\n)\n",
		"a.go": "package req\n\nimport (\n\t\"time\"\n\n\tb \"example.com/blockdep/sub\"\n\t\"example.com/dep\"\n)\n\n" +
			"// Stamp stamps.\nfunc Stamp() any {\n\tb.Use(dep.Value)\n\treturn dep.Make(time.Now()).Field\n}\n",
		"a_test.go": "package req\n\nimport (\n\t\"testing\"\n\n\t\"example.com/dep\"\n)\n\n" +
			"func TestStamp(t *testing.T) {\n\t// Arrange: nothing\n\n\t// Act\n\tgot := Stamp()\n\n\t// Assert\n\tdep.Check(t, got)\n}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().NotCall("time.Now").Check(rec)

	// Assert
	if len(rec.fatals) != 0 || len(rec.errors) != 1 || !strings.HasSuffix(rec.errors[0], "/a.go:13:18: uses time.Now [NotCall]") {
		t.Errorf("fatal failures %q and errors %q, want none and one at a.go:13:18 for time.Now", rec.fatals, rec.errors)
	}
}

func Test_b4pvakpn1q_RequiredImportsTakeTheirAssumedNames(t *testing.T) {
	t.Parallel()
	// Arrange: two required packages imported without a name of their own and used by the names
	// goimports assumes for them.
	dir := writeModule(t, map[string]string{
		"go.mod": "module named\n\ngo 1.27\n\nrequire (\n\texample.com/go-dep/v2 v2.0.0\n\texample.com/yaml.v3 v3.0.0\n)\n",
		"a.go": "package named\n\nimport (\n\t\"example.com/go-dep/v2\"\n\t\"example.com/yaml.v3\"\n)\n\n" +
			"// Both uses both.\nfunc Both() { dep.Run(yaml.Node{}) }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantLoadError(t, err, "")
}

func Test_scdsa70f02_LoadReadsNoFileOfARequiredModule(t *testing.T) {
	t.Parallel()
	// Arrange: module main requires example.com/dep and replaces it by the directory dep beside it,
	// whose only file does not type-check.
	dir := writeModule(t, map[string]string{
		"main/go.mod": "module main\n\ngo 1.27\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n",
		"main/a.go":   "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Run() }\n",
		"dep/go.mod":  "module example.com/dep\n\ngo 1.27\n",
		"dep/dep.go":  "package dep\n\nvar x int = \"not an int\"\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir + "/main"))

	// Assert
	wantLoadError(t, err, "")
}

func Test_c1b6rwxc1z_LoadSkipsTheDirectoriesGoModIgnores(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/ignore's go.mod ignores ./junk by a line, and deep and "./quoted" in a
	// block; every directory holds one file, b holds only b/deep/c, and a/junk is no ./junk.
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module("testdata/load/ignore"))

	// Assert
	wantLoadError(t, err, "")
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/ignore/a/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/ignore/a/junk/k.go:1:1: file k.go: name does not match ^$ [MatchName]",
		"ssca: testdata/load/ignore/deepx/x.go:1:1: file x.go: name does not match ^$ [MatchName]",
	})
}

func Test_d7tm3ehw8b_LoadReadsARequireBlockWithoutASpace(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/load/requireparen's go.mod requires example.com/dep in a block opened by
	// require(, and a.go uses the package.
	rec := record(t)

	// Act
	code, err := ssca.Load(ssca.Module("testdata/load/requireparen"))

	// Assert
	wantLoadError(t, err, "")
	code.Files().Must().MatchName("^$").Check(rec)
	wantErrors(t, rec, []string{
		"ssca: testdata/load/requireparen/a.go:1:1: file a.go: name does not match ^$ [MatchName]",
	})
}

func Test_gr0p5zdrg6_LoadFailsOnAnImportCycleThroughATestFile(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/load/testcycle, p's in-package test file imports q, which imports r,
	// which imports p; p's external test file imports q too, which go test allows.
	const want = "testdata/load/testcycle/p/p_test.go:6:2: import cycle not allowed in test: testcycle/q imports testcycle/p"

	// Act
	_, err := ssca.Load(ssca.Module("testdata/load/testcycle"))

	// Assert
	wantLoadError(t, err, want)
	if err != nil && strings.Contains(err.Error(), "x_test.go") {
		t.Errorf("Load: %v, want nothing of x_test.go", err)
	}
}

func Test_f11z8fhgz6_LoadFailsOnImportsOfTheGoCommandsModule(t *testing.T) {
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
			dir := writeModule(t, map[string]string{"go.mod": goMod, "a.go": "package importscmd\n\nimport _ \"" + tc.path + "\"\n"})
			want := "/a.go:3:10: could not import " + tc.path + " (" + tc.path + " is in cmd, the go command's own module, which no module can import)"

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, want)
		})
	}
}

func Test_vyjfj4zyrc_LoadKeepsTheMembersOfOpaqueEmbeddedTypesUntyped(t *testing.T) {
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
		want  string // a part of the LoadError, "" for none
	}{
		{"members and interfaces", "", ""},
		{"a type that is no interface", "\nvar _ int = T{}\n", "/a.go:32:13: cannot use T{}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			dir := writeModule(t, map[string]string{"go.mod": goMod, "a.go": a + tc.extra})

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, tc.want)
		})
	}
}

func Test_eghn0c5r6w_LoadFailsOnMalformedImportPaths(t *testing.T) {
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
			dir := writeModule(t, map[string]string{
				"outside/o.go": "package outside\n\nvar x int = \"not an int\"\n",
				"mod/go.mod":   "module m\n\ngo 1.27\n",
				"mod/a.go":     "package m\n\nimport _ \"" + tc.path + "\"\n",
			})

			// Act
			_, err := ssca.Load(ssca.Module(dir + "/mod"))

			// Assert
			wantLoadError(t, err, "/mod/a.go:3:10: could not import "+tc.path+" ("+tc.want+")")
			if err != nil && strings.Contains(err.Error(), "o.go") {
				t.Errorf("Load: %v, want nothing of outside", err)
			}
		})
	}
}

func Test_h4cgeh29ps_LoadFailsOnImportsOfPrograms(t *testing.T) {
	t.Parallel()
	// Arrange: lib imports the command tool; tool's external test imports it too, from its own
	// directory.
	dir := writeModule(t, map[string]string{
		"go.mod":       "module m\n\ngo 1.27\n",
		"tool/main.go": "package main\n\n// Helper helps.\nfunc Helper() int { return 1 }\n\nfunc main() {}\n",
		"tool/main_test.go": "package main_test\n\nimport (\n\t\"testing\"\n\n\ttool \"m/tool\"\n)\n\n" +
			"func TestHelper(t *testing.T) { _ = tool.Helper() }\n",
		"lib/lib.go": "package lib\n\nimport tool \"m/tool\"\n\n// Use uses the tool.\nvar Use = tool.Helper\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	problems := problemsOf(err)
	if len(problems) != 1 || !strings.HasSuffix(problems[0], "/lib/lib.go:3:8: import \"m/tool\" is a program, not an importable package") {
		t.Errorf("Load: %v, want one problem at lib.go:3:8 and nothing of main_test.go", err)
	}
}

func Test_bc3g3b94fw_LoadReportsSyntaxErrorsOfImportedPackagesAlone(t *testing.T) {
	t.Parallel()
	// Arrange: a imports b; b.go does not parse, and c.go uses what it would declare.
	dir := writeModule(t, map[string]string{
		"go.mod": "module broken\n\ngo 1.27\n",
		"b/b.go": "package b\n\nfunc F() int { return 1 \n",
		"b/c.go": "package b\n\nfunc G() int { return F() }\n",
		"a/a.go": "package a\n\nimport \"broken/b\"\n\nfunc A() int { return b.F() + b.G() }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	problems := problemsOf(err)
	if len(problems) != 1 || !strings.Contains(problems[0], "/b/b.go:4:1: ") {
		t.Errorf("Load: %v, want b.go's syntax error alone", err)
	}
}

func Test_b4pvakpn1q_RequiredImportsTakeTheNameGoimportsAssumesAfterAnyVersion(t *testing.T) {
	t.Parallel()
	// Arrange: three required packages whose paths end in v1, v0 and v01, used by the names before.
	dir := writeModule(t, map[string]string{
		"go.mod": "module versions\n\ngo 1.27\n\nrequire (\n\texample.com/foo v1.0.0\n\texample.com/bar v0.1.0\n\texample.com/baz v0.1.0\n)\n",
		"a.go": "package versions\n\nimport (\n\t\"example.com/bar/v0\"\n\t\"example.com/baz/v01\"\n\t\"example.com/foo/v1\"\n)\n\n" +
			"// Use uses all three.\nfunc Use() { foo.Run(bar.Value, baz.Value) }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantLoadError(t, err, "")
}

func Test_q8p6veqn4p_LoadDropsUndefinedNamesOfAFileThatDotImportsARequiredPackage(t *testing.T) {
	t.Parallel()
	// Arrange: a.go dot-imports the required example.com/dep and calls Answer; b.go calls missing,
	// which nothing declares.
	dir := writeModule(t, map[string]string{
		"go.mod": "module dots\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n",
		"a.go":   "package dots\n\nimport . \"example.com/dep\"\n\n// F uses what dep declares.\nfunc F() int { return Answer() }\n",
		"b.go":   "package dots\n\n// G uses what nothing declares.\nfunc G() int { return missing() }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	problems := problemsOf(err)
	if len(problems) != 1 || !strings.HasSuffix(problems[0], "/b.go:4:23: undefined: missing") {
		t.Errorf("Load: %v, want one problem naming b.go's undefined missing and nothing of a.go", err)
	}
}

func Test_nqtvdxyge3_LoadFailsOnUnusedImportsOfRequiredPackages(t *testing.T) {
	t.Parallel()
	// Arrange: a.go imports the required example.com/dep and b.go imports it as d, neither using it;
	// c.go dot-imports it and e.go imports it blank, and d.go uses it.
	dir := writeModule(t, map[string]string{
		"go.mod": "module unused\n\ngo 1.27\n\nrequire example.com/dep v1.0.0\n",
		"a.go":   "package unused\n\nimport \"example.com/dep\"\n",
		"b.go":   "package unused\n\nimport d \"example.com/dep\"\n",
		"c.go":   "package unused\n\nimport . \"example.com/dep\"\n",
		"d.go":   "package unused\n\nimport \"example.com/dep\"\n\n// F uses dep.\nfunc F() int { return dep.Answer() }\n",
		"e.go":   "package unused\n\nimport _ \"example.com/dep\"\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	problems := problemsOf(err)
	if len(problems) != 2 || !strings.HasSuffix(problems[0], `/a.go:3:8: "example.com/dep" imported and not used`) ||
		!strings.HasSuffix(problems[1], `/b.go:3:8: "example.com/dep" imported as d and not used`) {
		t.Errorf("Load: %v, want a.go's and b.go's unused imports alone", err)
	}
}

func Test_yhcz9swcac_LoadFailsOnFunctionsWithoutABody(t *testing.T) {
	t.Parallel()
	const (
		goMod   = "module bodies\n\ngo 1.27\n"
		missing = ": missing function body"
	)
	cases := []struct {
		name  string
		files map[string]string
		want  []string // the ends of the LoadError's problems, none for no error
	}{
		{"no other source", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\nfunc F() int\n",
		}, []string{"/a.go:3:6" + missing}},
		{"an external test file beside assembly", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n", "a.s": "", "x_test.go": "package bodies_test\n\nfunc helper() int\n",
		}, []string{"/a.s:1:1" + assembly, "/x_test.go:3:6" + missing}},
		{"assembly beside it, and a linkname", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\n// F is written in assembly.\nfunc F() int\n", "a.s": "",
			"link/l.go": "package link\n\nimport _ \"unsafe\"\n\n//go:linkname now runtime.nanotime\nfunc now() int64\n",
		}, []string{"/a.go:4:6" + missing, "/a.s:1:1" + assembly, "/link/l.go:3:10" + unsafeUse, "/link/l.go:5:1" + linkname, "/link/l.go:6:6" + missing}},
		{"a wasmimport, and no other source", map[string]string{
			"go.mod": goMod, "a.go": "package bodies\n\n// host is imported from the host.\n//\n//go:wasmimport env host\nfunc host() int32\n",
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			dir := writeModule(t, tc.files)

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_zre6b13wj3_LoadFailsOnImportPathsThatDifferOnlyInCase(t *testing.T) {
	t.Parallel()
	// Arrange: a.go imports m/sub and m/Sub. Where the file system tells case, sub and Sub are two
	// directories; where it ignores it, they are one, which holds both files.
	dir := writeModule(t, map[string]string{
		"go.mod":   "module m\n\ngo 1.27\n",
		"sub/s.go": "package sub\n\n// F is one.\nfunc F() int { return 1 }\n",
		"Sub/t.go": "package sub\n\n// G is two.\nfunc G() int { return 2 }\n",
		"a.go":     "package m\n\nimport (\n\t\"m/sub\"\n\tother \"m/Sub\"\n)\n\n// H adds.\nfunc H() int { return sub.F() + other.G() }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantLoadError(t, err, `case-insensitive import collision: "m/sub" and "m/Sub"`)
}
