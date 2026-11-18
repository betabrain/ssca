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
			code.Funcs().NonTest().Must().HaveDocComment().Check(rec)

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
			code.Types().NonTest().Must().HaveDocComment().Check(rec)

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
			"ssca: testdata/conditions/calls/bad/core/core_test.go:10:11: uses time.Now [NotCall]",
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

func Test_z8ddgqtt_LoadRefusesPackageLevelVarsButTheAllowedKinds(t *testing.T) {
	t.Parallel()
	const other = ", a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]"
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/vars/bad", []string{
			"testdata/conditions/vars/bad/core/core.go:23:5: declares var vars/core.counter" + other,
			"testdata/conditions/vars/bad/core/core.go:26:2: declares var vars/core.cache" + other,
			"testdata/conditions/vars/bad/core/core.go:27:2: declares var vars/core.enabled" + other,
			"testdata/conditions/vars/bad/core/core.go:27:11: declares var vars/core.verbose" + other,
			"testdata/conditions/vars/bad/core/core_test.go:5:5: declares var vars/core.fixture, a package-level var of a test file [PackageVar]",
			"testdata/conditions/vars/bad/core/more.go:6:5: declares var vars/core.documented" + other,
			"testdata/conditions/vars/bad/core/more.go:9:5: declares var vars/core.posix" + other,
		}},
		{"good", "./testdata/conditions/vars/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: sentinel errors, a regexp of regexp.MustCompile, an embed target and the blank
			// identifier are allowed; a regexp of regexp.MustCompilePOSIX is no compiled regexp of GO-09.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_dfhq33z0_LoadRefusesEveryPackageLevelVarOfATestFile(t *testing.T) {
	t.Parallel()
	// Arrange: a test file declares a sentinel error, a compiled regexp and the blank identifier, an
	// external test file a plain var, beside a non-test file's sentinel error.
	dir := writeModule(t, map[string]string{
		"go.mod": "module testvars\n\ngo 1.27\n",
		"p/p.go": "package p\n\nimport \"errors\"\n\n// ErrGone is a sentinel error.\nvar ErrGone = errors.New(\"gone\")\n",
		"p/p_test.go": "package p\n\nimport (\n\t\"errors\"\n\t\"regexp\"\n\t\"testing\"\n)\n\n" +
			"var errLocal = errors.New(\"local\")\n\nvar word = regexp.MustCompile(`^a$`)\n\nvar _ = word\n\n" +
			"func TestP(t *testing.T) {\n" + shaped("\t_ = errLocal\n") + "}\n",
		"p/x_test.go": "package p_test\n\nimport \"testing\"\n\nvar count = 1\n\nfunc TestX(t *testing.T) {\n" + shaped("\t_ = count\n") + "}\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/p/p_test.go:9:5: declares var testvars/p.errLocal, a package-level var of a test file [PackageVar]",
		"/p/p_test.go:11:5: declares var testvars/p.word, a package-level var of a test file [PackageVar]",
		"/p/x_test.go:5:5: declares var testvars/p_test.count, a package-level var of a test file [PackageVar]",
	})
}

// exempt is a module with ssca's path: its internal/load declares stdlibs, as ssca's loader does
// (nehegqjq), and other in its non-test file and fixture in its test file; its package x declares a
// stdlibs of its own.
const exempt = "./testdata/exempt"

