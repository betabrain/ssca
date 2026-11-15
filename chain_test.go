package ssca_test

import (
	"slices"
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
	// Arrange: NotImport("testing") alone would report the fixture's test files.
	rec := record(t)
	code := ssca.Load(rec, selectFixture)

	// Act
	code.Files().Must().NotImport("testing").HaveNameMatching("(").NotImport("a/.../b").HaveNoVarsExcept(ssca.VarKind(0)).OnlyImport().Check(rec)

	// Assert
	const chain = `ssca: Files().Must().NotImport("testing").HaveNameMatching("(").NotImport("a/.../b").HaveNoVarsExcept(VarKind(0)).OnlyImport(): `
	wantErrors(t, rec, []string{
		chain + "HaveNameMatching(\"(\"): invalid regexp: error parsing regexp: missing closing ): `(`",
		chain + `NotImport("a/.../b"): invalid import path pattern "a/.../b"`,
		chain + "HaveNoVarsExcept(VarKind(0)): unknown var kind VarKind(0)",
		chain + "OnlyImport(): no pattern",
	})
}

func Test_nxds8wsb_SelectionsAreValues(t *testing.T) {
	t.Parallel()
	// Arrange: a narrowed selection and a further condition derived from the ones under test.
	rec := record(t)
	selection := ssca.Load(rec, selectFixture).Packages()
	_ = selection.HaveNameSuffix("core").AllowEmpty()
	rule := selection.Must().HaveNameMatching("^$")
	_ = rule.HaveNameMatching("(")

	// Act
	rule.Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:1:1: package appcore: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [HaveNameMatching]",
	})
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
	// Arrange: the conditions are chained against the order of their findings.
	rec := record(t)
	code := ssca.Load(rec, "./testdata/report/...")

	// Act
	code.Packages().Must().NotCall("time.Now").NotImport("os").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		`ssca: testdata/report/a/a.go:4:2: imports "os", which is forbidden [NotImport]`,
		"ssca: testdata/report/a/a.go:9:30: uses time.Now [NotCall]",
		`ssca: testdata/report/a/b.go:3:8: imports "os", which is forbidden [NotImport]`,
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
