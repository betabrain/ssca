package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// Closedness, ImplementedBy and internal/ run on testdata/areas: closed, whose area api offers
// functions and types that reach a hidden type, a type of the public surface levels, one of the
// surface options and two off every surface; inner, whose port lies under inner/x/internal; and
// shop, whose persistence implements the domain's repository through its pointer.

// closedAPI declares api's surfaces funcs, for user or, when wide, for user and admin; options,
// for user; and levels, for every package.
func closedAPI(code ssca.Code, wide bool) ssca.Areas {
	pkg := code.Packages().At("closed/api")
	funcs := ssca.Surface("funcs", pkg.Funcs().NameMatches("^(New|Run|Each)$"))
	if wide {
		funcs = funcs.For("user", "admin")
	} else {
		funcs = funcs.For("user")
	}
	api := code.Area("api", code.Packages().At("closed/api"), funcs,
		ssca.Surface("options", pkg.Types().NameStartsWith("Options")).For("user"),
		ssca.Surface("levels", pkg.Types().NameStartsWith("Level")).Public())
	user := code.Area("user", code.Packages().At("closed/user"))
	admin := code.Area("admin", code.Packages().At("closed/admin"))
	return code.Areas(api, user, admin)
}

// In testdata/areas/closed.
const (
	closedNew     = "ssca: testdata/areas/closed/api/api.go:6:6: surface funcs of area api is not closed: closed/api.New reaches closed/api.impl, which no surface open to its users holds [Areas]"
	closedOptions = "ssca: testdata/areas/closed/api/api.go:17:2: surface options of area api is not closed: closed/api.Options.Limits reaches closed/api.Limit, which no surface open to its users holds [Areas]"
	closedRun     = "ssca: testdata/areas/closed/api/api.go:31:6: surface funcs of area api is not closed: closed/api.Run reaches closed/api.Options, which no surface open to its users holds [Areas]"
	closedEach    = "ssca: testdata/areas/closed/api/api.go:34:6: surface funcs of area api is not closed: closed/api.Each reaches closed/api.Constraint, which no surface open to its users holds [Areas]"
)

func Test_a74fx1gxrm_SurfacesAreClosed(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/closed"))
	cases := []areaCase{
		{"funcs for user", func(code ssca.Code) ssca.Areas { return closedAPI(code, false) }, []string{closedNew, closedOptions, closedEach}},
		{"funcs for user and admin", func(code ssca.Code) ssca.Areas { return closedAPI(code, true) }, []string{closedNew, closedOptions, closedRun, closedEach}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: Options' hidden field is no part of the surface, and Level is public.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// port declares shop with the domain's surface port, its repository's interfaces, for
// persistence and cmd, implemented by the area named by.
func port(by string) func(code ssca.Code) ssca.Areas {
	return func(code ssca.Code) ssca.Areas { return shopWith(code, by) }
}

func Test_z81epxc2tt_ImplementedByRequiresAnImplementation(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(shopGood))
	cases := []areaCase{
		{"by persistence", port("persistence"), nil},
		{"by http", port("http"), []string{
			"ssca: testdata/areas/shop/good/domain/repo/repo.go:11:6: interface shop/domain/repo.Repository of surface port of area domain: no type of area http implements it [ImplementedBy]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: persistence's Store saves through its pointer, and http's Handler does not save.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_nbjartby1s_ImplementedByChecksItsArguments(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(shopGood))
	const prefix = "ssca: Areas(domain, persistence, http, cmd): "
	cases := []areaCase{
		{"a struct type", func(code ssca.Code) ssca.Areas {
			return shopWith(code, "persistence",
				ssca.Surface("records", code.Packages().At("shop/domain/repo")).For("persistence").ImplementedBy("persistence"))
		}, []string{prefix + "surface records of area domain: ImplementedBy(...): the surface holds shop/domain/repo.Record, which is no interface, and an area implements a surface of interfaces"}},
		{"an unknown name", port("htpp"), []string{
			prefix + "surface port of area domain: ImplementedBy(...) names htpp, and no area given to the rule is named htpp",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// inner declares the area port, holding inner/x/internal, with its surface port granted by grant;
// x, holding inner/x and what lies below; and y.
func inner(code ssca.Code, grant func(s ssca.AreaSurface) ssca.AreaSurface) ssca.Areas {
	portArea := code.Area("port", code.Packages().Inside("inner/x/internal"),
		grant(ssca.Surface("port", code.Packages().At("inner/x/internal/port"))))
	x := code.Area("x", code.Packages().Inside("inner/x"))
	y := code.Area("y", code.Packages().At("inner/y"))
	return code.Areas(portArea, x, y)
}

func Test_zfg4ppfzfk_ASurfaceUnderInternalIsImportableByItsUsers(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/inner"))
	const refused = "ssca: Areas(port, x, y): surface port of area port: package inner/x/internal/port lies under inner/x/internal, " +
		"which inner/y, a package of its users, cannot import"
	cases := []areaCase{
		{"for x", func(code ssca.Code) ssca.Areas {
			return inner(code, func(s ssca.AreaSurface) ssca.AreaSurface { return s.For("x") })
		}, nil},
		{"for y", func(code ssca.Code) ssca.Areas {
			return inner(code, func(s ssca.AreaSurface) ssca.AreaSurface { return s.For("y") })
		}, []string{refused}},
		{"public", func(code ssca.Code) ssca.Areas {
			return inner(code, ssca.AreaSurface.Public)
		}, []string{refused}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: x lies above inner/x/internal, y outside it.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
