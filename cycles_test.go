package ssca_test

import (
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// The sibling cycles run on testdata/areas/cycles, whose areas a, b and c each hold two packages:
// a's x uses b's x and a's y, b's x uses c's x, b's y uses a's y and c's y uses a's x, so that a
// and b use each other, and a, b and c form a cycle. Every rule holds the area cycles, the parent
// of the others, so that each package lies in an area: what lies in it alone is no sibling.

// all is the surface all, holding the packages of pkgs, for every area.
func all(pkgs ssca.Packages) ssca.AreaSurface { return ssca.Surface("all", pkgs).Public() }

// root is the area cycles, holding every package of cycles.
func root(code ssca.Code) ssca.Area { return code.Area("cycles", code.Packages().Inside("cycles")) }

// siblings declares the areas of cycles that names lists, each with the surface all, holding its
// packages, for every area; with nested, an area ax, holding a's x, nested in a; and the root.
func siblings(code ssca.Code, nested bool, names ...string) (ssca.Areas, map[string]ssca.Area) {
	areas := map[string]ssca.Area{}
	var listed []ssca.Area
	for _, name := range names {
		a := code.Area(name, code.Packages().Inside("cycles/"+name), all(code.Packages().Inside("cycles/"+name)))
		areas[name] = a
		listed = append(listed, a)
	}
	if nested {
		ax := code.Area("ax", code.Packages().At("cycles/a/x"), all(code.Packages().At("cycles/a/x")))
		areas["ax"] = ax
		listed = append(listed, ax)
	}
	return code.Areas(append(listed, root(code))...), areas
}

// In testdata/areas/cycles.
const (
	cycleAB = "a uses b at testdata/areas/cycles/a/x/x.go:10:26"
	cycleBA = "b uses a at testdata/areas/cycles/b/y/y.go:7:26"
	cycleBC = "b uses c at testdata/areas/cycles/b/x/x.go:7:26"
	cycleCA = "c uses a at testdata/areas/cycles/c/y/y.go:7:26"
)

func Test_agjd3e935t_SiblingAreasFormNoCycle(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/cycles"))
	cases := []areaCase{
		{"two siblings", func(code ssca.Code) ssca.Areas { r, _ := siblings(code, false, "a", "b"); return r }, []string{
			"ssca: Areas(a, b, cycles): areas a and b form a cycle: " + cycleAB + "; " + cycleBA + " [Areas]",
		}},
		{"three siblings", func(code ssca.Code) ssca.Areas { r, _ := siblings(code, false, "a", "b", "c"); return r }, []string{
			"ssca: Areas(a, b, c, cycles): areas a, b and c form a cycle: " + cycleAB + "; " + cycleBA + "; " + cycleBC + "; " + cycleCA + " [Areas]",
		}},
		{"a grant not used", func(code ssca.Code) ssca.Areas {
			a := code.Area("a", code.Packages().Inside("cycles/a"), all(code.Packages().Inside("cycles/a")))
			b := code.Area("b", code.Packages().Inside("cycles/b"), ssca.Surface("all", code.Packages().Inside("cycles/b")).For("b"))
			return code.Areas(a, b, root(code))
		}, []string{
			"ssca: testdata/areas/cycles/a/x/x.go:10:26: area a uses cycles/b/x.X, which area b offers in surface all for b [Areas]",
		}},
		{"a nested area and its parent", func(code ssca.Code) ssca.Areas { r, _ := siblings(code, true, "a"); return r }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: every surface public, but where a case says otherwise.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

// allowing declares the areas names lists as siblings does, ax with nested, and allows the cycle
// of the pair.
func allowing(nested bool, names []string, pair [2]string, reason string) func(code ssca.Code) ssca.Areas {
	return func(code ssca.Code) ssca.Areas {
		r, areas := siblings(code, nested, names...)
		return r.AllowCycle(areas[pair[0]], areas[pair[1]], reason)
	}
}

func Test_g5rhbtr35x_AllowCycleAllowsACycleAndIsStaleWithoutOne(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/cycles"))
	cases := []areaCase{
		{"two siblings", allowing(true, []string{"a", "b"}, [2]string{"a", "b"}, "decision x"), nil},
		{"three siblings", allowing(true, []string{"a", "b", "c"}, [2]string{"b", "a"}, "decision x"), nil},
		{"stale", allowing(false, []string{"b", "c"}, [2]string{"b", "c"}, "decision x"), []string{
			`ssca: Areas(b, c, cycles).AllowCycle(b, c, "decision x"): AllowCycle(b, c, "decision x"): areas b and c form no cycle, and an opt-out that allows nothing is stale [Areas]`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: b uses c, and c uses a alone.
			rec := record(t)
			rule := tc.declare(code)

			// Act
			rule.Check(rec)

			// Assert
			wantErrors(t, rec, tc.want)
		})
	}
}

func Test_jbf45m34q5_AllowCycleChecksItsArguments(t *testing.T) {
	t.Parallel()
	code := loaded(t, ssca.Module("./testdata/areas/cycles"))
	const prefix = `ssca: Areas(a, b, ax, cycles)`
	cases := []areaCase{
		{"the zero Area", func(code ssca.Code) ssca.Areas {
			r, areas := siblings(code, true, "a", "b")
			return r.AllowCycle(areas["a"], ssca.Area{}, "decision x")
		}, []string{prefix + `.AllowCycle(a, <zero Area>, "decision x"): AllowCycle(a, <zero Area>, "decision x"): names the zero Area, which Code.Area did not declare`}},
		{"an area of no rule", func(code ssca.Code) ssca.Areas {
			r, areas := siblings(code, true, "a", "b")
			return r.AllowCycle(areas["a"], code.Area("c", code.Packages().Inside("cycles/c")), "decision x")
		}, []string{prefix + `.AllowCycle(a, c, "decision x"): AllowCycle(a, c, "decision x"): names an area that is no area of the rule`}},
		{"one area twice", allowing(true, []string{"a", "b"}, [2]string{"a", "a"}, "decision x"), []string{
			prefix + `.AllowCycle(a, a, "decision x"): AllowCycle(a, a, "decision x"): names one area twice, and a cycle is between two`,
		}},
		{"no reason", allowing(true, []string{"a", "b"}, [2]string{"a", "b"}, " "), []string{
			prefix + `.AllowCycle(a, b, " "): AllowCycle(a, b, " "): no reason, and an opt-out names the decision that allows it`,
		}},
		{"no siblings", allowing(true, []string{"a", "b"}, [2]string{"ax", "b"}, "decision x"), []string{
			prefix + `.AllowCycle(ax, b, "decision x"): AllowCycle(ax, b, "decision x"): areas ax and b are no siblings, and a cycle is judged between siblings`,
		}},
		{"a pair twice", func(code ssca.Code) ssca.Areas {
			r, areas := siblings(code, true, "a", "b")
			return r.AllowCycle(areas["a"], areas["b"], "decision x").AllowCycle(areas["b"], areas["a"], "decision y")
		}, []string{
			prefix + `.AllowCycle(a, b, "decision x").AllowCycle(b, a, "decision y"): AllowCycle(b, a, "decision y"): allows a pair already allowed`,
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
