package ssca_test

import (
	"slices"
	"strings"
	"testing"

	"10kpm/ssca"
)

func Test_p19b16vs_EmptySelectionFailsUnlessAllowed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		allow bool
		want  []string
	}{
		{"empty", false, []string{
			`ssca: Packages().That().HaveNameSuffix("zzz").Must().NotImport("os"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
		{"allowed", true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			selection := ssca.Load(rec, selectFixture).Packages().That().HaveNameSuffix("zzz")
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

func Test_njwtbsgm_RuleWithoutConditionFails(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := ssca.Load(rec, selectFixture)

	// Act
	code.Packages().Must().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: Packages().Must(): no condition after Must(), and a rule without a condition proves nothing",
	})
}

func Test_g9svs9j8_InvalidArgumentsFailTheRule(t *testing.T) {
	t.Parallel()
	// NotImport("testing") alone would report the fixture's test files.
	code := ssca.Load(t, selectFixture)
	const several = `ssca: Files().Must().NotImport("testing").HaveNameMatching("(").NotImport("a/.../b").HaveNoVarsExcept(VarKind(0)).OnlyImport().NotCall().NotCall(" "): `
	const one = `ssca: Files().Must().NotImport("testing").HaveNameMatching("("): `
	const selectors = `ssca: Packages().That().HaveImportPath("").HaveImportPath("/abs").HaveImportPath("trail/").HaveImportPath("...").Must().NotImport("testing"): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"several", code.Files().Must().NotImport("testing").HaveNameMatching("(").NotImport("a/.../b").HaveNoVarsExcept(ssca.VarKind(0)).OnlyImport().NotCall().NotCall(" "), []string{
			several + "HaveNameMatching(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
			several + `NotImport("a/.../b"): invalid import path pattern "a/.../b"`,
			several + "HaveNoVarsExcept(VarKind(0)): unknown var kind VarKind(0)",
			several + "OnlyImport(): no pattern",
			several + "NotCall(): no name",
			several + `NotCall(" "): an empty name`,
		}},
		{"one", code.Files().Must().NotImport("testing").HaveNameMatching("("), []string{
			one + "HaveNameMatching(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
		}},
		{"selectors", code.Packages().That().HaveImportPath("").HaveImportPath("/abs").HaveImportPath("trail/").
			HaveImportPath("...").Must().NotImport("testing"), []string{
			selectors + `HaveImportPath(""): invalid import path pattern ""`,
			selectors + `HaveImportPath("/abs"): invalid import path pattern "/abs"`,
			selectors + `HaveImportPath("trail/"): invalid import path pattern "trail/"`,
			selectors + `HaveImportPath("..."): invalid import path pattern "..."`,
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

func Test_v6r32ve6_MalformedImportPathPatternsAreInvalidArguments(t *testing.T) {
	t.Parallel()
	code := ssca.Load(t, selectFixture)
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

func Test_nxds8wsb_SelectionsAreValues(t *testing.T) {
	t.Parallel()
	// Each rule under test shares its start with a sibling derived after it: a narrowed selection, a
	// further condition, a further invalid argument. Three steps of a kind leave room in the slice
	// behind them, so a sibling that appended in place would overwrite the rule's last step.
	selection := ssca.Load(t, selectFixture).Packages()
	_ = selection.HaveNameSuffix("core").AllowEmpty()
	conditions := selection.Must().HaveNoInit().HaveNoInit().HaveNoInit()
	problems := selection.Must().HaveNameMatching("(").HaveNameMatching("[").HaveNameMatching("*")
	names := []string{
		"ssca: testdata/select/appcore/appcore.go:1:1: package appcore: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [HaveNameMatching]",
	}
	const chain = `ssca: Packages().Must().HaveNameMatching("(").HaveNameMatching("[").HaveNameMatching("*").HaveNameMatching("+"): `
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"selection", selection.Must().HaveNameMatching("^$"), names},
		{"conditions", conditions.HaveNameMatching("^$"), names},
		{"invalid arguments", problems.HaveNameMatching("+"), []string{
			chain + "HaveNameMatching(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
			chain + "HaveNameMatching(\"[\"): invalid regexp: error parsing regexp: missing closing ]: `[`",
			chain + "HaveNameMatching(\"*\"): invalid regexp: error parsing regexp: missing argument to repetition operator: `*`",
			chain + "HaveNameMatching(\"+\"): invalid regexp: error parsing regexp: missing argument to repetition operator: `+`",
		}},
	}
	_ = selection.Must().HaveNameMatching("^$").HaveNameMatching("(")
	_ = conditions.HaveNoInit()
	_ = problems.HaveNameMatching("?")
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

func Test_rxzxzdmb_PhasesOfferOnlyTheirSteps(t *testing.T) {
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
}

func Test_v80rgyjq_ViolationsAreErrorfsInPositionOrder(t *testing.T) {
	t.Parallel()
	// Arrange: the conditions are chained against the order of their findings, and c.go uses
	// time.Since before time.Now on one line, against the order of their texts.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/report/...")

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

func Test_sparjatp_PositionsAreRelativeToTheTestDirectory(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	// Arrange
	t.Chdir("testdata/report")
	rec := record(t)
	code := ssca.Load(rec, "./...")

	// Act
	code.Packages().Must().NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: a/a.go:4:2: imports "os", which is forbidden [NotImport]`,
		`ssca: a/b.go:3:8: imports "os", which is forbidden [NotImport]`,
	})
}

func Test_ebhn5h02_ViolationsIgnoreLineDirectives(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/linedirective/a/Bad_Name.go starts with //line good.go:10, which would move
	// its package clause to good.go:10 and its import to good.go:12.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/linedirective/...")

	// Act
	code.Files().Must().HaveNameMatching(`^[a-z]+\.go$`).NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: testdata/linedirective/a/Bad_Name.go:2:1: file Bad_Name.go: name does not match ^[a-z]+\.go$ [HaveNameMatching]`,
		`ssca: testdata/linedirective/a/Bad_Name.go:4:8: imports "os", which is forbidden [NotImport]`,
	})
}

func Test_kb2kw003_LoadErrorsIgnoreLineDirectives(t *testing.T) {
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
			rec := record(t)
			pattern := writeModule(t, map[string]string{"go.mod": goMod, "a.go": tc.file}) + "/..."

			// Act
			ssca.Load(rec, pattern)

			// Assert
			if len(rec.fatals) != 1 || !strings.Contains(rec.fatals[0], tc.want) || strings.Contains(rec.fatals[0], "other.go") {
				t.Errorf("fatal failures %q, want one containing %q and no other.go", rec.fatals, tc.want)
			}
		})
	}
}