func Test_qwf0rfrw_LoadExemptsNoPackageLevelVarByName(t *testing.T) {
	t.Parallel()
	// Arrange: nothing, the fixture module as it is.

	// Act
	_, err := ssca.Load(ssca.Module(exempt))

	// Assert
	wantProblems(t, err, []string{
		"testdata/exempt/internal/load/load.go:4:5: declares var 10kpm/ssca/internal/load.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load.go:6:5: declares var 10kpm/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load_test.go:3:5: declares var 10kpm/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
		"testdata/exempt/x/x.go:4:5: declares var 10kpm/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_ynfyernh_OptOutOfPackageVarExcusesTheNamedVar(t *testing.T) {
	t.Parallel()
	// Arrange: the opt-out names internal/load's stdlibs alone.
	cache := ssca.OptOut(ssca.PackageVar, "10kpm/ssca/internal/load.stdlibs", "decision nehegqjq")

	// Act
	_, err := ssca.Load(ssca.Module(exempt), cache)

	// Assert
	wantProblems(t, err, []string{
		"testdata/exempt/internal/load/load.go:6:5: declares var 10kpm/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load_test.go:3:5: declares var 10kpm/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
		"testdata/exempt/x/x.go:4:5: declares var 10kpm/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_v6cqpvd5_InvalidOptOutsFailTheLoad(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"defaults", []ssca.Option{ssca.OptOut(0, "m.f", "r"), ssca.OptOut(ssca.Init+1, "m.f", "r")}, []string{
			`OptOut(Default(0), "m.f", "r"): no default a Load can opt out of: name one of the Default constants`,
			`OptOut(Default(9), "m.f", "r"): no default a Load can opt out of: name one of the Default constants`,
		}},
		{"reasons", []ssca.Option{ssca.OptOut(ssca.PackageVar, "m.v", ""), ssca.OptOut(ssca.Skip, "m.f", " \t")}, []string{
			`OptOut(PackageVar, "m.v", ""): an empty reason`,
			`OptOut(Skip, "m.f", " \t"): an empty reason`,
		}},
		{"packages", []ssca.Option{ssca.OptOut(ssca.Plugin, "", "r"), ssca.OptOut(ssca.Templates, "a//b", "r"), ssca.OptOut(ssca.Plugin, "m/...", "r")}, []string{
			`OptOut(Plugin, "", "r"): invalid scope "": Plugin opts out for a package, named by its import path`,
			`OptOut(Templates, "a//b", "r"): invalid scope "a//b": Templates opts out for a package, named by its import path`,
			`OptOut(Plugin, "m/...", "r"): invalid scope "m/...": Plugin opts out for a package, named by its import path`,
		}},
		{"functions", []ssca.Option{
			ssca.OptOut(ssca.Skip, "10kpm/gitsqlite", "r"), ssca.OptOut(ssca.Fallthrough, "m.1a", "r"),
			ssca.OptOut(ssca.NakedReturn, "m.", "r"), ssca.OptOut(ssca.Goto, "a b.f", "r"),
		}, []string{
			`OptOut(Skip, "10kpm/gitsqlite", "r"): invalid scope "10kpm/gitsqlite": Skip opts out for a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name`,
			`OptOut(Fallthrough, "m.1a", "r"): invalid scope "m.1a": Fallthrough opts out for a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name`,
			`OptOut(NakedReturn, "m.", "r"): invalid scope "m.": NakedReturn opts out for a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name`,
			`OptOut(Goto, "a b.f", "r"): invalid scope "a b.f": Goto opts out for a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name`,
		}},
		{"vars and inits", []ssca.Option{
			ssca.OptOut(ssca.PackageVar, "m", "r"), ssca.OptOut(ssca.PackageVar, "m._", "r"),
			ssca.OptOut(ssca.Init, "m", "r"), ssca.OptOut(ssca.Init, "m.setup", "r"),
		}, []string{
			`OptOut(PackageVar, "m", "r"): invalid scope "m": PackageVar opts out for a var, named by its package's import path and its name joined by a dot, path.name`,
			`OptOut(PackageVar, "m._", "r"): invalid scope "m._": PackageVar opts out for a var, named by its package's import path and its name joined by a dot, path.name`,
			`OptOut(Init, "m", "r"): invalid scope "m": Init opts out for the init functions of a package, named path.init`,
			`OptOut(Init, "m.setup", "r"): invalid scope "m.setup": Init opts out for the init functions of a package, named path.init`,
		}},
		{"twice", []ssca.Option{ssca.OptOut(ssca.Skip, "m.f", "r"), ssca.OptOut(ssca.Goto, "m.f", "r"), ssca.OptOut(ssca.Skip, "m.f", "again")}, []string{
			`OptOut(Skip, "m.f", "r") and OptOut(Skip, "m.f", "again") opt out of one default for one scope`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a directory that holds no module, which a Load that reads nothing never finds.
			options := append([]ssca.Option{ssca.Module(t.TempDir())}, tc.options...)

			// Act
			_, err := ssca.Load(options...)

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_z31c163g_StaleOptOutsFailTheLoad(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"judged", []ssca.Option{
			ssca.Module(exempt),
			ssca.OptOut(ssca.PackageVar, "10kpm/ssca/internal/load.stdlibs", "the cache"),
			ssca.OptOut(ssca.PackageVar, "10kpm/ssca/internal/load.cache", "renamed"),
			ssca.OptOut(ssca.PackageVar, "10kpm/ssca/x.other", "elsewhere"),
			ssca.OptOut(ssca.Init, "10kpm/ssca/internal/load.init", "none"),
			ssca.OptOut(ssca.Skip, "10kpm/ssca/x.Run", "no skip"),
		}, []string{
			`OptOut(PackageVar, "10kpm/ssca/internal/load.cache", "renamed"): stale: Load refuses nothing of PackageVar in 10kpm/ssca/internal/load.cache`,
			`OptOut(PackageVar, "10kpm/ssca/x.other", "elsewhere"): stale: Load refuses nothing of PackageVar in 10kpm/ssca/x.other`,
			`OptOut(Init, "10kpm/ssca/internal/load.init", "none"): stale: Load refuses nothing of Init in 10kpm/ssca/internal/load.init`,
			`OptOut(Skip, "10kpm/ssca/x.Run", "no skip"): stale: Load refuses nothing of Skip in 10kpm/ssca/x.Run`,
			"testdata/exempt/internal/load/load.go:6:5: declares var 10kpm/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
			"testdata/exempt/internal/load/load_test.go:3:5: declares var 10kpm/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
			"testdata/exempt/x/x.go:4:5: declares var 10kpm/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		}},
		{"not judged, the module not type-checking", []ssca.Option{
			ssca.Module("testdata/load/typeerrors"), ssca.OptOut(ssca.PackageVar, "typeerrors.c", "no such var"),
		}, []string{
			`testdata/load/typeerrors/a.go:3:13: cannot use "a" (untyped string constant) as int value in variable declaration`,
			`testdata/load/typeerrors/b.go:3:16: cannot use 2 (untyped int constant) as string value in variable declaration`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: of the opt-outs on exempt, only the first excuses a refusal; the second names a
			// var internal/load does not declare, the third one of a package that declares none by
			// that name, the fourth inits of a package without one, the fifth a function without a
			// skip. On typeerrors, which no default judges, no opt-out is stale.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_cbh2g10x_LoadReadsSeparatedEmbedDirectives(t *testing.T) {
	t.Parallel()
	// Arrange: a //go:embed directive precedes Text across a blank line and a doc comment, Block
	// across a block comment, and Grouped in a group across a blank line; Other follows Block, which
	// the directive before it belongs to.
	dir := writeModule(t, map[string]string{
		"go.mod": "module embeds\n\ngo 1.27\n",
		"a.txt":  "hi\n",
		"a.go": "package embeds\n\nimport _ \"embed\"\n\n//go:embed a.txt\n\n// Text is the greeting.\nvar Text string\n\n" +
			"//go:embed a.txt\n/* a block comment */\nvar Block string\n\n// Other follows Block.\nvar Other string\n\n" +
			"var (\n\t//go:embed a.txt\n\n\t// Grouped is in a group.\n\tGrouped string\n)\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/a.go:15:5: declares var embeds.Other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_j8mftq10_LoadRefusesInitFunctions(t *testing.T) {
	t.Parallel()
	const why = ", which runs before every test and main [Init]"
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/init/bad", []string{
			"testdata/conditions/init/bad/core/core.go:3:6: declares func noinit/core.init" + why,
			"testdata/conditions/init/bad/core/core.go:10:6: declares func noinit/core.init" + why,
			"testdata/conditions/init/bad/core/core_test.go:5:6: declares func noinit/core.init" + why,
			"testdata/conditions/init/bad/core/x_test.go:9:6: declares func noinit/core_test.init" + why,
		}},
		{"good", "./testdata/conditions/init/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is; a method named init is no init function.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_k05c7f74_OptOutOfInitExcusesOnePackagesInitFunctions(t *testing.T) {
	t.Parallel()
	// Arrange: the opt-out names the init functions of core, its non-test and in-package test files',
	// and leaves those of the external test package core_test.
	optOut := ssca.OptOut(ssca.Init, "noinit/core.init", "a fixture")

	// Act
	_, err := ssca.Load(ssca.Module("./testdata/conditions/init/bad"), optOut)

	// Assert
	wantProblems(t, err, []string{
		"testdata/conditions/init/bad/core/x_test.go:9:6: declares func noinit/core_test.init, which runs before every test and main [Init]",
	})
}

func Test_m9ny54z0_TestFilesNotCallReportsUsesInTests(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/testcalls/bad", []string{
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:13:2: uses time.Sleep [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:27:10: uses os.Setenv [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/clock_test.go:36:32: uses os.TempDir [NotCall]",
			"ssca: testdata/conditions/testcalls/bad/clock/x_test.go:13:10: uses reflect.DeepEqual [NotCall]",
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
