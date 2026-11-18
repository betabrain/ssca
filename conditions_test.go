package ssca_test

import (
	"strings"
	"testing"

	"10kpm/ssca"
)

// Every condition runs on the pair of fixture modules testdata/conditions/<name>/{good,bad}: on bad
// it must report exactly the violations listed, on good nothing.

type fixtureCase struct {
	name   string
	module string
	want   []string
}

func Test_ek55j255_PackagesNotImportReportsForbiddenImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/notimport/bad", []string{
			`ssca: testdata/conditions/notimport/bad/core/core.go:4:2: imports "net/http", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core.go:5:2: imports "os", which is forbidden [NotImport]`,
		}},
		{"good", "./testdata/conditions/notimport/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/notimport/bad", []string{
			`ssca: testdata/conditions/notimport/bad/core/core.go:4:2: imports "net/http", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core.go:5:2: imports "os", which is forbidden [NotImport]`,
			`ssca: testdata/conditions/notimport/bad/core/core_test.go:4:2: imports "os", which is forbidden [NotImport]`,
		}},
		{"good", "./testdata/conditions/notimport/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/onlyimport/bad", []string{
			`ssca: testdata/conditions/onlyimport/bad/app/app.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
		}},
		{"good", "./testdata/conditions/onlyimport/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/onlyimport/bad", []string{
			`ssca: testdata/conditions/onlyimport/bad/app/app.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
			`ssca: testdata/conditions/onlyimport/bad/app/app_test.go:4:2: imports "onlyimport/extra", which is not allowed [OnlyImport]`,
		}},
		{"good", "./testdata/conditions/onlyimport/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Files().Must().OnlyImport("std", "onlyimport/lib/...").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_d42sm8ky_PackagesMatchNameReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad", []string{
			"ssca: testdata/conditions/names/bad/snake/snake.go:1:1: package snake_case: name does not match ^[a-z]+$ [MatchName]",
		}},
		{"good", "./testdata/conditions/names/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().Must().MatchName("^[a-z]+$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_hw9em7km_FilesMatchNameReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad", []string{
			`ssca: testdata/conditions/names/bad/fine/Upper.go:1:1: file Upper.go: name does not match ^[a-z]+(_test)?\.go$ [MatchName]`,
		}},
		{"good", "./testdata/conditions/names/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Files().Must().MatchName(`^[a-z]+(_test)?\.go$`).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_x2s6e8mq_FuncsMatchNameReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad", []string{
			"ssca: testdata/conditions/names/bad/fine/Upper.go:4:6: function Do_it: name does not match ^[A-Za-z]+$ [MatchName]",
			"ssca: testdata/conditions/names/bad/fine/Upper.go:13:10: method T.Get_x: name does not match ^[A-Za-z]+$ [MatchName]",
		}},
		{"good", "./testdata/conditions/names/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Funcs().NonTest().Must().MatchName("^[A-Za-z]+$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_erxnqy6r_TypesMatchNameReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad", []string{
			"ssca: testdata/conditions/names/bad/fine/Upper.go:15:6: type my_type: name does not match ^[A-Z][A-Za-z]*$ [MatchName]",
		}},
		{"good", "./testdata/conditions/names/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Types().Must().MatchName("^[A-Z][A-Za-z]*$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_tmnwbysy_TestsMatchNameReportsOthers(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/names/bad", []string{
			"ssca: testdata/conditions/names/bad/fine/fine_test.go:7:6: test TestNoID: name does not match ^Test_[0-9a-z]{8}_[A-Za-z]+$ [MatchName]",
		}},
		{"good", "./testdata/conditions/names/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Tests().Must().MatchName("^Test_[0-9a-z]{8}_[A-Za-z]+$").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_cv0js45a_FuncsHaveDocCommentReportsMissingDocs(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/docs/bad", []string{
			"ssca: testdata/conditions/docs/bad/docs.go:3:6: function Bare: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:6:6: function Wrong: doc comment does not start with Wrong [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:15:13: method Kind.String: doc comment does not start with String [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:39:6: function Directive: no doc comment [HaveDocComment]",
		}},
		{"good", "./testdata/conditions/docs/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/docs/bad", []string{
			"ssca: testdata/conditions/docs/bad/docs.go:17:6: type Naked: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:23:6: type Other: doc comment does not start with Other [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:28:2: type Loose: no doc comment [HaveDocComment]",
			"ssca: testdata/conditions/docs/bad/docs.go:35:2: type Square: doc comment does not start with Square [HaveDocComment]",
		}},
		{"good", "./testdata/conditions/docs/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Types().Must().HaveDocComment().Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_zksr9ysq_TypesHaveDocCommentReadsTheGroupsDoc(t *testing.T) {
	t.Parallel()
	// Arrange: Circle has no doc comment of its own, but its group's starts with its name; Square's
	// group has one that does not; Loose's group has none.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module groups\n\ngo 1.27\n",
		"groups.go": "package groups\n\n// Circle is documented by its group.\ntype (\n\tCircle int\n)\n\n" +
			"// Shapes have a doc of their own, which starts with neither name.\ntype (\n\tSquare int\n" +
			"\t// Line is documented itself.\n\tLine int\n)\n\ntype (\n\tLoose int\n)\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Types().Must().HaveDocComment().Check(rec)

	// Assert
	want := []string{
		"/groups.go:10:2: type Square: doc comment does not start with Square [HaveDocComment]",
		"/groups.go:16:2: type Loose: no doc comment [HaveDocComment]",
	}
	if len(rec.fatals) != 0 || len(rec.errors) != len(want) ||
		!strings.HasSuffix(rec.errors[0], want[0]) || !strings.HasSuffix(rec.errors[1], want[1]) {
		t.Errorf("fatal failures %q and errors %q, want errors ending in %q", rec.fatals, rec.errors, want)
	}
}

