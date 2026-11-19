package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The reverse import conditions run on testdata/conditions/importedby: its package domain is
// imported, in bad, by app, by http, by tool and by domain/rules; in good by app alone. On both
// sides an in-package test file of http and an external test file of domain import it.

func Test_xp00fex5pz_NotBeImportedByReportsTheArgumentsImports(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/importedby/bad", []string{
			`ssca: testdata/conditions/importedby/bad/http/http.go:3:8: imports "importedby/domain", which is forbidden [NotBeImportedBy]`,
		}},
		{"good", "./testdata/conditions/importedby/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: http's test file is no importer.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().At("importedby/domain").Must().NotBeImportedBy(code.Packages().Inside("importedby/http")).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_jvtfph17h6_OnlyBeImportedByReportsEveryOtherImporter(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/importedby/bad", []string{
			`ssca: testdata/conditions/importedby/bad/domain/rules/rules.go:3:8: imports "importedby/domain", which is not allowed [OnlyBeImportedBy]`,
			`ssca: testdata/conditions/importedby/bad/http/http.go:3:8: imports "importedby/domain", which is not allowed [OnlyBeImportedBy]`,
			`ssca: testdata/conditions/importedby/bad/tool/tool.go:3:8: imports "importedby/domain", which is not allowed [OnlyBeImportedBy]`,
		}},
		{"good", "./testdata/conditions/importedby/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: domain/rules lies in the selection, and is an importer like any other; the
			// test files of http and domain are none.
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Packages().Inside("importedby/domain").Must().OnlyBeImportedBy(code.Packages().At("importedby/app")).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_yjkya2gxkd_ImportersMustBeASelectionOfTheLoadThatHoldsAPackage(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/conditions/importedby/good"))
	other := loaded(t, ssca.Module(selectFixture))
	domain := code.Packages().At("importedby/domain")
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"another load", domain.Must().NotBeImportedBy(other.Packages().At("select/core")), []string{
			`ssca: Packages().At("importedby/domain").Must().NotBeImportedBy(Packages().At("select/core")): NotBeImportedBy(Packages().At("select/core")): ` +
				`Packages().At("importedby/domain") and Packages().At("select/core") come from two loads, and NotBeImportedBy judges the importers of one load`,
		}},
		{"no package", domain.Must().OnlyBeImportedBy(code.Packages().NameStartsWith("zz")), []string{
			`ssca: Packages().At("importedby/domain").Must().OnlyBeImportedBy(Packages().NameStartsWith("zz")): OnlyBeImportedBy(Packages().NameStartsWith("zz")): ` +
				`Packages().NameStartsWith("zz") holds no package, and a rule over no importer proves nothing`,
		}},
		{"AllowEmpty", domain.Must().NotBeImportedBy(code.Packages().At("importedby/http").AllowEmpty()), []string{
			`ssca: Packages().At("importedby/domain").Must().NotBeImportedBy(Packages().At("importedby/http").AllowEmpty()): NotBeImportedBy(Packages().At("importedby/http").AllowEmpty()): ` +
				`AllowEmpty(): written on the argument of NotBeImportedBy, and only the selection Must() ends may be allowed to be empty`,
		}},
		{"an invalid argument inside", domain.Must().NotBeImportedBy(code.Packages().At("")), []string{
			`ssca: Packages().At("importedby/domain").Must().NotBeImportedBy(Packages().At("")): At(""): invalid path ""`,
		}},
		{"an unmatched path inside", domain.Must().OnlyBeImportedBy(code.Packages().At("importedby/gone")), []string{
			unmatched(`Packages().At("importedby/domain").Must().OnlyBeImportedBy(Packages().At("importedby/gone"))`, `At("importedby/gone")`, "importedby/gone"),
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
