package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// Every condition runs on the pair of fixture modules testdata/conditions/<name>/{good,bad}: on bad
// it must report exactly the violations listed, on good nothing.

type fixtureCase struct {
	name   string
	module string
	want   []string
}

func Test_wg4dqpvxkm_PackagesNotImportReportsForbiddenImports(t *testing.T) {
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

func Test_wg4dqpvxkm_FilesNotImportReportsForbiddenImports(t *testing.T) {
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

func Test_fv77wexkjk_PackagesOnlyImportReportsOtherImports(t *testing.T) {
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

func Test_fv77wexkjk_FilesOnlyImportReportsOtherImports(t *testing.T) {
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

func Test_tzszz9tvr4_PackagesMatchNameReportsOthers(t *testing.T) {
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

func Test_tzszz9tvr4_FilesMatchNameReportsOthers(t *testing.T) {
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

func Test_tzszz9tvr4_FuncsMatchNameReportsOthers(t *testing.T) {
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

func Test_tzszz9tvr4_TypesMatchNameReportsOthers(t *testing.T) {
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

func Test_tzszz9tvr4_TestsMatchNameReportsOthers(t *testing.T) {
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

func Test_txm923tgmx_LoadRefusesExportedFuncsWithoutDocComments(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/docs/bad", []string{
			"testdata/conditions/docs/bad/docs.go:3:6: function docs.Bare: no doc comment [DocComment]",
			"testdata/conditions/docs/bad/docs.go:6:6: function docs.Wrong: doc comment does not start with Wrong [DocComment]",
			"testdata/conditions/docs/bad/docs.go:15:13: method docs.Kind.String: doc comment does not start with String [DocComment]",
			"testdata/conditions/docs/bad/docs.go:18:6: function docs.Directive: no doc comment [DocComment]",
		}},
		{"good", "./testdata/conditions/docs/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: nothing, the fixture module as it is; a directive is no doc comment, and the
			// test files' unexported helpers are not judged.

			// Act
			_, err := ssca.Load(ssca.Module(tc.module))

			// Assert
			wantProblems(t, err, tc.want)
		})
	}
}

func Test_esf3jkzx59_LoadRefusesExportedTypesWithoutDocComments(t *testing.T) {
	t.Parallel()
	// Arrange: Naked has no doc comment and Wrong's starts with another word; Thing, Other and Item
	// start with an article, hidden is not exported.
	dir := writeModule(t, map[string]string{
		"go.mod": "module kinds\n\ngo 1.27\n",
		"kinds.go": "package kinds\n\ntype Naked struct{}\n\n// A Thing has an article.\ntype Thing struct{}\n\n" +
			"// The Other has the other article.\ntype Other struct{}\n\n// An Item has the third.\ntype Item struct{}\n\n" +
			"// Something else.\ntype Wrong struct{}\n\ntype hidden int\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/kinds.go:3:6: type kinds.Naked: no doc comment [DocComment]",
		"/kinds.go:15:6: type kinds.Wrong: doc comment does not start with Wrong [DocComment]",
	})
}

func Test_b6f5zatxvv_LoadReadsATypeGroupsDocComment(t *testing.T) {
	t.Parallel()
	// Arrange: Circle has no doc comment of its own, but its group's starts with its name; Square's
	// group has one that does not; Loose's group has none.
	dir := writeModule(t, map[string]string{
		"go.mod": "module groups\n\ngo 1.27\n",
		"groups.go": "package groups\n\n// Circle is documented by its group.\ntype (\n\tCircle int\n)\n\n" +
			"// Shapes have a doc of their own, which starts with neither name.\ntype (\n\tSquare int\n" +
			"\t// Line is documented itself.\n\tLine int\n)\n\ntype (\n\tLoose int\n)\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/groups.go:10:2: type groups.Square: doc comment does not start with Square [DocComment]",
		"/groups.go:16:2: type groups.Loose: no doc comment [DocComment]",
	})
}

func Test_w7hfbkjbks_LoadKeepsATypeNameThatIsAnArticle(t *testing.T) {
	t.Parallel()
	// Arrange: the types A, An and The are documented starting with their names; Box after an
	// article; Lid after an article and another name.
	dir := writeModule(t, map[string]string{
		"go.mod": "module letters\n\ngo 1.27\n",
		"letters.go": "package letters\n\n// A is the first letter.\ntype A int\n\n" +
			"// An is an article, and the name of this type.\ntype An int\n\n// The is one too.\ntype The int\n\n" +
			"// The Box has an article before its name.\ntype Box int\n\n// A Bin is another type.\ntype Lid int\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/letters.go:16:6: type letters.Lid: doc comment does not start with Lid [DocComment]",
	})
}

func Test_ma95rynmqp_LoadRefusesExportedConstsAndVarsWithoutDocComments(t *testing.T) {
	t.Parallel()
	// Arrange: ErrBare has no doc comment and Min's starts otherwise; the group of sizes covers
	// Small, but Huge's own comment starts otherwise; in the group without a comment, Left's covers
	// Left alone, and Up has none; down is not exported.
	dir := writeModule(t, map[string]string{
		"go.mod": "module values\n\ngo 1.27\n",
		"values.go": "package values\n\nimport \"errors\"\n\n// ErrGone is documented.\nvar ErrGone = errors.New(\"gone\")\n\n" +
			"var ErrBare = errors.New(\"bare\")\n\n// Max is documented.\nconst Max = 3\n\n// the minimum.\nconst Min = 1\n\n" +
			"// Sizes of things, a group's doc comment.\nconst (\n\tSmall = 1\n\t// Large is documented itself.\n\tLarge = 2\n" +
			"\t// a wrong one.\n\tHuge = 3\n)\n\nvar (\n\t// Left is documented.\n\tLeft, Right = errors.New(\"l\"), errors.New(\"r\")\n" +
			"\tUp          = errors.New(\"u\")\n\tdown        = errors.New(\"d\")\n)\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/values.go:8:5: var values.ErrBare: no doc comment [DocComment]",
		"/values.go:14:7: const values.Min: doc comment does not start with Min [DocComment]",
		"/values.go:22:2: const values.Huge: doc comment does not start with Huge [DocComment]",
		"/values.go:27:8: var values.Right: doc comment does not start with Right [DocComment]",
		"/values.go:28:2: var values.Up: no doc comment [DocComment]",
	})
}

func Test_gp8fvfqfwb_LoadJudgesTheDocCommentsOfExportedNamesOfNonTestFilesOnly(t *testing.T) {
	t.Parallel()
	// Arrange: Shape.Area is the one name in reach without a doc comment. Out of reach: Shape's
	// field and Namer's method, the method of the unexported shape, the exported names of a test
	// file and of an external test file, and those of a package main.
	dir := writeModule(t, map[string]string{
		"go.mod": "module reach\n\ngo 1.27\n",
		"p/p.go": "package p\n\n// Shape is documented.\ntype Shape struct {\n\tWidth int\n}\n\n" +
			"// Namer is documented.\ntype Namer interface {\n\tName() string\n}\n\ntype shape struct{}\n\n" +
			"func (shape) Area() int { return 0 }\n\nfunc (s Shape) Area() int { return s.Width + shape{}.Area() }\n",
		"p/p_test.go":      "package p\n\nfunc Helper() {}\n\n// Fake is documented, wrongly.\ntype Double int\n",
		"p/x_test.go":      "package p_test\n\nconst Exported = 1\n",
		"cmd/tool/main.go": "package main\n\nfunc Run() {}\n\ntype Flags int\n\nfunc main() { Run() }\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/p/p.go:17:16: method reach/p.Shape.Area: no doc comment [DocComment]",
	})
}

func Test_ny4x6hgm88_OptOutOfDocCommentExcusesOneDeclaration(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"go.mod":     "module optout\n\ngo 1.27\n",
		"api/api.go": "package api\n\ntype Config struct{}\n\ntype Server struct{}\n\nfunc (Server) Start() {}\n\n// Done is documented.\nconst Done = 1\n",
	})
	const (
		config = "/api/api.go:3:6: type optout/api.Config: no doc comment [DocComment]"
		server = "/api/api.go:5:6: type optout/api.Server: no doc comment [DocComment]"
		start  = "/api/api.go:7:15: method optout/api.Server.Start: no doc comment [DocComment]"
	)
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"refused", []ssca.Option{ssca.Module(dir)}, []string{config, server, start}},
		{"opted out for one type", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.DocComment, "optout/api.Server", "a fixture")}, []string{config, start}},
		{"opted out for one method", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.DocComment, "optout/api.Server.Start", "a fixture")}, []string{config, server}},
		{"opted out for a documented name", []ssca.Option{ssca.Module(dir), ssca.OptOut(ssca.DocComment, "optout/api.Done", "documented")}, []string{
			`OptOut(DocComment, "optout/api.Done", "documented"): stale: Load refuses nothing of DocComment in optout/api.Done`,
			config, server, start,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Config, Server and Server's method Start have no doc comment, Done has one; an
			// opt-out of Server leaves Start refused, and one of Start leaves Server.

			// Act
			_, err := ssca.Load(tc.options...)

			// Assert
			wantProblemsEndingIn(t, err, tc.want)
		})
	}
}

