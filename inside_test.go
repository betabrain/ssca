package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// BeInside runs on testdata/conditions/inside: a handler type and a Handle function in inside/http
// and inside/http/admin on both sides; in bad, others in inside/store and in inside/httpx, whose
// path only starts with http's.

func Test_dgfb4fa1xm_FuncsBeInsideReportsFunctionsOutsideThePaths(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/inside/bad", []string{
			`ssca: testdata/conditions/inside/bad/store/store.go:7:6: function HandleOrder: declared in inside/store, outside inside/http [BeInside]`,
		}},
		{"good", "./testdata/conditions/inside/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Funcs().NameStartsWith("Handle").Must().BeInside("inside/http").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_dgfb4fa1xm_TypesBeInsideReportsTypesOutsideThePaths(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/conditions/inside/bad", []string{
			`ssca: testdata/conditions/inside/bad/httpx/httpx.go:4:6: type XHandler: declared in inside/httpx, outside inside/http [BeInside]`,
			`ssca: testdata/conditions/inside/bad/store/store.go:4:6: type OrderHandler: declared in inside/store, outside inside/http [BeInside]`,
		}},
		{"good", "./testdata/conditions/inside/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			code := loaded(t, ssca.Module(tc.module))

			// Act
			code.Types().NameEndsWith("Handler").Must().BeInside("inside/http").Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_g3n9qpvfg2_BeInsideTheModuleHoldsEveryUnitAndAPathOfNoPackageFails(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/conditions/inside/bad"))
	const none = `" matches no package of the module, and a rule that names what it does not find proves less than it says`
	cases := []struct {
		name string
		rule checker
		want []string
	}{
		{"the module's path", code.Types().Must().BeInside("inside"), nil},
		{"functions, a path of no package", code.Funcs().Must().BeInside("inside/http", "inside/gone"), []string{
			`ssca: Funcs().Must().BeInside("inside/http", "inside/gone"): BeInside("inside/http", "inside/gone"): path "inside/gone` + none,
		}},
		{"types, a path that only starts with a package's", code.Types().Must().BeInside("inside/htt"), []string{
			`ssca: Types().Must().BeInside("inside/htt"): BeInside("inside/htt"): path "inside/htt` + none,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the root of module inside holds no package.
			rec := record(t)

			// Act
			tc.rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
