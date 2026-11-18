package ssca_test

import (
	"testing"

	"10kpm/ssca"
)

// The selector tests run on one fixture module, testdata/select, and list what a selector kept by
// a condition that every unit breaks: HaveNameMatching("^$") for packages, files, functions and
// types, HaveAAAMarkers for tests, which carry no marker.

const selectFixture = "./testdata/select"

func Test_j04ktwde_HaveImportPathKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange: select/app/... matches no package; select/appcore only shares its text.
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().That().HaveImportPath("select/core", "select/web/...", "select/app/...").Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_vh0kpec3_HaveEachImportPathFailsOnAPatternThatMatchesNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		rule func(ssca.Code) ssca.PackageRule
		want []string
	}{
		{"every pattern matched", func(c ssca.Code) ssca.PackageRule {
			return c.Packages().That().HaveEachImportPath("select/core", "select/web/...").Must().HaveNameMatching("^$")
		}, []string{
			"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/select/web/api/api.go:1:1: package api: name does not match ^$ [HaveNameMatching]",
			"ssca: testdata/select/web/web.go:1:1: package web: name does not match ^$ [HaveNameMatching]",
		}},
		{"two patterns matched nothing", func(c ssca.Code) ssca.PackageRule {
			return c.Packages().That().HaveEachImportPath("select/core", "select/app/...", "select/gone").AllowEmpty().Must().
				HaveNameMatching("^$")
		}, []string{
			`ssca: Packages().That().HaveEachImportPath("select/core", "select/app/...", "select/gone").AllowEmpty().Must().HaveNameMatching("^$"): HaveEachImportPath("select/core", "select/app/...", "select/gone"): pattern "select/app/..." matches no package, and a rule that names what it does not find proves less than it says`,
			`ssca: Packages().That().HaveEachImportPath("select/core", "select/app/...", "select/gone").AllowEmpty().Must().HaveNameMatching("^$"): HaveEachImportPath("select/core", "select/app/...", "select/gone"): pattern "select/gone" matches no package, and a rule that names what it does not find proves less than it says`,
		}},
		{"a pattern the selection before left out", func(c ssca.Code) ssca.PackageRule {
			return c.Packages().That().HaveNameSuffix("core").HaveEachImportPath("select/core", "select/web/...").Must().
				HaveNameMatching("^$")
		}, []string{
			`ssca: Packages().That().HaveNameSuffix("core").HaveEachImportPath("select/core", "select/web/...").Must().HaveNameMatching("^$"): HaveEachImportPath("select/core", "select/web/..."): pattern "select/web/..." matches no package, and a rule that names what it does not find proves less than it says`,
		}},
		{"nothing matched at all", func(c ssca.Code) ssca.PackageRule {
			return c.Packages().That().HaveEachImportPath("select/gone").Must().HaveNameMatching("^$")
		}, []string{
			`ssca: Packages().That().HaveEachImportPath("select/gone").Must().HaveNameMatching("^$"): HaveEachImportPath("select/gone"): pattern "select/gone" matches no package, and a rule that names what it does not find proves less than it says`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(selectFixture))

			// Act
			tc.rule(code).Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_rkdk9t5m_HaveNameSuffixKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Packages().That().HaveNameSuffix("core").Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:1:1: package appcore: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:1:1: package core: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_fs5d3pyq_FilesInPackageKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Files().That().InPackage("select/web/...").Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/web/api/api.go:1:1: file api.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:1:1: file web.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web_test.go:1:1: file web_test.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_yea6vkyz_FuncsInPackageKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Funcs().That().InPackage("select/core").Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/core/core.go:4:6: function Run: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:6:6: function helper: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:12:15: method Engine.Start: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:14:18: method Engine.stop: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:19:14: method state.Next: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_pwfjk6nr_TypesInPackageKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Types().That().InPackage("select/web").Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/web/web.go:7:6: type Page: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_s2sn3p12_TestsInPackageKeepsMatchingPackages(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Tests().That().InPackage("select/web").Must().HaveAAAMarkers().Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/web/web_test.go:5:6: test TestWeb: no // Act marker [HaveAAAMarkers]",
		"ssca: testdata/select/web/web_test.go:5:6: test TestWeb: no // Arrange marker [HaveAAAMarkers]",
		"ssca: testdata/select/web/web_test.go:5:6: test TestWeb: no // Assert marker [HaveAAAMarkers]",
	})
}

