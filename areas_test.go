package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The area rule runs on the modules under testdata/areas. testdata/areas/shop is ports and
// adapters: the area domain holds the use cases (shop/domain), the port its adapters implement
// (shop/domain/repo) and its rules (shop/domain/rules); persistence implements the port, http
// drives the use cases, and cmd wires them. Its bad side has http read the port, persistence ask
// the rules and the domain reach into persistence. testdata/areas/refs has the area user reach
// lib in every way a reference takes, testdata/areas/nested an area trace nested in core,
// testdata/areas/builds a reference in a file of each of two targets, and testdata/areas/shop/rest
// a package report beside the domain, with directories the load skips.

// areaCase is a rule over areas, declared on a loaded module, and the reports it must make.
type areaCase struct {
	name    string
	declare func(code ssca.Code) ssca.Areas
	want    []string
}

// shop declares shop's areas as ports and adapters: http may use the domain's use cases alone,
// persistence its repository and the port it implements, and cmd, which wires them, the use
// cases, their constructors, the repository, the port and the adapters.
func shop(code ssca.Code) ssca.Areas { return shopWith(code, "persistence") }

// shopWith declares shop's areas as shop does, the domain's port implemented by the area named
// implementer, and the domain with the surfaces extra besides.
func shopWith(code ssca.Code, implementer string, extra ...ssca.AreaSurface) ssca.Areas {
	domainPkg, repoPkg := code.Packages().At("shop/domain"), code.Packages().At("shop/domain/repo")
	surfaces := []ssca.AreaSurface{
		ssca.Surface("usecases", domainPkg.Types().Exported()).For("http", "cmd"),
		ssca.Surface("wiring", domainPkg.Funcs().NameStartsWith("New")).For("cmd"),
		ssca.Surface("repository", repoPkg).For("persistence", "cmd"),
		ssca.Surface("port", repoPkg.Types().Interfaces()).For("persistence", "cmd").ImplementedBy(implementer),
	}
	domain := code.Area("domain", code.Packages().Inside("shop/domain"), append(surfaces, extra...)...)
	persistence := code.Area("persistence", code.Packages().At("shop/persistence"),
		ssca.Surface("store", code.Packages().At("shop/persistence")).For("cmd"))
	http := code.Area("http", code.Packages().At("shop/http"),
		ssca.Surface("handlers", code.Packages().At("shop/http")).For("cmd"))
	cmd := code.Area("cmd", code.Packages().Inside("shop/cmd"))
	return code.Areas(domain, persistence, http, cmd)
}

