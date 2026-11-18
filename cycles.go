package ssca

import (
	"slices"
	"strconv"
)

// Cycles between sibling areas, read from the grants the references use: a reference from inside
// one area into a sibling of it, made through a surface granted to it, is an edge from the one to
// the other, and two siblings that reach each other by such edges form a cycle, refused unless the
// rule allows the pair.

// allowedCycle is an opt-out of the cycle check that AllowCycle writes.
type allowedCycle struct {
	a, b   *area
	reason string
}

// AllowCycle allows a cycle between the sibling areas a and b, for the reason given: the
// references between them, both ways, are left out of the cycle check. Both must be areas of the
// rule, distinct, nested in the same area or in none, and the reason must be given; an
// opt-out of a pair that lies on no cycle fails the rule as stale.
func (r Areas) AllowCycle(a, b Area, reason string) Areas {
	r.cycles = append(slices.Clone(r.cycles), allowedCycle{a: a.a, b: b.a, reason: reason})
	r.text += "." + call("AllowCycle", areaName(a.a), areaName(b.a), strconv.Quote(reason))
	return r
}

// areaName names an area as a rule's text writes it.
func areaName(a *area) string {
	if a == nil {
		return "<zero Area>"
	}
	return a.name
}