func Test_fhwqv1tx_FuncsAreExportedKeepsExportedFuncs(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Funcs().That().AreExported().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:4:6: function Serve: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:4:6: function Run: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:12:15: method Engine.Start: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:4:6: function Get: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:4:6: function Handle: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_ppzt0ra1_FuncsAreExportedReadsAliasReceivers(t *testing.T) {
	t.Parallel()
	// Arrange: Close is declared on alias, an unexported alias of the exported T, and Peek on Shown,
	// an exported alias of the unexported hidden, and Show on Shown in parentheses; hide is declared on
	// hidden itself.
	rec := record(t)
	dir := writeModule(t, map[string]string{
		"go.mod": "module aliasrecv\n\ngo 1.27\n",
		"a.go": "package aliasrecv\n\n// T is a type.\ntype T struct{}\n\ntype alias = T\n\nfunc (alias) Close() {}\n\n" +
			"type hidden struct{}\n\n// Shown shows hidden.\ntype Shown = hidden\n\nfunc (Shown) Peek() {}\n\nfunc (hidden) Hide() {}\n\n" +
			"func (s (Shown)) Show() {}\n",
	})
	code := loaded(t, ssca.Module(dir))

	// Act
	code.Funcs().That().AreExported().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrorsEndingIn(t, rec, []string{
		"/a.go:8:14: method T.Close: name does not match ^$ [HaveNameMatching]",
		"/a.go:15:14: method hidden.Peek: name does not match ^$ [HaveNameMatching]",
		"/a.go:19:18: method hidden.Show: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_ejbcx81d_TypesAreExportedKeepsExportedTypes(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Types().That().AreExported().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:7:6: type Server: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:9:6: type Engine: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:7:6: type Page: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_vh4hyzvt_AreTestsKeepsTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Files().That().AreTests().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/core/core_test.go:1:1: file core_test.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web_test.go:1:1: file web_test.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_jx49g7j8_AreNotTestsKeepsOtherFiles(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Files().That().AreNotTests().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:1:1: file appcore.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:1:1: file core.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:1:1: file api.go: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:1:1: file web.go: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_s5pty1s7_FuncsStartFromNonTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Funcs().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:4:6: function Serve: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:4:6: function Run: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:6:6: function helper: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:12:15: method Engine.Start: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:14:18: method Engine.stop: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:19:14: method state.Next: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/api/api.go:4:6: function Get: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:4:6: function Handle: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_m4gpz68b_TypesStartFromNonTestFiles(t *testing.T) {
	t.Parallel()
	// Arrange
	rec := record(t)
	code := loaded(t, ssca.Module(selectFixture))

	// Act
	code.Types().Must().HaveNameMatching("^$").Check(rec)

	// Assert
	wantErrors(t, rec, []string{
		"ssca: testdata/select/appcore/appcore.go:7:6: type Server: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:9:6: type Engine: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/core/core.go:16:6: type state: name does not match ^$ [HaveNameMatching]",
		"ssca: testdata/select/web/web.go:7:6: type Page: name does not match ^$ [HaveNameMatching]",
	})
}

func Test_jhrpvy60_StdSelectsNoLoadedPackage(t *testing.T) {
	t.Parallel()
	// The loaded packages are the module's own, so std, the standard library, matches none of them.
	code := loaded(t, ssca.Module(selectFixture))
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"HaveImportPath", code.Packages().That().HaveImportPath("std").Must().HaveNameMatching("^$"), []string{
			`ssca: Packages().That().HaveImportPath("std").Must().HaveNameMatching("^$"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
		}},
		{"InPackage", code.Files().That().InPackage("std").Must().HaveNameMatching("^$"), []string{
			`ssca: Files().That().InPackage("std").Must().HaveNameMatching("^$"): the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it`,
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
