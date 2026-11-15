package ssca

import (
	"cmp"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
)

// testName is a test's name with its ID: Test_{id}_{Slug} or Fuzz_{id}_{Slug}, the ID eight
// characters of 0123456789abcdefghjkmnpqrstvwxyz starting with a letter (rules/requirements.md),
// the slug MixedCaps.
var testName = regexp.MustCompile(`^(Test|Fuzz)_([a-hjkmnp-tv-z][0-9a-hjkmnp-tv-z]{7})_[A-Z][A-Za-z0-9]*$`)

// marker is a phase marker comment: // Arrange, // Act or // Assert, optionally followed by a note.
var marker = regexp.MustCompile(`^//\s*(Arrange|Act|Assert)\b`)

// testID returns the ID in a test's name, if the name carries one.
func testID(u testUnit) (string, bool) {
	m := testName.FindStringSubmatch(u.decl.Name.Name)
	if m == nil || (m[1] == "Fuzz") != u.fuzz {
		return "", false
	}
	return m[2], true
}

func (u testUnit) prefix() string {
	if u.fuzz {
		return "Fuzz"
	}
	return "Test"
}

func (u testUnit) label() string { return "test " + u.decl.Name.Name }

func idFindings(units []testUnit) []finding {
	var found []finding
	for _, u := range units {
		if _, ok := testID(u); !ok {
			found = append(found, finding{u.decl.Name.Pos(), u.label() + ": name is not " + u.prefix() + "_{id}_{Slug}"})
		}
	}
	return found
}

// phases returns the markers in the order a test holds them.
func phases() []string { return []string{"Arrange", "Act", "Assert"} }

// aaaFindings judges the markers of each test (GO-32): a test without a case literal holds each
// phase once and in order in its body; a test with case literals holds every marker inside them,
// each outermost literal each phase once and in order.
func aaaFindings(units []testUnit) []finding {
	var found []finding
	for _, u := range units {
		found = append(found, aaaOf(u)...)
	}
	return found
}

// mark is one phase marker of a test: its phase and where it is.
type mark struct {
	phase string
	pos   token.Pos
}

// caseLiteral is a function literal a test passes to t.Run or f.Fuzz, with the call's name.
type caseLiteral struct {
	lit *ast.FuncLit
	via string
}

// holds reports whether pos lies inside the literal's body.
func (c caseLiteral) holds(pos token.Pos) bool {
	return pos > c.lit.Body.Lbrace && pos < c.lit.Body.Rbrace
}

func aaaOf(u testUnit) []finding {
	marks := marksOf(u)
	cases := caseLiterals(u)
	if len(cases) == 0 {
		return judgePhases(u, marks, u.decl.Name.Pos(), "")
	}
	var outside []finding
	for _, m := range marks {
		if !slices.ContainsFunc(cases, func(c caseLiteral) bool { return c.holds(m.pos) }) {
			outside = append(outside, finding{m.pos, u.label() + ": // " + m.phase + " outside the " + cases[0].via + " literal"})
		}
	}
	if len(outside) > 0 {
		return outside
	}
	var found []finding
	for _, c := range cases {
		inside := slices.DeleteFunc(slices.Clone(marks), func(m mark) bool { return !c.holds(m.pos) })
		found = append(found, judgePhases(u, inside, c.lit.Pos(), " in the "+c.via+" literal")...)
	}
	return found
}

// marksOf returns the markers in a test's body, in source order.
func marksOf(u testUnit) []mark {
	body := u.decl.Body
	var marks []mark
	for _, group := range u.file.Syntax().Comments {
		for _, comment := range group.List {
			if comment.Pos() < body.Lbrace || comment.Pos() > body.Rbrace {
				continue
			}
			if m := marker.FindStringSubmatch(comment.Text); m != nil {
				marks = append(marks, mark{phase: m[1], pos: comment.Pos()})
			}
		}
	}
	return marks
}

// judgePhases judges the markers of one body: each phase once, then in order. A missing phase is
// reported at missingAt, its message ending in where.
func judgePhases(u testUnit, marks []mark, missingAt token.Pos, where string) []finding {
	at := map[string][]token.Pos{}
	for _, m := range marks {
		at[m.phase] = append(at[m.phase], m.pos)
	}
	var found []finding
	order := phases()
	for _, phase := range order {
		switch len(at[phase]) {
		case 0:
			found = append(found, finding{missingAt, u.label() + ": no // " + phase + " marker" + where})
		case 1:
		default:
			found = append(found, finding{at[phase][1], u.label() + ": // " + phase + " more than once"})
		}
	}
	if len(found) > 0 {
		return found
	}
	for i := range len(order) - 1 {
		earlier, later := order[i], order[i+1]
		if at[earlier][0] > at[later][0] {
			found = append(found, finding{at[earlier][0], u.label() + ": // " + earlier + " after // " + later})
		}
	}
	return found
}

// caseLiterals finds the outermost function literals the test passes to t.Run (on a *testing.T) or
// f.Fuzz (on a *testing.F), in source order; a literal inside one of them belongs to it.
func caseLiterals(u testUnit) []caseLiteral {
	var cases []caseLiteral
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		callExpr, ok := node.(*ast.CallExpr)
		if !ok || len(callExpr.Args) == 0 {
			return true
		}
		sel, ok := callExpr.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		arg, ok := callExpr.Args[len(callExpr.Args)-1].(*ast.FuncLit)
		if !ok {
			return true
		}
		recv := u.file.Info().TypeOf(sel.X)
		switch {
		case sel.Sel.Name == "Run" && recv != nil && isTestingPointer(recv, "T"):
			cases = append(cases, caseLiteral{lit: arg, via: "t.Run"})
		case sel.Sel.Name == "Fuzz" && recv != nil && isTestingPointer(recv, "F"):
			cases = append(cases, caseLiteral{lit: arg, via: "f.Fuzz"})
		default:
			return true
		}
		return false
	})
	return cases
}

// uniqueFindings reports every test whose ID an earlier test carries, earlier by position.
func uniqueFindings(c chain[testUnit]) func(units []testUnit) []finding {
	return func(units []testUnit) []finding {
		fset := c.module.Fset()
		ordered := slices.Clone(units)
		slices.SortStableFunc(ordered, func(a, b testUnit) int {
			pa, pb := fset.Position(a.decl.Name.Pos()), fset.Position(b.decl.Name.Pos())
			return cmp.Or(cmp.Compare(pa.Filename, pb.Filename), cmp.Compare(pa.Offset, pb.Offset))
		})
		first := map[string]testUnit{}
		var found []finding
		for _, u := range ordered {
			id, ok := testID(u)
			if !ok {
				continue
			}
			if earlier, seen := first[id]; seen {
				found = append(found, finding{u.decl.Name.Pos(), u.label() + ": ID " + id + " already carried by " +
					earlier.decl.Name.Name + " at " + c.position(earlier.decl.Name.Pos())})
				continue
			}
			first[id] = u
		}
		return found
	}
}