func Test_gqf3erze_ARuleReportsOnlyTheFirstReasonItProvesNothing(t *testing.T) {
	t.Parallel()
	// Both rules have an empty selection and no condition; the first also has an invalid argument.
	code := ssca.Load(t, selectFixture)
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"invalid argument", code.Packages().That().HaveNameSuffix("zzz").Must().HaveNameMatching("("), []string{
			`ssca: Packages().That().HaveNameSuffix("zzz").Must().HaveNameMatching("("): HaveNameMatching("("): invalid regexp: error parsing regexp: missing closing ): ` + "`(`",
		}},
		{"no condition", code.Packages().That().HaveNameSuffix("zzz").Must(), []string{
			`ssca: Packages().That().HaveNameSuffix("zzz").Must(): no condition after Must(), and a rule without a condition proves nothing`,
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

func Test_ghw4g7y3_FailuresNameTheChainAsWritten(t *testing.T) {
	t.Parallel()
	// Every step of each kind, in a rule that ends in an invalid argument, so that its chain is named.
	code := ssca.Load(t, selectFixture)
	const regexpError = "invalid regexp: error parsing regexp: missing closing ): `(`"
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"packages", code.Packages().That().HaveImportPath("select/...").HaveNameSuffix("core").AllowEmpty().Must().
			NotImport("os").OnlyImport("std").NotCall("panic").HaveNoVarsExcept(ssca.SentinelError, ssca.Embedded).HaveNoInit().
			ExportExactly("Run").HaveNameMatching("("), []string{
			`ssca: Packages().That().HaveImportPath("select/...").HaveNameSuffix("core").AllowEmpty().Must().NotImport("os").OnlyImport("std").NotCall("panic").HaveNoVarsExcept(SentinelError, Embedded).HaveNoInit().ExportExactly("Run").HaveNameMatching("("): HaveNameMatching("("): ` + regexpError,
		}},
		{"files", code.Files().That().InPackage("select/...").AreTests().AreNotTests().AllowEmpty().Must().
			NotImport("os").OnlyImport("std").NotCall("panic").HaveNoVarsExcept(ssca.CompiledRegexp).HaveNoInit().
			HaveNameMatching("("), []string{
			`ssca: Files().That().InPackage("select/...").AreTests().AreNotTests().AllowEmpty().Must().NotImport("os").OnlyImport("std").NotCall("panic").HaveNoVarsExcept(CompiledRegexp).HaveNoInit().HaveNameMatching("("): HaveNameMatching("("): ` + regexpError,
		}},
		{"funcs", code.Funcs().That().InPackage("select/...").AreExported().AllowEmpty().Must().HaveDocComment().
			HaveNameMatching("("), []string{
			`ssca: Funcs().That().InPackage("select/...").AreExported().AllowEmpty().Must().HaveDocComment().HaveNameMatching("("): HaveNameMatching("("): ` + regexpError,
		}},
		{"types", code.Types().That().InPackage("select/...").AreExported().AllowEmpty().Must().HaveDocComment().
			HaveNameMatching("("), []string{
			`ssca: Types().That().InPackage("select/...").AreExported().AllowEmpty().Must().HaveDocComment().HaveNameMatching("("): HaveNameMatching("("): ` + regexpError,
		}},
		{"tests", code.Tests().That().InPackage("select/...", "a/.../b").AllowEmpty().Must().HaveAAAMarkers(), []string{
			`ssca: Tests().That().InPackage("select/...", "a/.../b").AllowEmpty().Must().HaveAAAMarkers(): InPackage("select/...", "a/.../b"): invalid import path pattern "a/.../b"`,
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

func Test_nn8b61by_CheckFailuresPointAtTheCaller(t *testing.T) {
	t.Parallel()
	// Arrange: a rule of every kind that reports violations, and one that proves nothing.
	rec := record(t)
	code := ssca.Load(rec, selectFixture)
	rules := []checker{
		code.Packages().Must().HaveNameMatching("^$"),
		code.Files().Must().HaveNameMatching("^$"),
		code.Funcs().Must().HaveNameMatching("^$"),
		code.Types().Must().HaveNameMatching("^$"),
		code.Tests().Must().HaveAAAMarkers(),
		code.Packages().Must(),
	}

	// Act
	checkEach(rec, rules)

	// Assert
	if len(rec.errors) == 0 {
		t.Fatal("no failure reported")
	}
	for i, caller := range rec.callers {
		if caller != "10kpm/ssca_test.checkEach" {
			t.Errorf("failure %q is reported at %s, want 10kpm/ssca_test.checkEach", rec.errors[i], caller)
		}
	}
}

func Test_a3tjg78p_LoadFailurePointsAtTheCaller(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)

	// Act
	ssca.Load(rec, "./testdata/missing")

	// Assert
	if !slices.Equal(rec.callers, []string{"10kpm/ssca_test.Test_a3tjg78p_LoadFailurePointsAtTheCaller"}) {
		t.Errorf("failures %q are reported at %q, want the test itself", rec.fatals, rec.callers)
	}
}

func Test_m2d9zs5d_PackagesAreReportedAtTheirFirstNonTestFile(t *testing.T) {
	t.Parallel()
	// Arrange: in testdata/positions, later holds z.go and a_test.go, which sorts before it;
	// onlytests holds an in-package test file alone, xonly an external test file alone.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/positions/...")

	// Act
	code.Packages().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/positions/later/z.go:1:1: package later: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/positions/onlytests/a_test.go:1:1: package onlytests: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/positions/xonly/x_test.go:1:1: package xonly: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_z0v8gjws_AnExternalTestPackageAloneIsNamedWithoutTest(t *testing.T) {
	t.Parallel()
	// Arrange: testdata/positions/xonly holds x_test.go of package xonly_test, and nothing else.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/positions/xonly")

	// Act
	code.Packages().Must().HaveNameMatching("^xonly$").Check(rec)

	// Assert
	wantErrors(t, rec, nil)
}
