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

// aaaFindings judges the markers of each test: each phase once, in order, and Act and Assert inside
// the case literal of a table test or fuzz target.
func aaaFindings(units []testUnit) []finding {
	var found []finding
	for _, u := range units {
		found = append(found, aaaOf(u)...)
	}
	return found
}

func aaaOf(u testUnit) []finding {
	body := u.decl.Body
	at := map[string][]token.Pos{}
	for _, group := range u.file.Syntax().Comments {
		for _, comment := range group.List {
			if comment.Pos() < body.Lbrace || comment.Pos() > body.Rbrace {
				continue
			}
			if m := marker.FindStringSubmatch(comment.Text); m != nil {
				at[m[1]] = append(at[m[1]], comment.Pos())
			}
		}
	}
	var found []finding
	once := true
	order := phases()
	for _, phase := range order {
		switch len(at[phase]) {
		case 0:
			found = append(found, finding{u.decl.Name.Pos(), u.label() + ": no // " + phase + " marker"})
			once = false
		case 1:
		default:
			found = append(found, finding{at[phase][1], u.label() + ": // " + phase + " more than once"})
			once = false
		}
	}
	if !once {
		return found
	}
	for i := range len(order) - 1 {
		earlier, later := order[i], order[i+1]
		if at[earlier][0] > at[later][0] {
			found = append(found, finding{at[earlier][0], u.label() + ": // " + earlier + " after // " + later})
		}
	}
	if lit, via := caseLiteral(u); lit != nil {
		for _, phase := range []string{"Act", "Assert"} {
			if pos := at[phase][0]; pos < lit.Body.Lbrace || pos > lit.Body.Rbrace {
				found = append(found, finding{pos, u.label() + ": // " + phase + " outside the " + via + " literal"})
			}
		}
	}
	return found
}

// caseLiteral finds the first function literal the test passes to t.Run (*testing.T) or f.Fuzz
// (*testing.F), and names the call.
func caseLiteral(u testUnit) (*ast.FuncLit, string) {
	var lit *ast.FuncLit
	var via string
	ast.Inspect(u.decl.Body, func(node ast.Node) bool {
		if lit != nil {
			return false
		}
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
			lit, via = arg, "t.Run"
		case sel.Sel.Name == "Fuzz" && recv != nil && isTestingPointer(recv, "F"):
			lit, via = arg, "f.Fuzz"
		}
		return lit == nil
	})
	return lit, via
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