func Test_mfgxvy2g_TypesHaveDocCommentKeepsANameThatIsAnArticle(t *testing.T) {
	t.Parallel()
	// Arrange: the types A, An and The are documented starting with their names; Box after an
	// article; Lid after an article and another name.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module letters\n\ngo 1.27\n",
		"letters.go": "package letters\n\n// A is the first letter.\ntype A int\n\n" +
			"// An is an article, and the name of this type.\ntype An int\n\n// The is one too.\ntype The int\n\n" +
			"// The Box has an article before its name.\ntype Box int\n\n// A Bin is another type.\ntype Lid int\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Types().Must().HaveDocComment().Check(rec)

	// Assert
	const want = "/letters.go:16:6: type Lid: doc comment does not start with Lid [HaveDocComment]"
	if len(rec.fatals) != 0 || len(rec.errors) != 1 || !strings.HasSuffix(rec.errors[0], want) {
		t.Errorf("fatal failures %q and errors %q, want one error ending in %q", rec.fatals, rec.errors, want)
	}
}

func Test_nw7kr4dd_PackagesNotCallReportsUses(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/calls/bad", []string{
			"ssca: testdata/conditions/calls/bad/core/core.go:11:9: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:13:5: uses os.Getenv [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:14:3: uses panic [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:17:2: uses (*strings.Builder).Reset [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/dot.go:6:31: uses os.Getenv [NotCall]",
		}},
		{"good", "./testdata/conditions/calls/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/calls/bad", []string{
			"ssca: testdata/conditions/calls/bad/core/core.go:11:9: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:13:5: uses os.Getenv [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:14:3: uses panic [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core.go:17:2: uses (*strings.Builder).Reset [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/core_test.go:8:34: uses time.Now [NotCall]",
			"ssca: testdata/conditions/calls/bad/core/dot.go:6:31: uses os.Getenv [NotCall]",
		}},
		{"good", "./testdata/conditions/calls/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/vars/bad", []string{
			"ssca: testdata/conditions/vars/bad/core/core.go:16:5: var word: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:9:5: var posix: not of an allowed kind [HaveNoVarsExcept]",
		}},
		{"good", "./testdata/conditions/vars/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/vars/bad", []string{
			"ssca: testdata/conditions/vars/bad/core/core.go:23:5: var counter: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:26:2: var cache: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:2: var enabled: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core.go:27:11: var verbose: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/core_test.go:5:5: var fixture: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:6:5: var documented: not of an allowed kind [HaveNoVarsExcept]",
			"ssca: testdata/conditions/vars/bad/core/more.go:9:5: var posix: not of an allowed kind [HaveNoVarsExcept]",
		}},
		{"good", "./testdata/conditions/vars/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a regexp made by regexp.MustCompilePOSIX is no compiled regexp of GO-09.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
	code := loaded(t, ssca.Module("./testdata/conditions/vars/bad"))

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

// exempt is a module with ssca's path: its internal/load declares stdlibs, as ssca's loader does
// (nehegqjq), and other in its non-test file and fixture in its test file; its package x declares a
// stdlibs of its own.
const exempt = "./testdata/exempt"

func Test_qwf0rfrw_HaveNoVarsExceptExemptsNoVarByName(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(exempt))

	// Act
	code.Packages().Must().HaveNoVarsExcept().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/exempt/internal/load/load.go:4:5: var stdlibs: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/exempt/x/x.go:4:5: var stdlibs: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_ynfyernh_PackagesAllowingVarAllowsTheNamedVar(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(exempt))

	// Act
	code.Packages().Must().HaveNoVarsExcept().AllowingVar("10kpm/ssca/internal/load.stdlibs", "decision nehegqjq").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/exempt/x/x.go:4:5: var stdlibs: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_rwaxf8yd_FilesAllowingVarAllowsEachNamedVar(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(exempt))

	// Act
	code.Files().Must().HaveNoVarsExcept().
		AllowingVar("10kpm/ssca/internal/load.stdlibs", "the cache").AllowingVar("10kpm/ssca/x.stdlibs", "its namesake").
		Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		"ssca: testdata/exempt/internal/load/load_test.go:3:5: var fixture: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_v6cqpvd5_InvalidAllowancesFailTheRule(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(exempt))
	const cache = "10kpm/ssca/internal/load.stdlibs"
	const reasons = `ssca: Packages().Must().HaveNoVarsExcept().AllowingVar("10kpm/ssca/internal/load.stdlibs", "").AllowingVar("10kpm/ssca/internal/load.stdlibs", " \t"): `
	const names = `ssca: Files().Must().HaveNoVarsExcept().AllowingVar("stdlibs", "r").AllowingVar(".stdlibs", "r").AllowingVar("10kpm/ssca/internal/load", "r").AllowingVar("10kpm/ssca/internal/load.1a", "r").AllowingVar("10kpm/ssca/internal/load._", "r").AllowingVar("10kpm//load.stdlibs", "r").AllowingVar("/abs.stdlibs", "r").AllowingVar("trail/.stdlibs", "r").AllowingVar("a b.stdlibs", "r"): `
	const malformed = `: a var is named by its package's import path and its name joined by a dot, path.name`
	const misplaced = `: follows no HaveNoVarsExcept; an allowance qualifies the one right before it`
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"reasons", code.Packages().Must().HaveNoVarsExcept().AllowingVar(cache, "").AllowingVar(cache, " \t"), []string{
			reasons + `AllowingVar("10kpm/ssca/internal/load.stdlibs", ""): an empty reason`,
			reasons + `AllowingVar("10kpm/ssca/internal/load.stdlibs", " \t"): an empty reason`,
		}},
		{"names", code.Files().Must().HaveNoVarsExcept().AllowingVar("stdlibs", "r").AllowingVar(".stdlibs", "r").
			AllowingVar("10kpm/ssca/internal/load", "r").AllowingVar("10kpm/ssca/internal/load.1a", "r").
			AllowingVar("10kpm/ssca/internal/load._", "r").AllowingVar("10kpm//load.stdlibs", "r").
			AllowingVar("/abs.stdlibs", "r").AllowingVar("trail/.stdlibs", "r").AllowingVar("a b.stdlibs", "r"), []string{
			names + `AllowingVar("stdlibs", "r"): invalid name "stdlibs"` + malformed,
			names + `AllowingVar(".stdlibs", "r"): invalid name ".stdlibs"` + malformed,
			names + `AllowingVar("10kpm/ssca/internal/load", "r"): invalid name "10kpm/ssca/internal/load"` + malformed,
			names + `AllowingVar("10kpm/ssca/internal/load.1a", "r"): invalid name "10kpm/ssca/internal/load.1a"` + malformed,
			names + `AllowingVar("10kpm/ssca/internal/load._", "r"): invalid name "10kpm/ssca/internal/load._"` + malformed,
			names + `AllowingVar("10kpm//load.stdlibs", "r"): invalid name "10kpm//load.stdlibs"` + malformed,
			names + `AllowingVar("/abs.stdlibs", "r"): invalid name "/abs.stdlibs"` + malformed,
			names + `AllowingVar("trail/.stdlibs", "r"): invalid name "trail/.stdlibs"` + malformed,
			names + `AllowingVar("a b.stdlibs", "r"): invalid name "a b.stdlibs"` + malformed,
		}},
		{"first after Must", code.Packages().Must().AllowingVar(cache, "r").HaveNoVarsExcept(), []string{
			`ssca: Packages().Must().AllowingVar("10kpm/ssca/internal/load.stdlibs", "r").HaveNoVarsExcept(): ` +
				`AllowingVar("10kpm/ssca/internal/load.stdlibs", "r")` + misplaced,
		}},
		{"after another condition", code.Files().Must().HaveNoVarsExcept().NotImport("os").AllowingVar(cache, "r"), []string{
			`ssca: Files().Must().HaveNoVarsExcept().NotImport("os").AllowingVar("10kpm/ssca/internal/load.stdlibs", "r"): ` +
				`AllowingVar("10kpm/ssca/internal/load.stdlibs", "r")` + misplaced,
		}},
		{"after an invalid HaveNoVarsExcept", code.Packages().Must().HaveNoVarsExcept(ssca.VarKind(0)).AllowingVar(cache, "r"), []string{
			`ssca: Packages().Must().HaveNoVarsExcept(VarKind(0)).AllowingVar("10kpm/ssca/internal/load.stdlibs", "r"): ` +
				`HaveNoVarsExcept(VarKind(0)): unknown var kind VarKind(0)`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

func Test_z31c163g_StaleAllowancesFailTheRule(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(exempt))
	const packages = `ssca: Packages().That().HaveImportPath("10kpm/ssca/internal/load").Must().HaveNoVarsExcept().AllowingVar("10kpm/ssca/internal/load.stdlibs", "the cache").AllowingVar("10kpm/ssca/internal/load.cache", "renamed").AllowingVar("10kpm/ssca/x.stdlibs", "not selected").AllowingVar("10kpm/ssca/internal/load.fixture", "in a test file"): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"packages", code.Packages().That().HaveImportPath("10kpm/ssca/internal/load").Must().HaveNoVarsExcept().
			AllowingVar("10kpm/ssca/internal/load.stdlibs", "the cache").AllowingVar("10kpm/ssca/internal/load.cache", "renamed").
			AllowingVar("10kpm/ssca/x.stdlibs", "not selected").AllowingVar("10kpm/ssca/internal/load.fixture", "in a test file"), []string{
			packages + `AllowingVar("10kpm/ssca/internal/load.cache", "renamed"): stale: the files judged declare no var cache of package 10kpm/ssca/internal/load [HaveNoVarsExcept]`,
			packages + `AllowingVar("10kpm/ssca/internal/load.fixture", "in a test file"): stale: the files judged declare no var fixture of package 10kpm/ssca/internal/load [HaveNoVarsExcept]`,
			packages + `AllowingVar("10kpm/ssca/x.stdlibs", "not selected"): stale: the files judged declare no var stdlibs of package 10kpm/ssca/x [HaveNoVarsExcept]`,
			"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		}},
		{"files", code.Files().That().InPackage("10kpm/ssca/internal/load").Must().HaveNoVarsExcept().
			AllowingVar("10kpm/ssca/internal/load.stdlibs", "the cache").AllowingVar("10kpm/ssca/internal/load.fixture", "in a test file"), []string{
			"ssca: testdata/exempt/internal/load/load.go:6:5: var other: not of an allowed kind [HaveNoVarsExcept]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

func Test_yqvvbxnc_HaveNoVarsExceptOneKindReportsTheOthers(t *testing.T) {
	t.Parallel()
	// Arrange: only compiled regexps are allowed, those of regexp.MustCompile, so sentinel errors,
	// embed targets and a regexp of regexp.MustCompilePOSIX are reported.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/conditions/vars/bad"))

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
		"ssca: testdata/conditions/vars/bad/core/more.go:9:5: var posix: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_cbh2g10x_HaveNoVarsExceptReadsSeparatedEmbedDirectives(t *testing.T) {
	t.Parallel()
	// Arrange: a //go:embed directive precedes Text across a blank line and a doc comment, Block
	// across a block comment, and Grouped in a group across a blank line; Other follows Block, which
	// the directive before it belongs to.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module embeds\n\ngo 1.27\n",
		"a.txt":  "hi\n",
		"a.go": "package embeds\n\nimport _ \"embed\"\n\n//go:embed a.txt\n\n// Text is the greeting.\nvar Text string\n\n" +
			"//go:embed a.txt\n/* a block comment */\nvar Block string\n\n// Other follows Block.\nvar Other string\n\n" +
			"var (\n\t//go:embed a.txt\n\n\t// Grouped is in a group.\n\tGrouped string\n)\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().HaveNoVarsExcept(ssca.Embedded).Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:15:5: var Other: not of an allowed kind [HaveNoVarsExcept]",
	})
}

func Test_j8mftq10_PackagesHaveNoInitReportsInitFunctions(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/init/bad", []string{
			"ssca: testdata/conditions/init/bad/core/core.go:3:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core.go:10:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core_test.go:5:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/x_test.go:9:6: declares func init [HaveNoInit]",
		}},
		{"good", "./testdata/conditions/init/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/init/bad", []string{
			"ssca: testdata/conditions/init/bad/core/core.go:3:6: declares func init [HaveNoInit]",
			"ssca: testdata/conditions/init/bad/core/core.go:10:6: declares func init [HaveNoInit]",
		}},
		{"good", "./testdata/conditions/init/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: only the non-test files are selected, so the test files' inits must not count.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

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
		{"bad", "./testdata/conditions/testcalls/bad", []string{
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:10:2: uses time.Sleep [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:15:7: uses os.Setenv [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:19:32: uses os.TempDir [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/x_test.go:9:6: uses reflect.DeepEqual [NotCall]",
		}},
		{"good", "./testdata/conditions/testcalls/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: clock.go, a non-test file, uses time.Sleep and os.TempDir on both sides.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Files().Test().Must().NotCall("time.Sleep", "os.Setenv", "os.TempDir", "reflect.DeepEqual").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_m317wean_NotCallRejectsNamesThatCanNeverMatch(t *testing.T) {
	t.Parallel()
	// Arrange: module calls declares calls/core.Clock, whose method Now has a value receiver. The
	// first NotCall names each form a use can match; every other one a name no use can match.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/conditions/calls/good"))

	// Act
	code.Files().Must().
		NotCall("panic", "unsafe.Sizeof", "time.Now", "math/rand/v2.N", "(*strings.Builder).Reset", "(io.Reader).Read",
			"(calls/core.Clock).Now", "(*sync/atomic.Pointer[T]).Load").
		NotCall("rand.Int").
		NotCall("github.com/acme/lib.F").
		NotCall("calls/cor.Run").
		NotCall("(strings.Builder).Reset").
		NotCall("strings.Builder.Reset").
		NotCall("(*calls/core.Clock).Now").
		NotCall("(*sync/atomic.Pointer).Load").
		NotCall("Now").
		NotCall("time.Nope").
		NotCall("os.Args").
		NotCall("(*strings.Nope).Reset").
		NotCall("(*strings.Builder).Nope").
		NotCall("(strings.Builder.Reset").
		Check(rec)

	// Assert
	const chain = `ssca: Files().Must().NotCall("panic", "unsafe.Sizeof", "time.Now", "math/rand/v2.N", "(*strings.Builder).Reset", "(io.Reader).Read", "(calls/core.Clock).Now", "(*sync/atomic.Pointer[T]).Load").NotCall("rand.Int").NotCall("github.com/acme/lib.F").NotCall("calls/cor.Run").NotCall("(strings.Builder).Reset").NotCall("strings.Builder.Reset").NotCall("(*calls/core.Clock).Now").NotCall("(*sync/atomic.Pointer).Load").NotCall("Now").NotCall("time.Nope").NotCall("os.Args").NotCall("(*strings.Nope).Reset").NotCall("(*strings.Builder).Nope").NotCall("(strings.Builder.Reset"): `
	wantErrors(t, rec, []string{
		chain + `NotCall("rand.Int"): invalid name "rand.Int": rand is neither in the standard library nor in module calls; ssca loads no other module`,
		chain + `NotCall("github.com/acme/lib.F"): invalid name "github.com/acme/lib.F": github.com/acme/lib is neither in the standard library nor in module calls; ssca loads no other module`,
		chain + `NotCall("calls/cor.Run"): invalid name "calls/cor.Run": no package calls/cor in module calls`,
		chain + `NotCall("(strings.Builder).Reset"): invalid name "(strings.Builder).Reset": a use of it is named "(*strings.Builder).Reset"`,
		chain + `NotCall("strings.Builder.Reset"): invalid name "strings.Builder.Reset": a use of it is named "(*strings.Builder).Reset"`,
		chain + `NotCall("(*calls/core.Clock).Now"): invalid name "(*calls/core.Clock).Now": a use of it is named "(calls/core.Clock).Now"`,
		chain + `NotCall("(*sync/atomic.Pointer).Load"): invalid name "(*sync/atomic.Pointer).Load": a use of it is named "(*sync/atomic.Pointer[T]).Load"`,
		chain + `NotCall("Now"): invalid name "Now": Now is no builtin, and a function or method is named with its package's path`,
		chain + `NotCall("time.Nope"): invalid name "time.Nope": package time declares no function Nope`,
		chain + `NotCall("os.Args"): invalid name "os.Args": package os declares no function Args`,
		chain + `NotCall("(*strings.Nope).Reset"): invalid name "(*strings.Nope).Reset": package strings declares no type Nope`,
		chain + `NotCall("(*strings.Builder).Nope"): invalid name "(*strings.Builder).Nope": type strings.Builder has no method Nope`,
		chain + `NotCall("(strings.Builder.Reset"): invalid name "(strings.Builder.Reset": a method is named (path.Type).Method or (*path.Type).Method`,
	})
}