func Test_ft90z165w9_PackagesNotCallReportsUses(t *testing.T) {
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

func Test_ft90z165w9_FilesNotCallReportsUses(t *testing.T) {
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

func Test_cz5v5ygcnr_LoadRefusesPackageLevelVarsButTheAllowedKinds(t *testing.T) {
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

func Test_fkq98ffv45_LoadRefusesEveryPackageLevelVarOfATestFile(t *testing.T) {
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
// (spec ADR-0004), and other in its non-test file and fixture in its test file; its package x declares a
// stdlibs of its own.
const exempt = "./testdata/exempt"

func Test_agzd3mk4yb_LoadExemptsNoPackageLevelVarByName(t *testing.T) {
	t.Parallel()
	// Arrange: nothing, the fixture module as it is.

	// Act
	_, err := ssca.Load(ssca.Module(exempt))

	// Assert
	wantProblems(t, err, []string{
		"testdata/exempt/internal/load/load.go:4:5: declares var d9s.ch/golang-stack/ssca/internal/load.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load.go:6:5: declares var d9s.ch/golang-stack/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load_test.go:3:5: declares var d9s.ch/golang-stack/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
		"testdata/exempt/x/x.go:4:5: declares var d9s.ch/golang-stack/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_zptggx1c0c_OptOutOfPackageVarExcusesTheNamedVar(t *testing.T) {
	t.Parallel()
	// Arrange: the opt-out names internal/load's stdlibs alone.
	cache := ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "spec ADR-0004")

	// Act
	_, err := ssca.Load(ssca.Module(exempt), cache)

	// Assert
	wantProblems(t, err, []string{
		"testdata/exempt/internal/load/load.go:6:5: declares var d9s.ch/golang-stack/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
		"testdata/exempt/internal/load/load_test.go:3:5: declares var d9s.ch/golang-stack/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
		"testdata/exempt/x/x.go:4:5: declares var d9s.ch/golang-stack/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_qhwgs36baw_InvalidOptOutsFailTheLoad(t *testing.T) {
	t.Parallel()
	const (
		file       = "Ignored opts out for a file, named by its package's import path and its name joined by a slash, path/name.go"
		unsafeFile = "Unsafe opts out for a file, named by its package's import path and its name joined by a slash, path/name.go"
	)
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"defaults", []ssca.Option{ssca.OptOut(0, "m.f", "r"), ssca.OptOut(ssca.Unsafe+1, "m.f", "r")}, []string{
			`OptOut(Default(0), "m.f", "r"): no default a Load can opt out of: name one of the Default constants`,
			`OptOut(Default(12), "m.f", "r"): no default a Load can opt out of: name one of the Default constants`,
		}},
		{"reasons", []ssca.Option{ssca.OptOut(ssca.PackageVar, "m.v", ""), ssca.OptOut(ssca.Skip, "m.f", " \t"), ssca.OptOut(ssca.Ignored, "m/gen.go", ""), ssca.OptOut(ssca.Unsafe, "m/raw.go", " ")}, []string{
			`OptOut(PackageVar, "m.v", ""): an empty reason`,
			`OptOut(Skip, "m.f", " \t"): an empty reason`,
			`OptOut(Ignored, "m/gen.go", ""): an empty reason`,
			`OptOut(Unsafe, "m/raw.go", " "): an empty reason`,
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
		{"declarations", []ssca.Option{ssca.OptOut(ssca.DocComment, "10kpm/x/api", "r"), ssca.OptOut(ssca.DocComment, "m._", "r")}, []string{
			`OptOut(DocComment, "10kpm/x/api", "r"): invalid scope "10kpm/x/api": DocComment opts out for a declaration, named by its package's import path and its name joined by a dot, path.Name, a method as path.Type.Name`,
			`OptOut(DocComment, "m._", "r"): invalid scope "m._": DocComment opts out for a declaration, named by its package's import path and its name joined by a dot, path.Name, a method as path.Type.Name`,
		}},
		{"files", []ssca.Option{
			ssca.OptOut(ssca.Ignored, "", "r"), ssca.OptOut(ssca.Ignored, "gen.go", "r"), ssca.OptOut(ssca.Ignored, ".", "r"),
			ssca.OptOut(ssca.Ignored, "/abs/gen.go", "r"), ssca.OptOut(ssca.Ignored, "m//gen.go", "r"), ssca.OptOut(ssca.Ignored, "m/../gen.go", "r"),
			ssca.OptOut(ssca.Ignored, "./gen.go", "r"), ssca.OptOut(ssca.Ignored, "../gen.go", "r"), ssca.OptOut(ssca.Ignored, `m\gen.go`, "r"),
			ssca.OptOut(ssca.Unsafe, "", "r"), ssca.OptOut(ssca.Unsafe, "raw.go", "r"), ssca.OptOut(ssca.Unsafe, "/abs/raw.go", "r"),
			ssca.OptOut(ssca.Unsafe, "m/../raw.go", "r"), ssca.OptOut(ssca.Unsafe, `m\raw.go`, "r"),
		}, []string{
			`OptOut(Ignored, "", "r"): invalid scope "": ` + file,
			`OptOut(Ignored, "gen.go", "r"): invalid scope "gen.go": ` + file,
			`OptOut(Ignored, ".", "r"): invalid scope ".": ` + file,
			`OptOut(Ignored, "/abs/gen.go", "r"): invalid scope "/abs/gen.go": ` + file,
			`OptOut(Ignored, "m//gen.go", "r"): invalid scope "m//gen.go": ` + file,
			`OptOut(Ignored, "m/../gen.go", "r"): invalid scope "m/../gen.go": ` + file,
			`OptOut(Ignored, "./gen.go", "r"): invalid scope "./gen.go": ` + file,
			`OptOut(Ignored, "../gen.go", "r"): invalid scope "../gen.go": ` + file,
			`OptOut(Ignored, "m\\gen.go", "r"): invalid scope "m\\gen.go": ` + file,
			`OptOut(Unsafe, "", "r"): invalid scope "": ` + unsafeFile,
			`OptOut(Unsafe, "raw.go", "r"): invalid scope "raw.go": ` + unsafeFile,
			`OptOut(Unsafe, "/abs/raw.go", "r"): invalid scope "/abs/raw.go": ` + unsafeFile,
			`OptOut(Unsafe, "m/../raw.go", "r"): invalid scope "m/../raw.go": ` + unsafeFile,
			`OptOut(Unsafe, "m\\raw.go", "r"): invalid scope "m\\raw.go": ` + unsafeFile,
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

func Test_vc09783pzr_StaleOptOutsFailTheLoad(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		options []ssca.Option
		want    []string
	}{
		{"judged", []ssca.Option{
			ssca.Module(exempt),
			ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "the cache"),
			ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/internal/load.cache", "renamed"),
			ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/x.other", "elsewhere"),
			ssca.OptOut(ssca.Init, "d9s.ch/golang-stack/ssca/internal/load.init", "none"),
			ssca.OptOut(ssca.Skip, "d9s.ch/golang-stack/ssca/x.Run", "no skip"),
		}, []string{
			`OptOut(PackageVar, "d9s.ch/golang-stack/ssca/internal/load.cache", "renamed"): stale: Load refuses nothing of PackageVar in d9s.ch/golang-stack/ssca/internal/load.cache`,
			`OptOut(PackageVar, "d9s.ch/golang-stack/ssca/x.other", "elsewhere"): stale: Load refuses nothing of PackageVar in d9s.ch/golang-stack/ssca/x.other`,
			`OptOut(Init, "d9s.ch/golang-stack/ssca/internal/load.init", "none"): stale: Load refuses nothing of Init in d9s.ch/golang-stack/ssca/internal/load.init`,
			`OptOut(Skip, "d9s.ch/golang-stack/ssca/x.Run", "no skip"): stale: Load refuses nothing of Skip in d9s.ch/golang-stack/ssca/x.Run`,
			"testdata/exempt/internal/load/load.go:6:5: declares var d9s.ch/golang-stack/ssca/internal/load.other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
			"testdata/exempt/internal/load/load_test.go:3:5: declares var d9s.ch/golang-stack/ssca/internal/load.fixture, a package-level var of a test file [PackageVar]",
			"testdata/exempt/x/x.go:4:5: declares var d9s.ch/golang-stack/ssca/x.stdlibs, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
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

func Test_cz5v5ygcnr_LoadReadsSeparatedEmbedDirectives(t *testing.T) {
	t.Parallel()
	// Arrange: a //go:embed directive precedes Text across a blank line and a doc comment, Block
	// across a block comment, and Grouped in a group across a blank line; Other follows Block, which
	// the directive before it belongs to.
	dir := writeModule(t, map[string]string{
		"go.mod": "module embeds\n\ngo 1.27\n",
		"a.txt":  "hi\n",
		"a.go": "package embeds\n\nimport _ \"embed\"\n\n//go:embed a.txt\n\n// Text is the greeting.\nvar Text string\n\n" +
			"//go:embed a.txt\n/* Block is read across a block comment. */\nvar Block string\n\n// Other follows Block.\nvar Other string\n\n" +
			"var (\n\t//go:embed a.txt\n\n\t// Grouped is in a group.\n\tGrouped string\n)\n",
	})

	// Act
	_, err := ssca.Load(ssca.Module(dir))

	// Assert
	wantProblemsEndingIn(t, err, []string{
		"/a.go:15:5: declares var embeds.Other, a package-level var other than a sentinel error, a compiled regexp or an embed target [PackageVar]",
	})
}

func Test_fvpazeye80_LoadRefusesInitFunctions(t *testing.T) {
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

func Test_yyggcyyt90_OptOutOfInitExcusesOnePackagesInitFunctions(t *testing.T) {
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

func Test_rqw24k1j72_TestFilesNotCallReportsUsesInTests(t *testing.T) {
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

func Test_g5zbxd0sak_NotCallRejectsNamesThatCanNeverMatch(t *testing.T) {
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

func Test_g5zbxd0sak_NotCallOnTheZeroCodeAcceptsOnlyBuiltins(t *testing.T) {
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

func Test_yv0sbww54n_NotCallNamesAGenericTypesMethodByItsOrigin(t *testing.T) {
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