func Test_er5mk1eas8_AreasRefuseReferencesOffTheSurfacesOpenToTheReferrer(t *testing.T) {
	t.Parallel()
	cases := []fixtureCase{
		{"bad", "./testdata/areas/shop/bad", []string{
			"ssca: testdata/areas/shop/bad/domain/fresh.go:6:27: area domain uses shop/persistence.Store, which area persistence offers in surface store for cmd [Areas]",
			"ssca: testdata/areas/shop/bad/domain/fresh.go:6:54: area domain uses shop/persistence.NewStore, which area persistence offers in surface store for cmd [Areas]",
			"ssca: testdata/areas/shop/bad/http/http.go:21:44: area http uses shop/domain/repo.MaxRecords, which area domain offers in surface repository for persistence and cmd [Areas]",
			"ssca: testdata/areas/shop/bad/persistence/check.go:6:45: area persistence uses shop/domain/rules.Valid, which no surface of area domain holds [Areas]",
		}},
		{"good", "./testdata/areas/shop/good", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: the domain uses its rules and its port freely, the adapters and cmd the
			// surfaces granted to them; http's test file is held to http's grants. Every package
			// lies in an area.
			rec := record(t)
			rule := shop(loaded(t, ssca.Module(tc.module)))

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// refs declares lib's surfaces: api, holding Config with its own fields and Open, for user;
// maintenance, holding Open alone, for ops when withMaintenance; and effects, holding the package
// lib/side, for user.
func refs(code ssca.Code, withMaintenance bool) ssca.Areas {
	pkg := code.Packages().At("refs/lib")
	surfaces := []ssca.AreaSurface{
		ssca.Surface("api", pkg.Types().NameStartsWith("Config"), pkg.Funcs().NameStartsWith("Open")).For("user"),
		ssca.Surface("effects", code.Packages().At("refs/lib/side")).For("user"),
	}
	if withMaintenance {
		surfaces = append(surfaces, ssca.Surface("maintenance", pkg.Funcs().NameStartsWith("Open")).For("ops"))
	}
	lib := code.Area("lib", code.Packages().Inside("refs/lib"), surfaces...)
	user := code.Area("user", code.Packages().At("refs/user"))
	ops := code.Area("ops", code.Packages().At("refs/ops"))
	return code.Areas(lib, user, ops)
}

// In testdata/areas/refs.
const (
	refsOpsConfig = "ssca: testdata/areas/refs/ops/ops.go:8:12: area ops uses refs/lib.Config, which area lib offers in surface api for user [Areas]"
	refsOpsOpen   = "ssca: testdata/areas/refs/ops/ops.go:8:25: area ops uses refs/lib.Open, which area lib offers in surface api for user [Areas]"
	refsOpsPort   = "ssca: testdata/areas/refs/ops/ops.go:9:11: area ops uses refs/lib.Config.Port, which area lib offers in surface api for user [Areas]"
	// maintenance offers Open to ops, which cannot name the Config it returns.
	refsMaintenance = "ssca: testdata/areas/refs/lib/lib.go:20:6: surface maintenance of area lib is not closed: refs/lib.Open reaches refs/lib.Config, which no surface open to its users holds [Areas]"
)

// refsUser are the reports of user's references past api and effects, in testdata/areas/refs.
func refsUser() []string {
	return []string{
		`ssca: testdata/areas/refs/user/user.go:5:2: area user imports "refs/lib/quiet" for its side effects, and no surface of area lib holds the package [Areas]`,
		"ssca: testdata/areas/refs/user/user.go:21:16: area user uses refs/lib.Secret, which no surface of area lib holds [Areas]",
		"ssca: testdata/areas/refs/user/user.go:22:10: area user uses refs/lib.Secret, which no surface of area lib holds [Areas]",
		"ssca: testdata/areas/refs/user/user.go:23:21: area user uses refs/lib.Secret, which no surface of area lib holds [Areas]",
		"ssca: testdata/areas/refs/user/user.go:24:12: area user uses refs/lib.meta.Name, which no surface of area lib holds [Areas]",
		"ssca: testdata/areas/refs/user/user.go:26:16: area user uses (refs/lib.meta).Describe, which no surface of area lib holds [Areas]",
		"ssca: testdata/areas/refs/user/user_test.go:14:13: area user uses refs/lib.Hidden, which no surface of area lib holds [Areas]",
	}
}

func Test_x5tm5t8s87_EveryKindOfReferenceIsHeldToTheSurfaces(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/refs"))
	cases := []areaCase{
		{"refs", func(code ssca.Code) ssca.Areas { return refs(code, true) }, append([]string{refsMaintenance, refsOpsConfig, refsOpsPort}, refsUser()...)},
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

func Test_xbgyt5h713_AReferencePassesThroughAnySurfaceOpenToIt(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/refs"))
	cases := []areaCase{
		{
			"Open in api alone", func(code ssca.Code) ssca.Areas { return refs(code, false) },
			append([]string{refsOpsConfig, refsOpsOpen, refsOpsPort}, refsUser()...),
		},
		{
			"Open in api and maintenance", func(code ssca.Code) ssca.Areas { return refs(code, true) },
			append([]string{refsMaintenance, refsOpsConfig, refsOpsPort}, refsUser()...),
		},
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

// nested declares core with trace nested in it, app, config and tool: trace's surface spans,
// holding its types and functions, for core; core's surface api, holding Run, for app; config's
// surface names, holding Name, for core.
func nested(code ssca.Code) ssca.Areas {
	tracePkg := code.Packages().At("nested/core/trace")
	core := code.Area("core", code.Packages().Inside("nested/core"),
		ssca.Surface("api", code.Packages().At("nested/core").Funcs().NameStartsWith("Run")).For("app"))
	trace := code.Area("trace", code.Packages().Inside("nested/core/trace"),
		ssca.Surface("spans", tracePkg.Types(), tracePkg.Funcs()).For("core"))
	app := code.Area("app", code.Packages().At("nested/app"))
	config := code.Area("config", code.Packages().At("nested/config"),
		ssca.Surface("names", ssca.SurfaceNames("nested/config.Name")).For("core"))
	tool := code.Area("tool", code.Packages().At("nested/tool"))
	return code.Areas(core, trace, app, config, tool)
}

// In testdata/areas/nested.
const (
	nestedToolName   = "ssca: testdata/areas/nested/tool/tool.go:7:36: area tool uses nested/config.Name, which area config offers in surface names for core [Areas]"
	nestedToolSecret = "ssca: testdata/areas/nested/tool/tool.go:10:35: area tool uses nested/config.Secret, which no surface of area config holds [Areas]"
)

func Test_mdjn5k9zfh_AReferenceNeedsASurfaceOfEveryAreaItEnters(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/nested"))
	cases := []areaCase{
		{"nested", nested, []string{
			"ssca: testdata/areas/nested/app/app.go:11:13: area app uses nested/core/trace.Start, which area trace offers in surface spans for core [Areas]",
			"ssca: testdata/areas/nested/app/app.go:11:13: area app uses nested/core/trace.Start, which no surface of area core holds [Areas]",
			"ssca: testdata/areas/nested/app/app.go:12:24: area app uses nested/core/trace.Span.Name, which area trace offers in surface spans for core [Areas]",
			"ssca: testdata/areas/nested/app/app.go:12:24: area app uses nested/core/trace.Span.Name, which no surface of area core holds [Areas]",
			"ssca: testdata/areas/nested/core/engine/engine.go:8:12: area core uses nested/core/trace.Internal, which no surface of area trace holds [Areas]",
			nestedToolName, nestedToolSecret,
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

// config declares nested's areas config, core, app and tool: config's surface names holding the
// names given, for core or, with public, for every area; core's surface all holding its
// packages, for every area.
func config(code ssca.Code, public bool, names ...string) ssca.Areas {
	surface := ssca.Surface("names", ssca.SurfaceNames(names...))
	if public {
		surface = surface.Public()
	} else {
		surface = surface.For("core")
	}
	config := code.Area("config", code.Packages().At("nested/config"), surface)
	core := code.Area("core", code.Packages().Inside("nested/core"), ssca.Surface("all", code.Packages().Inside("nested/core")).Public())
	app := code.Area("app", code.Packages().At("nested/app"))
	tool := code.Area("tool", code.Packages().At("nested/tool"))
	return code.Areas(config, core, app, tool)
}

func Test_qz9za96mn4_PublicGrantsASurfaceToEveryArea(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/nested"))
	cases := []areaCase{
		{
			"for core", func(code ssca.Code) ssca.Areas { return config(code, false, "nested/config.Name") },
			[]string{nestedToolName, nestedToolSecret},
		},
		{
			"public", func(code ssca.Code) ssca.Areas { return config(code, true, "nested/config.Name") },
			[]string{nestedToolSecret},
		},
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

func Test_exw5w148z3_SurfaceNamesHoldsTheNamedVarsAndConsts(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/nested"))
	cases := []areaCase{
		{
			"Name", func(code ssca.Code) ssca.Areas { return config(code, true, "nested/config.Name") },
			[]string{nestedToolSecret},
		},
		{"Name and Secret", func(code ssca.Code) ssca.Areas {
			return config(code, true, "nested/config.Name", "nested/config.Secret")
		}, nil},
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

func Test_yj6ks13fs9_AreasJudgeEveryConfiguration(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/builds"), ssca.Build("linux/amd64"), ssca.Build("windows/amd64"))
	cases := []areaCase{
		{"two targets", func(code ssca.Code) ssca.Areas {
			lib := code.Area("lib", code.Packages().At("builds/lib"), ssca.Surface("linux", ssca.SurfaceNames("builds/lib.Linux")).Public())
			user := code.Area("user", code.Packages().At("builds/user"))
			return code.Areas(lib, user)
		}, []string{
			"ssca: testdata/areas/builds/user/user_windows.go:6:33: area user uses builds/lib.Windows, which no surface of area lib holds [Areas]",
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

// In testdata/areas/shop/good, which the invalid arguments are declared on.
const shopGood = "./testdata/areas/shop/good"

func Test_gz56vjn2x2_AreasCheckTheirArguments(t *testing.T) {
	t.Parallel()
	other := loaded(t, ssca.Module("./testdata/areas/nested"))
	http := func(code ssca.Code) ssca.Area { return code.Area("http", code.Packages().At("shop/http")) }
	code := loaded(t, ssca.Module(shopGood))
	cases := []areaCase{
		{"no area", func(code ssca.Code) ssca.Areas { return code.Areas() }, []string{
			"ssca: Areas(): no area, and a rule over no area proves nothing",
		}},
		{"the zero Area", func(code ssca.Code) ssca.Areas { return code.Areas(ssca.Area{}) }, []string{
			"ssca: Areas(<zero Area>): area 1 is the zero Area, which Code.Area did not declare",
		}},
		{"another load", func(code ssca.Code) ssca.Areas {
			return code.Areas(other.Area("app", other.Packages().At("nested/app")))
		}, []string{
			`ssca: Areas(app): area app: Packages().At("nested/app") comes from another load than the rule's`,
		}},
		{"no name", func(code ssca.Code) ssca.Areas { return code.Areas(code.Area("", code.Packages().At("shop/http"))) }, []string{
			`ssca: Areas(): an area of Packages().At("shop/http") has no name, and an area is named`,
		}},
		{"a name twice", func(code ssca.Code) ssca.Areas { return code.Areas(http(code), http(code)) }, []string{
			"ssca: Areas(http, http): two areas are named http, and an area's name is unique",
		}},
		{"AllowEmpty", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("http", code.Packages().At("shop/http").AllowEmpty()))
		}, []string{
			"ssca: Areas(http): area http: AllowEmpty(): written on the packages of an area, which must hold one",
		}},
		{"no package", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("http", code.Packages().NameStartsWith("none")))
		}, []string{
			`ssca: Areas(http): area http: Packages().NameStartsWith("none") holds no package, and an area of no package proves nothing`,
		}},
		{"an invalid selection", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("http", code.Packages().At("shop/http/...")))
		}, []string{
			`ssca: Areas(http): area http: At("shop/http/..."): "shop/http/..." is a pattern, and At takes a path: Inside("shop/http") keeps shop/http and every package below it`,
		}},
		{"an unmatched path", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("http", code.Packages().At("shop/http", "shop/gone")))
		}, []string{
			`ssca: Areas(http): area http: At("shop/http", "shop/gone"): path "shop/gone" matches no package of the selection, and a rule that names what it does not find proves less than it says`,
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

func Test_xe8bww3c1g_AreasNestAsATree(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module(shopGood))
	cases := []areaCase{
		{"the same packages", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("http", code.Packages().At("shop/http")), code.Area("web", code.Packages().Inside("shop/http")))
		}, []string{
			"ssca: Areas(http, web): areas http and web hold the same packages, and neither nests in the other",
		}},
		{"a partial overlap", func(code ssca.Code) ssca.Areas {
			return code.Areas(code.Area("a", code.Packages().At("shop/http", "shop/persistence")),
				code.Area("b", code.Packages().At("shop/persistence", "shop/domain")))
		}, []string{
			"ssca: Areas(a, b): areas a and b overlap: both hold shop/persistence, and neither holds every package of the other",
		}},
		{"a parent's surface off its child's", func(code ssca.Code) ssca.Areas {
			domain := code.Area("domain", code.Packages().Inside("shop/domain"), ssca.Surface("all", code.Packages().At("shop/domain/repo")).For("cmd"))
			repo := code.Area("repo", code.Packages().At("shop/domain/repo"), ssca.Surface("port", code.Packages().At("shop/domain/repo").Types()).For("cmd"))
			cmd := code.Area("cmd", code.Packages().Inside("shop/cmd"))
			return code.Areas(domain, repo, cmd)
		}, []string{
			"ssca: Areas(domain, repo, cmd): surface all of area domain holds shop/domain/repo.MaxRecords, which no surface of area repo, nested in it, holds",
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

// surfaceCase declares the surfaces surfaces builds on the area http of shop, with domain beside
// it.
func surfaceCase(surfaces func(code ssca.Code) []ssca.AreaSurface) func(code ssca.Code) ssca.Areas {
	return func(code ssca.Code) ssca.Areas {
		http := code.Area("http", code.Packages().At("shop/http"), surfaces(code)...)
		domain := code.Area("domain", code.Packages().Inside("shop/domain"))
		return code.Areas(http, domain)
	}
}

// one is the surface build builds, alone.
func one(build func(code ssca.Code) ssca.AreaSurface) func(code ssca.Code) []ssca.AreaSurface {
	return func(code ssca.Code) []ssca.AreaSurface { return []ssca.AreaSurface{build(code)} }
}

func Test_kt7tx2wdtg_SurfacesCheckTheirArguments(t *testing.T) {
	t.Parallel()
	other := loaded(t, ssca.Module("./testdata/areas/nested"))
	const prefix = "ssca: Areas(http, domain): "
	code := loaded(t, ssca.Module(shopGood))
	cases := []areaCase{
		{"the zero AreaSurface", surfaceCase(func(code ssca.Code) []ssca.AreaSurface {
			return []ssca.AreaSurface{ssca.Surface("api", code.Packages().At("shop/http")).For("domain"), {}}
		}), []string{prefix + "surface 2 of area http is the zero AreaSurface, which Surface did not build"}},
		{"no name", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("", code.Packages().At("shop/http")).For("domain")
		})), []string{prefix + "a surface of area http has no name, and a surface is named"}},
		{"a name twice", surfaceCase(func(code ssca.Code) []ssca.AreaSurface {
			return []ssca.AreaSurface{
				ssca.Surface("api", code.Packages().At("shop/http").Types()).For("domain"),
				ssca.Surface("api", code.Packages().At("shop/http").Funcs()).For("domain"),
			}
		}), []string{prefix + "area http has two surfaces named api, and a surface's name is unique in its area"}},
		{"no selection", surfaceCase(one(func(ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api").For("domain")
		})), []string{prefix + "surface api of area http: no selection, and a surface of nothing offers nothing"}},
		{"a nil selection", surfaceCase(one(func(ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", nil).For("domain")
		})), []string{prefix + "surface api of area http: a nil Selection"}},
		{"no grant", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http"))
		})), []string{prefix + "surface api of area http: neither For(...) nor Public(), and every surface states who may use it"}},
		{"For and Public", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http")).For("domain").Public()
		})), []string{prefix + "surface api of area http: both For(...) and Public(), and a surface is granted to some areas or to every one"}},
		{"Public twice", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http")).Public().Public()
		})), []string{prefix + "surface api of area http: Public() written twice"}},
		{"For no name", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http")).For()
		})), []string{prefix + "surface api of area http: For() names no area"}},
		{"For an unknown name", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http")).For("domain", "htpp")
		})), []string{prefix + "surface api of area http: For(...) names htpp, and no area given to the rule is named htpp"}},
		{"outside the area", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/persistence").Funcs()).For("domain")
		})), []string{
			prefix + `surface api of area http: Packages().At("shop/persistence").Funcs() holds shop/persistence.NewStore, which lies outside the area`,
			prefix + `surface api of area http: Packages().At("shop/persistence").Funcs() holds (*shop/persistence.Store).Save, which lies outside the area`,
		}},
		{"nothing", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http").Funcs().NameStartsWith("none")).For("domain")
		})), []string{prefix + `surface api of area http: Packages().At("shop/http").Funcs().NameStartsWith("none") holds nothing, and a surface of nothing offers nothing`}},
		{"AllowEmpty", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http").Funcs().AllowEmpty()).For("domain")
		})), []string{prefix + `surface api of area http: Packages().At("shop/http").Funcs().AllowEmpty(): AllowEmpty(): written on a selection of a surface, which must hold something`}},
		{"another load", surfaceCase(one(func(ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", other.Packages().At("nested/app")).For("domain")
		})), []string{prefix + `surface api of area http: Packages().At("nested/app") comes from another load than the rule's`}},
		{"an unmatched path", surfaceCase(one(func(code ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", code.Packages().At("shop/http", "shop/gone")).For("domain")
		})), []string{prefix + `surface api of area http: At("shop/http", "shop/gone"): path "shop/gone" matches no package of the selection, and a rule that names what it does not find proves less than it says`}},
		{"SurfaceNames of no name", surfaceCase(one(func(ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", ssca.SurfaceNames()).For("domain")
		})), []string{prefix + "surface api of area http: SurfaceNames(): no name"}},
		{"SurfaceNames of wrong names", surfaceCase(one(func(ssca.Code) ssca.AreaSurface {
			return ssca.Surface("api", ssca.SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None")).For("domain")
		})), []string{
			prefix + `surface api of area http: SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None"): invalid name "Handler": a var or const is named by its package's path and its name`,
			prefix + `surface api of area http: SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None"): shop/domain/repo.MaxRecords lies outside the area`,
			prefix + `surface api of area http: SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None"): shop/http.NewHandler is a function, which Funcs selects`,
			prefix + `surface api of area http: SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None"): shop/http.Handler is a type, which Types selects`,
			prefix + `surface api of area http: SurfaceNames("Handler", "shop/domain/repo.MaxRecords", "shop/http.NewHandler", "shop/http.Handler", "shop/http.None"): shop/http.None is declared by no package of the area as a var or const`,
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

// spans declares nested's areas with one surface value, spans, holding trace's types and
// functions, given to core for app and to trace for core; config's names, holding Name and
// Secret, and core's api, holding Run, are public.
func spans(code ssca.Code) ssca.Areas {
	tracePkg := code.Packages().At("nested/core/trace")
	spans := ssca.Surface("spans", tracePkg.Types(), tracePkg.Funcs())
	core := code.Area("core", code.Packages().Inside("nested/core"), spans.For("app"),
		ssca.Surface("api", code.Packages().At("nested/core").Funcs().NameStartsWith("Run")).Public())
	trace := code.Area("trace", code.Packages().Inside("nested/core/trace"), spans.For("core"))
	app := code.Area("app", code.Packages().At("nested/app"))
	config := code.Area("config", code.Packages().At("nested/config"),
		ssca.Surface("names", ssca.SurfaceNames("nested/config.Name", "nested/config.Secret")).Public())
	tool := code.Area("tool", code.Packages().At("nested/tool"))
	return code.Areas(core, trace, app, config, tool)
}

func Test_jskj69v9zf_AreasAndSurfacesAreValues(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/nested"))
	cases := []areaCase{
		{"one surface in two areas", spans, []string{
			"ssca: testdata/areas/nested/app/app.go:11:13: area app uses nested/core/trace.Start, which area trace offers in surface spans for core [Areas]",
			"ssca: testdata/areas/nested/app/app.go:12:24: area app uses nested/core/trace.Span.Name, which area trace offers in surface spans for core [Areas]",
			"ssca: testdata/areas/nested/core/engine/engine.go:8:12: area core uses nested/core/trace.Internal, which no surface of area trace holds [Areas]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: core's copy of spans is for app, trace's for core alone.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// rest declares shop's rest: the area domain, whose surface orders, holding Order, is public, and,
// with catchAll, the area rest, holding every package outside the domain.
func rest(catchAll bool) func(code ssca.Code) ssca.Areas {
	return func(code ssca.Code) ssca.Areas {
		domainPkgs := code.Packages().Inside("shop/domain")
		areas := []ssca.Area{code.Area("domain", domainPkgs,
			ssca.Surface("orders", code.Packages().At("shop/domain").Types().NameStartsWith("Order")).Public())}
		if catchAll {
			areas = append(areas, code.Area("rest", code.Packages().Except(domainPkgs)))
		}
		return code.Areas(areas...)
	}
}

func Test_q8jq7xcevj_EveryPackageLiesInAnArea(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/shop/rest"))
	cases := []areaCase{
		{"report in no area", rest(false), []string{
			"ssca: testdata/areas/shop/rest/report/report.go:2:1: package shop/report is in no area [Areas]",
		}},
		{"a catch-all area", rest(true), []string{
			"ssca: testdata/areas/shop/rest/report/report.go:7:69: area rest uses shop/domain.Hidden, which no surface of area domain holds [Areas]",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: report has an external test package; testdata, _draft and the nested
			// module tools hold no package of the module.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}