func Test_yk09wxp3_NotCallOnTheZeroCodeAcceptsOnlyBuiltins(t *testing.T) {
	t.Parallel()
	// Arrange: the zero Code holds no package, so it resolves none.
	rec := record(t)
	var code ssca.Code

	// Act
	code.Files().AllowEmpty().Must().NotCall("panic").NotCall("time.Now").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: Files().AllowEmpty().Must().NotCall("panic").NotCall("time.Now"): NotCall("time.Now"): invalid name "time.Now": the zero Code holds no package`,
	})
}

func Test_x2cjm6xg_NotCallNamesBuiltinsOfUnsafeByTheirPackage(t *testing.T) {
	t.Parallel()
	// Arrange: a file uses unsafe.Sizeof, and a function of its own named Sizeof.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module sizes\n\ngo 1.27\n",
		"a.go": "package sizes\n\nimport \"unsafe\"\n\n// Size is the size of an int.\nconst Size = unsafe.Sizeof(0)\n\n" +
			"// Sizeof is not unsafe's.\nfunc Sizeof() int { return 0 }\n\nvar _ = Sizeof()\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Files().Must().NotCall("unsafe.Sizeof").Check(rec)

	// Assert
	if len(rec.fatals) != 0 || len(rec.errors) != 1 || !strings.HasSuffix(rec.errors[0], "/a.go:6:14: uses unsafe.Sizeof [NotCall]") {
		t.Errorf("fatal failures %q and errors %q, want one error for the use at a.go:6:14", rec.fatals, rec.errors)
	}
}

func Test_hebwydbe_NotCallNamesAGenericTypesMethodByItsOrigin(t *testing.T) {
	t.Parallel()
	// Arrange: Load calls the method Load of atomic.Pointer[int], and Value takes that of
	// atomic.Pointer[string] as a value.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module generic\n\ngo 1.27\n",
		"a.go": "package generic\n\nimport \"sync/atomic\"\n\n// Load loads.\nfunc Load(p *atomic.Pointer[int]) *int { return p.Load() }\n\n" +
			"// Value takes the method as a value.\nfunc Value(p *atomic.Pointer[string]) func() *string { return p.Load }\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Packages().Must().NotCall("(*sync/atomic.Pointer[T]).Load").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:6:49: uses (*sync/atomic.Pointer[T]).Load [NotCall]",
		"/a.go:9:63: uses (*sync/atomic.Pointer[T]).Load [NotCall]",
	})
}
