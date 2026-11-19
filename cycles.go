package ssca

import (
	"fmt"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// Cycles between sibling areas, read from the grants the references use: a reference from inside
// one area into a sibling of it, made through a surface granted to it, is an edge from the one to
// the other, and two siblings that reach each other by such edges form a cycle, refused unless the
// rule allows the pair.

// allowedCycle is an opt-out of the cycle check that AllowCycle writes.
type allowedCycle struct {
	a, b   Area
	reason string
}

// cycle is an opt-out of the cycle check, read: the areas of the rule it names.
type cycle struct {
	a, b   *area
	reason string
}

// AllowCycle allows a cycle between the sibling areas a and b, for the reason given: the
// references between them, both ways, are left out of the cycle check. Both must be areas of the
// rule, matched by name, distinct, nested in the same area or in none, and the reason must be
// given; an opt-out of a pair that lies on no cycle fails the rule as stale.
func (r Areas) AllowCycle(a, b Area, reason string) Areas {
	r.cycles = append(slices.Clone(r.cycles), allowedCycle{a: a, b: b, reason: reason})
	r.text += "." + call("AllowCycle", areaName(a), areaName(b), strconv.Quote(reason))
	return r
}

// areaName names an area as a rule's text writes it.
func areaName(a Area) string {
	if !a.built {
		return "<zero Area>"
	}
	return a.name
}

// edge is a reference from inside one sibling area into another, made through a surface granted
// to it: the first one found.
type edge struct {
	from, to *area
}

// recordEdge records a reference from the package from to the package to that entered an area
// through surfaces granted to it, as an edge between the sibling areas that hold them.
func (m *areaModel) recordEdge(from, to string, pos token.Pos) {
	chainFrom, chainTo := m.chains[from], m.chains[to]
	k := 0
	for k < len(chainFrom) && k < len(chainTo) && chainFrom[k] == chainTo[k] {
		k++
	}
	if k == len(chainFrom) || k == len(chainTo) {
		return
	}
	e := edge{from: chainFrom[k], to: chainTo[k]}
	if _, seen := m.edges[e]; !seen {
		m.edges[e] = pos
	}
}

// parentOf returns the area a is nested in directly, nil for a top-level area.
func (m *areaModel) parentOf(a *area) *area {
	for pkg := range m.packages[a] {
		chain := m.chains[pkg]
		if i := slices.Index(chain, a); i > 0 {
			return chain[i-1]
		}
		return nil
	}
	return nil
}

// cycleProblems is what is wrong with the opt-outs of AllowCycle: an area that is the zero Area
// or no area of the rule, an area paired with itself, an empty reason, two areas that are no
// siblings, and a pair allowed twice. It records each opt-out it finds no fault with.
func (m *areaModel) cycleProblems(cycles []allowedCycle) []string {
	var problems []string
	seen := map[[2]*area]bool{}
	for _, allowed := range cycles {
		text := call("AllowCycle", areaName(allowed.a), areaName(allowed.b), strconv.Quote(allowed.reason)) + ": "
		a, inA := m.byName[allowed.a.name]
		b, inB := m.byName[allowed.b.name]
		c := cycle{a: a, b: b, reason: allowed.reason}
		switch {
		case !allowed.a.built || !allowed.b.built:
			problems = append(problems, text+"names the zero Area, which Code.Area did not declare")
			continue
		case !inA || !inB:
			problems = append(problems, text+"names an area that is no area of the rule")
			continue
		case c.a == c.b:
			problems = append(problems, text+"names one area twice, and a cycle is between two")
			continue
		case strings.TrimSpace(c.reason) == "":
			problems = append(problems, text+"no reason, and an opt-out names the decision that allows it")
		case m.parentOf(c.a) != m.parentOf(c.b):
			problems = append(problems, fmt.Sprintf("%sareas %s and %s are no siblings, and a cycle is judged between siblings",
				text, c.a.name, c.b.name))
		}
		pair := [2]*area{c.a, c.b}
		if seen[pair] || seen[[2]*area{c.b, c.a}] {
			problems = append(problems, text+"allows a pair already allowed")
		}
		seen[pair] = true
		m.cycles = append(m.cycles, c)
	}
	return problems
}

// judgeCycles reports each set of sibling areas that reach each other by the edges the references
// recorded, the pairs AllowCycle allows left out, once, naming its areas and its edges; and each
// opt-out whose pair lies on no cycle, as stale. The references are judged before it.
func (m *areaModel) judgeCycles([]group[model.Package]) []finding {
	allowed := map[edge]bool{}
	var found []finding
	for _, c := range m.cycles {
		if !m.reaches(c.a, c.b, nil) || !m.reaches(c.b, c.a, nil) {
			found = append(found, finding{token.NoPos, fmt.Sprintf(
				"%s: areas %s and %s form no cycle, and an opt-out that allows nothing is stale",
				call("AllowCycle", c.a.name, c.b.name, strconv.Quote(c.reason)), c.a.name, c.b.name)})
		}
		allowed[edge{c.a, c.b}], allowed[edge{c.b, c.a}] = true, true
	}
	named := map[*area]bool{}
	for _, a := range m.areas {
		if named[a] {
			continue
		}
		var members []*area
		for _, b := range m.areas {
			if a == b || m.reaches(a, b, allowed) && m.reaches(b, a, allowed) {
				members = append(members, b)
			}
		}
		if len(members) < 2 {
			continue
		}
		for _, b := range members {
			named[b] = true
		}
		found = append(found, finding{token.NoPos, m.cycleText(members, allowed)})
	}
	return found
}

// reaches reports whether the area a reaches b by edges, those allowed left out.
func (m *areaModel) reaches(a, b *area, allowed map[edge]bool) bool {
	visited := map[*area]bool{a: true}
	next := []*area{a}
	for len(next) > 0 {
		at := next[0]
		next = next[1:]
		for e := range m.edges {
			if e.from != at || allowed[e] || visited[e.to] {
				continue
			}
			if e.to == b {
				return true
			}
			visited[e.to] = true
			next = append(next, e.to)
		}
	}
	return false
}

// cycleText names the areas of a cycle and the edges between them, each at the first reference
// that makes it, in the order of the rule's areas.
func (m *areaModel) cycleText(members []*area, allowed map[edge]bool) string {
	names := make([]string, len(members))
	var edges []string
	for i, a := range members {
		names[i] = a.name
		for _, b := range members {
			if pos, ok := m.edges[edge{a, b}]; ok && !allowed[edge{a, b}] {
				edges = append(edges, fmt.Sprintf("%s uses %s at %s", a.name, b.name, m.position(pos)))
			}
		}
	}
	return fmt.Sprintf("areas %s form a cycle: %s", listed(names), strings.Join(edges, "; "))
}
