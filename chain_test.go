package ssca_test

import (
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

func Test_ct1egmv470_EmptySelectionFailsUnlessAllowed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		allow bool
		want  []string
	}{
		{"empty", false, []string{
			`ssca: Packages().NameEndsWith("zzz").Must().NotImport("os"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
		{"allowed", true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			selection := loaded(t, ssca.Module(selectFixture)).Packages().NameEndsWith("zzz")
			if tc.allow {
				selection = selection.AllowEmpty()
			}

			// Act
			selection.Must().NotImport("os").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_q2fkcc1wag_RuleWithoutConditionFails(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().Must().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: Packages().Must(): no condition after Must(), and a rule without a condition proves nothing",
	})
}

func Test_qy5w8w02t6_InvalidArgumentsFailTheRule(t *testing.T) {
	t.Parallel()
	// NotImport("testing") alone would report the fixture's test files.
	code := loaded(t, ssca.Module(selectFixture))
	const several = `ssca: Files().Must().NotImport("testing").MatchName("(").NotImport("a/.../b").OnlyImport().NotCall().NotCall(" "): `
	const one = `ssca: Files().Must().NotImport("testing").MatchName("("): `
	const selectors = `ssca: Packages().At("").At("/abs").Inside("trail/").At("...").NameEndsWith().Must().NotImport("testing"): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"several", code.Files().Must().NotImport("testing").MatchName("(").NotImport("a/.../b").OnlyImport().NotCall().NotCall(" "), []string{
			several + "MatchName(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
			several + `NotImport("a/.../b"): invalid import path pattern "a/.../b"`,
			several + "OnlyImport(): no pattern",
			several + "NotCall(): no name",
			several + `NotCall(" "): an empty name`,
		}},
		{"one", code.Files().Must().NotImport("testing").MatchName("("), []string{
			one + "MatchName(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
		}},
		{"selectors", code.Packages().At("").At("/abs").Inside("trail/").At("...").NameEndsWith().Must().NotImport("testing"), []string{
			selectors + `At(""): invalid path ""`,
			selectors + `At("/abs"): invalid path "/abs"`,
			selectors + `Inside("trail/"): invalid path "trail/"`,
			selectors + `At("..."): invalid path "..."`,
			selectors + "NameEndsWith(): no string",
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

func Test_eqzq8h64rg_MalformedImportPathPatternsAreInvalidArguments(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	cases := []struct {
		pattern string
		valid   bool
	}{
		{"os ", false},
		{"./os", false},
		{"o s", false},
		{"a//b", false},
		{"os/./x", false},
		{"a/../b", false},
		{"std", true},
		{"golang.org/x/net/...", true},
		{"a.b-c~d+e_f/v2", true},
	}
	for _, tc := range cases {
		t.Run(tc.pattern, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			var want []string
			if !tc.valid {
				text := `NotImport("` + tc.pattern + `")`
				want = []string{"ssca: Packages().Must()." + text + ": " + text + `: invalid import path pattern "` + tc.pattern + `"`}
			}

			// Act
			code.Packages().Must().NotImport(tc.pattern).Check(rec)

			// Assert: a valid pattern may still find imports to report
			invalid := slices.DeleteFunc(slices.Clone(rec.errors), func(e string) bool { return !strings.Contains(e, "invalid import path pattern") })
			if !slices.Equal(invalid, want) {
				t.Errorf("invalid arguments %q, want %q", invalid, want)
			}
		})
	}
}

func Test_fr92f95vr0_SelectionsAreValues(t *testing.T) {
	t.Parallel()
	// Each rule under test shares its start with a sibling derived after it: a narrowed selection, a
	// step down, a set operation, a further condition, a further invalid argument. Three steps of a
	// kind leave room in the slice behind them, so a sibling that appended in place would overwrite
	// the rule's last step; a set operation that wrote into an operand would change the operand.
	selection := loaded(t, ssca.Module(selectFixture)).Packages()
	_ = selection.NameEndsWith("core").AllowEmpty()
	_ = selection.Files().NonTest()
	core := selection.At("select/core")
	union := core.Or(selection.At("select/web"))
	_ = core.Or(selection.At("select/appcore"))
	_ = union.And(core).Except(core)
	files := selection.Files().Test()
	_ = files.Or(selection.Files().NonTest())
	_ = selection.Except(selection)
	conditions := selection.Must().NotImport("plugin").NotImport("plugin").NotImport("plugin")
	problems := selection.Must().MatchName("(").MatchName("[").MatchName("*")
	names := []string{
		"ssca: testdata/select/appcore/appcore.go:1:1: package appcore: name does not match ^$ [MatchName]",
		"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [MatchName]",
		"ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [MatchName]",
		"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [MatchName]",
	}
	const chain = `ssca: Packages().Must().MatchName("(").MatchName("[").MatchName("*").MatchName("+"): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"selection", selection.Must().MatchName("^$"), names},
		{"operand", core.Must().MatchName("^$"), names[1:2]},
		{"set operation", union.Must().MatchName("^$"), []string{names[1], names[3]}},
		{"step down", files.Must().MatchName("^$"), []string{
			"ssca: testdata/select/core/core_test.go:1:1: file core_test.go: name does not match ^$ [MatchName]",
			"ssca: testdata/select/web/web_test.go:1:1: file web_test.go: name does not match ^$ [MatchName]",
		}},
		{"conditions", conditions.MatchName("^$"), names},
		{"invalid arguments", problems.MatchName("+"), []string{
			chain + "MatchName(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
			chain + "MatchName(\"[\"): invalid regexp: error parsing regexp: missing closing ]: `[`",
			chain + "MatchName(\"*\"): invalid regexp: error parsing regexp: missing argument to repetition operator: `*`",
			chain + "MatchName(\"+\"): invalid regexp: error parsing regexp: missing argument to repetition operator: `+`",
		}},
	}
	_ = selection.Must().MatchName("^$").MatchName("(")
	_ = conditions.NotImport("plugin")
	_ = problems.MatchName("?")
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

func Test_tx4mtz7yq3_PhasesOfferOnlyTheirSteps(t *testing.T) {
	t.Parallel()
	// Arrange: nothing, the declared API is read from ssca's own source.

	// Act
	methods, err := methodsOf(".")
	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, selection := range []string{"Packages", "Files", "Funcs", "Types", "Tests"} {
		if !slices.Contains(methods[selection], "Must") || slices.Contains(methods[selection], "Check") {
			t.Errorf("selection %s has methods %q, want Must and no Check", selection, methods[selection])
		}
	}
	for _, rule := range []string{"PackageRule", "FileRule", "FuncRule", "TypeRule", "TestRule"} {
		if !slices.Contains(methods[rule], "Check") || slices.Contains(methods[rule], "Must") {
			t.Errorf("rule %s has methods %q, want Check and no Must", rule, methods[rule])
		}
	}
	steps := map[string][]string{
		"Packages": {"Files", "Funcs", "Types", "Tests"},
		"Files":    {"Funcs", "Types", "Tests"},
		"Funcs":    {},
		"Types":    {},
		"Tests":    {},
	}
	for selection, down := range steps {
		for _, step := range []string{"Packages", "Files", "Funcs", "Types", "Tests"} {
			if slices.Contains(methods[selection], step) != slices.Contains(down, step) {
				t.Errorf("selection %s has methods %q, want of the steps exactly %q", selection, methods[selection], down)
			}
		}
	}
}

func Test_bv4g9b3d43_ViolationsAreErrorfsInPositionOrder(t *testing.T) {
	t.Parallel()
	// Arrange: the conditions are chained against the order of their findings, and c.go uses
	// time.Since before time.Now on one line, against the order of their texts.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/report"))

	// Act
	code.Packages().Must().NotCall("time.Now", "time.Since").NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: testdata/report/a/a.go:4:2: imports "os", which is forbidden [NotImport]`,
		"ssca: testdata/report/a/a.go:9:30: uses time.Now [NotCall]",
		`ssca: testdata/report/a/b.go:3:8: imports "os", which is forbidden [NotImport]`,
		"ssca: testdata/report/a/c.go:6:19: uses time.Since [NotCall]",
		"ssca: testdata/report/a/c.go:6:30: uses time.Now [NotCall]",
	})
}

func Test_ea8b8pdg6q_PositionsAreRelativeToTheTestDirectory(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	// Arrange
	t.Chdir("testdata/report")
	rec := record(t)
	code := loaded(t)

	// Act
	code.Packages().Must().NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: a/a.go:4:2: imports "os", which is forbidden [NotImport]`,
		`ssca: a/b.go:3:8: imports "os", which is forbidden [NotImport]`,
	})
}

func Test_mvt5s05djg_ViolationsIgnoreLineDirectives(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/linedirective/a/Bad_Name.go starts with //line good.go:10, which would move
	// its package clause to good.go:10 and its import to good.go:12.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/linedirective"))

	// Act
	code.Files().Must().MatchName(`^[a-z]+\.go$`).NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: testdata/linedirective/a/Bad_Name.go:2:1: file Bad_Name.go: name does not match ^[a-z]+\.go$ [MatchName]`,
		`ssca: testdata/linedirective/a/Bad_Name.go:4:8: imports "os", which is forbidden [NotImport]`,
	})
}

