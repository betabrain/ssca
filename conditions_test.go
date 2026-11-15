package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

// Every condition runs on the pair of fixture modules testdata/conditions/<name>/{good,bad}: on bad
// it must report exactly the violations listed, on good nothing.

type fixtureCase struct {
	name    string
	pattern string
	want    []string
}

func Test_ek55j255_PackagesNotImportReportsForbiddenImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/notimport/bad/...", []string{
			`ssca: testdata/conditions/notimport/bad/core/core.go:4:2: imports "net/http", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core.go:5:2: imports "os", which is forbidden [NotImport]`,
		}},
		{"good", "./testdata/conditions/notimport/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().NotImport("os", "net/...").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_fhe70bcs_FilesNotImportReportsForbiddenImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/notimport/bad/...", []string{
			`ssca: testdata/conditions/notimport/bad/core/core.go:4:2: imports "net/http", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core.go:5:2: imports "os", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core_test.go:4:2: imports "os", which is forbidden [NotImport]`,
		}},
		{"good", "./testdata/conditions/notimport/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().Must().NotImport("os", "net/...").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_bmqzrpp7_PackagesOnlyImportReportsOtherImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/onlyimport/bad/...", []string{
			`ssca: testdata/conditions/onlyimport/bad/app/app.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
		}},
		{"good", "./testdata/conditions/onlyimport/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().OnlyImport("std", "onlyimport/lib/...").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_gcafm498_FilesOnlyImportReportsOtherImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/onlyimport/bad/...", []string{
			`ssca: testdata/conditions/onlyimport/bad/app/app.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
			`ssca: testdata/conditions/onlyimport/bad/app/app_test.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
		}},
		{"good", "./testdata/conditions/onlyimport/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().Must().OnlyImport("std", "onlyimport/lib/...").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_d42sm8ky_PackagesHaveNameMatchingReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad/...", []string{
			"ssca: testdata/conditions/names/bad/snake/snake.go:1:1: package snake_case: name does not match ^[a-z]+$ [HaveNameMatching]",
		}},
		{"good", "./testdata/conditions/names/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().HaveNameMatching("^[a-z]+$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_hw9em7km_FilesHaveNameMatchingReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad/...", []string{
			`ssca: testdata/conditions/names/bad/fine/Upper.go:1:1: file Upper.go: name does not match ^[a-z]+(_test)?\.go$ [HaveNameMatching]`,
		}},
		{"good", "./testdata/conditions/names/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().Must().HaveNameMatching(`^[a-z]+(_test)?\.go$`).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_x2s6e8mq_FuncsHaveNameMatchingReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad/...", []string{
			"ssca: testdata/conditions/names/bad/fine/Upper.go:4:6: function Do_it: name does not match ^[A-Za-z]+$ [HaveNameMatching]",
			"ssca: testdata/conditions/names/bad/fine/Upper.go:13:10: method T.Get_x: name does not match ^[A-Za-z]+$ [HaveNameMatching]",
		}},
		{"good", "./testdata/conditions/names/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Funcs().Must().HaveNameMatching("^[A-Za-z]+$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_erxnqy6r_TypesHaveNameMatchingReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad/...", []string{
			"ssca: testdata/conditions/names/bad/fine/Upper.go:15:6: type my_type: name does not match ^[A-Z][A-Za-z]*$ [HaveNameMatching]",
		}},
		{"good", "./testdata/conditions/names/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Types().Must().HaveNameMatching("^[A-Z][A-Za-z]*$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_cv0js45a_FuncsHaveDocCommentReportsMissingDocs(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/docs/bad/...", []string{
			"ssca: testdata/conditions/docs/bad/docs.go:3:6: function Bare: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:6:6: function Wrong: doc comment does not start with Wrong [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:15:13: method Kind.String: doc comment does not start with String [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:39:6: function Directive: no doc comment [HaveDocComment]",
		}},
		{"good", "./testdata/conditions/docs/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Funcs().Must().HaveDocComment().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_hxky4zfz_TypesHaveDocCommentReportsMissingDocs(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/docs/bad/...", []string{
			"ssca: testdata/conditions/docs/bad/docs.go:17:6: type Naked: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:23:6: type Other: doc comment does not start with Other [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:28:2: type Loose: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:35:2: type Square: no doc comment [HaveDocComment]",
		}},
		{"good", "./testdata/conditions/docs/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Types().Must().HaveDocComment().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_nw7kr4dd_PackagesNotCallReportsUses(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/calls/bad/...", []string{
			"ssca: testdata/conditions/calls/bad/core/core.go:11:9: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:13:5: uses os.Getenv [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:14:3: uses panic [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:17:2: uses (*strings.Builder).Reset [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/dot.go:6:31: uses os.Getenv [NotCall]",
		}},
		{"good", "./testdata/conditions/calls/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().NotCall("panic", "time.Now", "os.Getenv", "(*strings.Builder).Reset").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_hk7yj2va_FilesNotCallReportsUses(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/calls/bad/...", []string{
			"ssca: testdata/conditions/calls/bad/core/core.go:11:9: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:13:5: uses os.Getenv [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:14:3: uses panic [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:17:2: uses (*strings.Builder).Reset [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core_test.go:8:34: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/dot.go:6:31: uses os.Getenv [NotCall]",
		}},
		{"good", "./testdata/conditions/calls/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().Must().NotCall("panic", "time.Now", "os.Getenv", "(*strings.Builder).Reset").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_z8ddgqtt_PackagesHaveNoVarsExceptReportsOtherVars(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/vars/bad/...", []string{
			"ssca: testdata/conditions/vars/bad/core/core.go:16:5: var word: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:9:5: var posix: not of an allowed kind [HaveNoVarsExcept]",
		}},
		{"good", "./testdata/conditions/vars/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().HaveNoVarsExcept(ssca.SentinelError, ssca.Embedded).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_wjqfw16f_FilesHaveNoVarsExceptReportsOtherVars(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/vars/bad/...", []string{
			"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core_test.go:5:5: var fixture: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
		}},
		{"good", "./testdata/conditions/vars/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().Must().HaveNoVarsExcept(ssca.SentinelError, ssca.CompiledRegexp, ssca.Embedded).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_dfhq33z0_HaveNoVarsExceptNoKindReportsEveryVar(t *testing.T) {
	t.Parallel()
	// Arrange: with no kind allowed, sentinel errors, regexps and embed targets count too.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/conditions/vars/bad/...")

	// Act
	code.Files().Must().HaveNoVarsExcept().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/conditions/vars/bad/core/core.go:11:5: var ErrGone: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:14:5: var ErrWrapped: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:16:5: var word: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:19:5: var source: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core_test.go:5:5: var fixture: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/more.go:9:5: var posix: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_p62pcsv5_HaveNoVarsExceptExemptsOnlyTheStandardLibraryCache(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/exempt is a module with ssca's path; its internal/load declares stdlibs, as
	// ssca's loader does (nehegqjq), and other, and its package x declares a stdlibs of its own.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/exempt/...")

	// Act
	code.Packages().Must().HaveNoVarsExcept().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/exempt/x/x.go:4:5: var stdlibs: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_yqvvbxnc_HaveNoVarsExceptOneKindReportsTheOthers(t *testing.T) {
	t.Parallel()
	// Arrange: only compiled regexps are allowed, so sentinel errors and embed targets are reported.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/conditions/vars/bad/...")

	// Act
	code.Files().Must().HaveNoVarsExcept(ssca.CompiledRegexp).Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/conditions/vars/bad/core/core.go:11:5: var ErrGone: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:14:5: var ErrWrapped: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:19:5: var source: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/core_test.go:5:5: var fixture: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_j8mftq10_PackagesHaveNoInitReportsInitFunctions(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/init/bad/...", []string{
			"ssca: testdata/conditions/init/bad/core/core.go:3:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core.go:10:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core_test.go:5:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/x_test.go:9:6: declares func init [HaveNoInit]",
		}},
		{"good", "./testdata/conditions/init/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Packages().Must().HaveNoInit().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_k05c7f74_FilesHaveNoInitReportsInitFunctions(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/init/bad/...", []string{
			"ssca: testdata/conditions/init/bad/core/core.go:3:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core.go:10:6: declares func init [HaveNoInit]",
		}},
		{"good", "./testdata/conditions/init/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: only the non-test files are selected, so the test files' inits must not count.
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().That().AreNotTests().Must().HaveNoInit().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_m9ny54z0_TestFilesNotCallReportsUsesInTests(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/testcalls/bad/...", []string{
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:10:2: uses time.Sleep [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:15:7: uses os.Setenv [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:19:32: uses os.TempDir [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/x_test.go:9:6: uses reflect.DeepEqual [NotCall]",
		}},
		{"good", "./testdata/conditions/testcalls/good/...", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: clock.go, a non-test file, uses time.Sleep and os.TempDir on both sides.
			rec := record(t)
			code := ssca.Load(rec, tc.pattern)

			// Act
			code.Files().That().AreTests().Must().NotCall("time.Sleep", "os.Setenv", "os.TempDir", "reflect.DeepEqual").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