func Test_mvt5s05djg_LoadErrorsIgnoreLineDirectives(t *testing.T) {
	t.Parallel()
	const goMod = "module broken\n\ngo 1.27\n"
	cases := []struct {
		name string
		file string
		want string
	}{
		{"type error", "//line other.go:100\npackage broken\n\nvar x int = \"s\"\n", "/a.go:4:13: "},
		{"syntax error", "//line other.go:100\npackage broken\n\nfunc f() { return ) }\n", "/a.go:4:19: "},
		{"forbidden internal import", "//line other.go:100\npackage broken\n\nimport _ \"internal/goarch\"\n", "/a.go:4:10: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			dir := writeModule(t, map[string]string{"go.mod": goMod, "a.go": tc.file})

			// Act
			_, err := ssca.Load(ssca.Module(dir))

			// Assert
			wantLoadError(t, err, tc.want)
			if err != nil && strings.Contains(err.Error(), "other.go") {
				t.Errorf("Load: %v, want no other.go", err)
			}
		})
	}
}

func Test_cwv0ns17s3_ARuleReportsOnlyTheFirstReasonItProvesNothing(t *testing.T) {
	t.Parallel()
	// Each rule has an empty selection and an At argument that matches nothing; the first has an
	// invalid argument too, the first two no condition.
	code := loaded(t, ssca.Module(selectFixture))
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"invalid argument", code.Packages().NameEndsWith("zzz").At("select/gone").Must().MatchName("("), []string{
			`ssca: Packages().NameEndsWith("zzz").At("select/gone").Must().MatchName("("): MatchName("("): invalid regexp: error parsing regexp: missing closing ): ` + "`(`",
		}},
		{"no condition", code.Packages().NameEndsWith("zzz").At("select/gone").Must(), []string{
			`ssca: Packages().NameEndsWith("zzz").At("select/gone").Must(): no condition after Must(), and a rule without a condition proves nothing`,
		}},
		{"unmatched argument", code.Packages().NameEndsWith("zzz").At("select/gone").Must().MatchName("^$"), []string{
			`ssca: Packages().NameEndsWith("zzz").At("select/gone").Must().MatchName("^$"): At("select/gone"): path "select/gone" matches no package of the selection, and a rule that names what it does not find proves less than it says`,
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

func Test_mpg8nak4v0_FailuresNameTheChainAsWritten(t *testing.T) {
	t.Parallel()
	// Every step of each kind, in a rule that ends in an invalid argument, so that its chain is named:
	// the steps down, the selectors, each set operation with its operand's chain, AllowEmpty(), Must()
	// and the conditions.
	code := loaded(t, ssca.Module(selectFixture))
	const regexpError = "invalid regexp: error parsing regexp: missing closing ): `(`"
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"packages", code.Packages().At("select/core").Inside("select").NameStartsWith("c").NameEndsWith("e").NameContains("or").
			NameMatches("^c").Or(code.Packages().At("select/web")).And(code.Packages()).Except(code.Packages().NameStartsWith("z")).
			AllowEmpty().Must().NotImport("os").OnlyImport("std").NotCall("panic").
			ExportExactly("Run").MatchName("("), []string{
			`ssca: Packages().At("select/core").Inside("select").NameStartsWith("c").NameEndsWith("e").NameContains("or").NameMatches("^c").Or(Packages().At("select/web")).And(Packages()).Except(Packages().NameStartsWith("z")).AllowEmpty().Must().NotImport("os").OnlyImport("std").NotCall("panic").ExportExactly("Run").MatchName("("): MatchName("("): ` + regexpError,
		}},
		{"files", code.Packages().Files().Test().NonTest().NameStartsWith("c").NameEndsWith(".go").NameContains("o").NameMatches("o").
			Or(code.Files()).And(code.Files().NonTest()).Except(code.Files().Test()).AllowEmpty().Must().
			NotImport("os").OnlyImport("std").NotCall("panic").MatchName("("), []string{
			`ssca: Packages().Files().Test().NonTest().NameStartsWith("c").NameEndsWith(".go").NameContains("o").NameMatches("o").Or(Files()).And(Files().NonTest()).Except(Files().Test()).AllowEmpty().Must().NotImport("os").OnlyImport("std").NotCall("panic").MatchName("("): MatchName("("): ` + regexpError,
		}},
		{"funcs", code.Packages().Files().Funcs().Test().NonTest().Exported().Unexported().NameStartsWith("R").NameEndsWith("n").
			NameContains("u").NameMatches("^R").Or(code.Funcs()).And(code.Funcs().Exported()).Except(code.Funcs().Test()).
			AllowEmpty().Must().MatchName("("), []string{
			`ssca: Packages().Files().Funcs().Test().NonTest().Exported().Unexported().NameStartsWith("R").NameEndsWith("n").NameContains("u").NameMatches("^R").Or(Funcs()).And(Funcs().Exported()).Except(Funcs().Test()).AllowEmpty().Must().MatchName("("): MatchName("("): ` + regexpError,
		}},
		{"types", code.Packages().Types().Test().NonTest().Exported().Unexported().NameStartsWith("E").NameEndsWith("e").
			NameContains("n").NameMatches("^E").Or(code.Types()).And(code.Types().Exported()).Except(code.Types().Test()).
			AllowEmpty().Must().MatchName("("), []string{
			`ssca: Packages().Types().Test().NonTest().Exported().Unexported().NameStartsWith("E").NameEndsWith("e").NameContains("n").NameMatches("^E").Or(Types()).And(Types().Exported()).Except(Types().Test()).AllowEmpty().Must().MatchName("("): MatchName("("): ` + regexpError,
		}},
		{"tests", code.Packages().At("select/core").Files().Tests().NameStartsWith("T").NameEndsWith("e").NameContains("C").
			NameMatches("^T").Or(code.Tests()).And(code.Packages().Tests()).Except(code.Tests().NameStartsWith("Fuzz")).AllowEmpty().
			Must().MatchName("("), []string{
			`ssca: Packages().At("select/core").Files().Tests().NameStartsWith("T").NameEndsWith("e").NameContains("C").NameMatches("^T").Or(Tests()).And(Packages().Tests()).Except(Tests().NameStartsWith("Fuzz")).AllowEmpty().Must().MatchName("("): MatchName("("): ` + regexpError,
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

func Test_hw4ch05ffk_CheckFailuresPointAtTheCaller(t *testing.T) {
	t.Parallel()
	// Arrange: a rule of every kind that reports violations, and one that proves nothing.
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))
	rules := []checker{
		code.Packages().Must().MatchName("^$"),
		code.Files().Must().MatchName("^$"),
		code.Funcs().Must().MatchName("^$"),
		code.Types().Must().MatchName("^$"),
		code.Tests().Must().MatchName("^$"),
		code.Packages().Must(),
	}

	// Act
	checkEach(rec, rules)

	// Assert
	if len(rec.errors) == 0 {
		t.Fatal("no failure reported")
	}
	for i, caller := range rec.callers {
		if caller != "d9s.ch/golang-stack/ssca_test.checkEach" {
			t.Errorf("failure %q is reported at %s, want d9s.ch/golang-stack/ssca_test.checkEach", rec.errors[i], caller)
		}
	}
}

func Test_pd5rw14ph6_PackagesAreReportedAtTheirFirstNonTestFile(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/positions, later holds z.go and a_test.go, which sorts before it;
	// onlytests holds an in-package test file alone, xonly an external test file alone.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/positions"))

	// Act
	code.Packages().Must().MatchName("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/positions/later/z.go:1:1: package later: name does not match ^$ [MatchName]",
		"ssca: testdata/positions/onlytests/a_test.go:1:1: package onlytests: name does not match ^$ [MatchName]",
		"ssca: testdata/positions/xonly/x_test.go:1:1: package xonly: name does not match ^$ [MatchName]",
	})
}

func Test_j2k35tqnp4_AnExternalTestPackageAloneIsNamedWithoutTest(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/positions/xonly holds x_test.go of package xonly_test, and nothing else.
	rec := record(t)
	code := loaded(t, ssca.Module("./testdata/positions"))

	// Act
	code.Packages().At("positions/xonly").Must().MatchName("^xonly$").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}

func Test_z9fjcqkw7k_SetOperationsRefuseSelectionsOfTwoLoads(t *testing.T) {
	t.Parallel()
	// selects and positions are two modules; again is a second Load of testdata/select, written
	// otherwise, which shares its cached load.
	selects := loaded(t, ssca.Module(selectFixture))
	positions := loaded(t, ssca.Module("./testdata/positions"))
	again := loaded(t, ssca.Module("testdata/select"))
	const two = " come from two loads, and a set operation combines selections of one load"
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"Or", selects.Packages().At("select/core").Or(positions.Packages().At("positions/later")).Must().MatchName("^$"), []string{
			`ssca: Packages().At("select/core").Or(Packages().At("positions/later")).Must().MatchName("^$"): Or(Packages().At("positions/later")): ` +
				`Packages().At("select/core") and Packages().At("positions/later")` + two,
		}},
		{"And", positions.Files().And(selects.Files().Test()).Must().MatchName("^$"), []string{
			`ssca: Files().And(Files().Test()).Must().MatchName("^$"): And(Files().Test()): Files() and Files().Test()` + two,
		}},
		{"Except", selects.Tests().Except(positions.Tests()).Must().MatchName("^$"), []string{
			`ssca: Tests().Except(Tests()).Must().MatchName("^$"): Except(Tests()): Tests() and Tests()` + two,
		}},
		{"one load, loaded twice", selects.Packages().At("select/core", "select/web").And(again.Packages().Inside("select/web")).
			Must().MatchName("^$"), []string{
			"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [MatchName]",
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

func Test_v3r4dcvext_AllowEmptyCountsOnlyOnTheSelectionMustEnds(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(selectFixture))
	const only = ", and only the selection Must() ends may be allowed to be empty"
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"before a step down", code.Packages().AllowEmpty().Files().Must().MatchName("^$"), []string{
			`ssca: Packages().AllowEmpty().Files().Must().MatchName("^$"): AllowEmpty(): written before the step down Files()` + only,
		}},
		{"on the first operand", code.Funcs().NameStartsWith("Zz").AllowEmpty().Or(code.Funcs().NameStartsWith("Yy")).Must().MatchName("^$"), []string{
			`ssca: Funcs().NameStartsWith("Zz").AllowEmpty().Or(Funcs().NameStartsWith("Yy")).Must().MatchName("^$"): AllowEmpty(): written on an operand of Or` + only,
		}},
		{"on the second operand", code.Types().Except(code.Types().AllowEmpty()).Must().MatchName("^$"), []string{
			`ssca: Types().Except(Types().AllowEmpty()).Must().MatchName("^$"): AllowEmpty(): written on an operand of Except` + only,
		}},
		{"on the selection Must ends", code.Packages().At("select/core").Files().Or(code.Files().NameStartsWith("Zz")).
			NameStartsWith("Zz").AllowEmpty().Must().MatchName("^$"), nil},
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

func Test_k62sfzn0zd_TheArchitectureStepsCheckTheirArguments(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(kindsFixture))
	const types = `ssca: Types().Implementing("").NotImplementing("os.File").Embedding("").NotEmbedding("sync.Nope").Implementing("kinds/gone.I").Embedding("Nope").Must().MatchName("^$"): `
	const typeRule = `ssca: Types().Must().Implement("io.Nope").NotImplement("sync.Mutex").BeInside().BeInside("kinds/...", "./kinds"): `
	const funcRule = `ssca: Funcs().Must().NotCall().NotReference().BeInside(): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"the type selectors", code.Types().Implementing("").NotImplementing("os.File").Embedding("").NotEmbedding("sync.Nope").
			Implementing("kinds/gone.I").Embedding("Nope").Must().MatchName("^$"), []string{
			types + `Implementing(""): an empty name`,
			types + `NotImplementing("os.File"): invalid name "os.File": os.File is no interface type`,
			types + `Embedding(""): an empty name`,
			types + `NotEmbedding("sync.Nope"): invalid name "sync.Nope": package sync declares no type Nope`,
			types + `Implementing("kinds/gone.I"): invalid name "kinds/gone.I": no package kinds/gone in module kinds`,
			types + `Embedding("Nope"): invalid name "Nope": Nope is no predeclared type, and a type is named with its package's path`,
		}},
		{"the conditions on types", code.Types().Must().Implement("io.Nope").NotImplement("sync.Mutex").BeInside().BeInside("kinds/...", "./kinds"), []string{
			typeRule + `Implement("io.Nope"): invalid name "io.Nope": package io declares no type Nope`,
			typeRule + `NotImplement("sync.Mutex"): invalid name "sync.Mutex": sync.Mutex is no interface type`,
			typeRule + `BeInside(): no path`,
			typeRule + `BeInside("kinds/...", "./kinds"): "kinds/..." is a pattern, and BeInside takes a path, which it reads as Inside does: "kinds" holds kinds and every package below it`,
			typeRule + `BeInside("kinds/...", "./kinds"): invalid path "./kinds"`,
		}},
		{"the conditions on functions", code.Funcs().Must().NotCall().NotReference().BeInside(), []string{
			funcRule + "NotCall(): no name",
			funcRule + "NotReference(): no name",
			funcRule + "BeInside(): no path",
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
