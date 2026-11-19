package chain

import (
	"cmp"
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// The phase types of every unit kind (Packages and PackageRule, Files and FileRule, ...) wrap one
// chain of their unit and add their own selectors, steps down and conditions. A chain is a value:
// every step returns a new one, so a selection shared by two rules, or an operand of a set
// operation, is never changed by either.

// Chain is a rule under construction over units of type U.
type Chain[U any] struct {
	Load       LoadID
	Relative   func(string) string // names a file of the module relative to the directory Load ran in
	Imports    types.Importer      // resolves the packages a condition's arguments name
	Text       string              // the chain as written, e.g. Packages().Inside("10kpm/rtm").Files().NonTest().Must()
	Selection  string              // the selection as written, the text before Must(); "" before Must()
	Groups     []Group[U]          // the selection, one group for each build configuration of the load, in its order
	AllowEmpty bool
	conditions []Condition[U]
	Problems   []string // invalid arguments; Check reports them and evaluates nothing
	Unmatched  []string // the arguments of At and Inside that matched nothing; Check reports them and evaluates nothing
}

// LoadID tells loads apart: the file set every configuration of a load parses into, which two
// Loads of one module share while its files are unchanged, and the configurations it declares.
type LoadID struct {
	Fset   *token.FileSet
	builds string
}

// Group is the part of a selection one build configuration holds, with that configuration's
// module, which the conditions that follow calls into the module's other packages read.
type Group[U any] struct {
	Module model.Module
	Units  []U
}

// Condition is one condition of a rule: its name, for the report, and its judgement of the
// selection, group by group.
type Condition[U any] struct {
	Name  string
	Judge func(groups []Group[U]) []Finding
}

// Finding is one place where the code breaks a condition. A finding of no place, which no valid
// pos tells, is reported with the chain as written.
type Finding struct {
	Pos    token.Pos
	Detail string
}

// start starts a chain on the units unitsOf finds in the packages of each configuration of code.
func start[U any](code Code, text string, unitsOf func([]model.Package) []U) Chain[U] {
	groups := make([]Group[U], 0, len(code.modules))
	for _, module := range code.modules {
		groups = append(groups, Group[U]{Module: module, Units: unitsOf(module.Packages())})
	}
	return Chain[U]{
		Load: LoadID{Fset: code.fset(), builds: code.builds}, Relative: code.relative, Imports: code.importer(),
		Text: text, Groups: groups,
	}
}

// Units returns the units of every group, in the groups' order.
func (c Chain[U]) Units() []U {
	var all []U
	for _, g := range c.Groups {
		all = append(all, g.Units...)
	}
	return all
}

// step records a step that changes nothing but the text, such as Must().
func (c Chain[U]) step(text string) Chain[U] {
	c.Text += "." + text
	return c
}

// Narrow keeps the units for which keep holds.
func (c Chain[U]) Narrow(text string, keep func(unit U) bool) Chain[U] {
	c.Text += "." + text
	groups := make([]Group[U], len(c.Groups))
	for i, g := range c.Groups {
		groups[i] = Group[U]{Module: g.Module, Units: slices.DeleteFunc(slices.Clone(g.Units), func(unit U) bool { return !keep(unit) })}
	}
	c.Groups = groups
	return c
}

// Must ends the selection, keeping its text.
func (c Chain[U]) Must() Chain[U] {
	c.Selection = c.Text
	return c.step("Must()")
}

// Allow lets the rule pass when the selection is empty, as AllowEmpty does.
func (c Chain[U]) Allow() Chain[U] {
	c.Text += ".AllowEmpty()"
	c.AllowEmpty = true
	return c
}

// With adds a condition that judges the units of every configuration at once; text is the
// condition as written, name the condition's method.
func (c Chain[U]) With(text, name string, judge func(units []U) []Finding) Chain[U] {
	return c.Add(text, Condition[U]{Name: name, Judge: func(groups []Group[U]) []Finding {
		var units []U
		for _, g := range groups {
			units = append(units, g.Units...)
		}
		return judge(units)
	}})
}

// WithEach adds a condition that judges the units of each configuration with its module.
func (c Chain[U]) WithEach(text, name string, judge func(module model.Module, units []U) []Finding) Chain[U] {
	return c.Add(text, Condition[U]{Name: name, Judge: func(groups []Group[U]) []Finding {
		var found []Finding
		for _, g := range groups {
			found = append(found, judge(g.Module, g.Units)...)
		}
		return found
	}})
}

// Add adds a condition; text is the condition as written.
func (c Chain[U]) Add(text string, cond Condition[U]) Chain[U] {
	c.Text += "." + text
	c.conditions = append(slices.Clone(c.conditions), cond)
	return c
}

// Invalid records a step whose arguments are invalid, with one problem or more.
func (c Chain[U]) Invalid(text string, problems ...string) Chain[U] {
	c.Text += "." + text
	c.Problems = slices.Clone(c.Problems)
	for _, problem := range problems {
		c.Problems = append(c.Problems, text+": "+problem)
	}
	return c
}

// EmptyOnlyAtTheEnd ends the problem of an AllowEmpty that is not on the selection Must() ends.
const EmptyOnlyAtTheEnd = ", and only the selection Must() ends may be allowed to be empty"

// Descend steps down from the selection c to the units inside it, which inside finds in the units
// of each configuration; text is the step as written. What c failed on, invalid or unmatched
// arguments, goes with it, and an AllowEmpty of c is an invalid argument: it would allow a
// selection the rule does not judge.
func Descend[U, V any](c Chain[U], text string, inside func([]U) []V) Chain[V] {
	groups := make([]Group[V], len(c.Groups))
	for i, g := range c.Groups {
		groups[i] = Group[V]{Module: g.Module, Units: inside(g.Units)}
	}
	d := Chain[V]{
		Load: c.Load, Relative: c.Relative, Imports: c.Imports, Text: c.Text + "." + text, Groups: groups,
		Problems: slices.Clone(c.Problems), Unmatched: slices.Clone(c.Unmatched),
	}
	if c.AllowEmpty {
		d.Problems = append(d.Problems, "AllowEmpty(): written before the step down "+text+EmptyOnlyAtTheEnd)
	}
	return d
}

// Combine is the set operation op of the selections a and b, configuration by configuration: it
// holds each unit of a or b, by key, once, in their order, for which keep holds, told whether a
// and b hold it. What either operand failed on goes with it; an AllowEmpty on either, and operands
// of two loads, are invalid arguments.
func Combine[U any, K comparable](a, b Chain[U], op string, key func(U) K, keep func(inA, inB bool) bool) Chain[U] {
	text := op + "(" + b.Text + ")"
	groups := make([]Group[U], len(a.Groups))
	for i, g := range a.Groups {
		var other []U
		if i < len(b.Groups) {
			other = b.Groups[i].Units
		}
		groups[i] = Group[U]{Module: g.Module, Units: combined(g.Units, other, key, keep)}
	}
	c := Chain[U]{
		Load: a.Load, Relative: a.Relative, Imports: a.Imports, Text: a.Text + "." + text, Groups: groups,
		Problems: slices.Concat(a.Problems, b.Problems), Unmatched: slices.Concat(a.Unmatched, b.Unmatched),
	}
	for _, operand := range []Chain[U]{a, b} {
		if operand.AllowEmpty {
			c.Problems = append(c.Problems, "AllowEmpty(): written on an operand of "+op+EmptyOnlyAtTheEnd)
		}
	}
	if a.Load != b.Load {
		c.Problems = append(c.Problems, text+": "+a.Text+" and "+b.Text+
			" come from two loads, and a set operation combines selections of one load")
	}
	return c
}

// combined holds each unit of a or b, by key, once, in their order, for which keep holds.
func combined[U any, K comparable](a, b []U, key func(U) K, keep func(inA, inB bool) bool) []U {
	inA, inB := Keys(a, key), Keys(b, key)
	var units []U
	seen := map[K]bool{}
	for _, unit := range slices.Concat(a, b) {
		k := key(unit)
		if !seen[k] && keep(inA[k], inB[k]) {
			units = append(units, unit)
		}
		seen[k] = true
	}
	return units
}

// Keys returns the set of the units' keys.
func Keys[U any, K comparable](units []U, key func(U) K) map[K]bool {
	set := make(map[K]bool, len(units))
	for _, unit := range units {
		set[key(unit)] = true
	}
	return set
}

// The set operations, by what they keep of a unit that the first or second operand holds.

// Union keeps a unit either operand holds: Or.
func Union(inA, inB bool) bool { return inA || inB }

// Intersection keeps a unit both operands hold: And.
func Intersection(inA, inB bool) bool { return inA && inB }

// Difference keeps a unit the first operand holds and the second does not: Except.
func Difference(inA, inB bool) bool { return inA && !inB }

// violation is a finding with its position resolved and its condition named.
type violation struct {
	at   token.Position
	text string
}

// Check reports through t: every invalid argument; else a rule without a condition; else every
// argument of At and Inside that matched nothing; else an empty selection; else one Errorf per
// violation, by file, line, column and text, a violation that several configurations find at one
// position once.
func (c Chain[U]) Check(t testing.TB) {
	t.Helper()
	if len(c.Problems) > 0 {
		for _, problem := range c.Problems {
			t.Errorf("ssca: %s: %s", c.Text, problem)
		}
		return
	}
	if len(c.conditions) == 0 {
		t.Errorf("ssca: %s: no condition after Must(), and a rule without a condition proves nothing", c.Text)
		return
	}
	if len(c.Unmatched) > 0 {
		for _, miss := range c.Unmatched {
			t.Errorf("ssca: %s: %s, and a rule that names what it does not find proves less than it says", c.Text, miss)
		}
		return
	}
	if len(c.Units()) == 0 {
		if !c.AllowEmpty {
			t.Errorf("ssca: %s: the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it", c.Text)
		}
		return
	}
	var violations []violation
	for _, cond := range c.conditions {
		for _, f := range cond.Judge(c.Groups) {
			at := c.Load.Fset.PositionFor(f.Pos, false)
			if at.IsValid() {
				at.Filename = c.Relative(at.Filename)
			}
			violations = append(violations, violation{at: at, text: f.Detail + " [" + cond.Name + "]"})
		}
	}
	slices.SortStableFunc(violations, func(a, b violation) int {
		return cmp.Or(cmp.Compare(a.at.Filename, b.at.Filename), cmp.Compare(a.at.Line, b.at.Line),
			cmp.Compare(a.at.Column, b.at.Column), cmp.Compare(a.text, b.text))
	})
	for _, v := range slices.Compact(violations) {
		if !v.at.IsValid() {
			t.Errorf("ssca: %s: %s", c.Text, v.text)
			continue
		}
		t.Errorf("ssca: %s:%d:%d: %s", v.at.Filename, v.at.Line, v.at.Column, v.text)
	}
}

// Call renders a step as written: its name and its arguments.
func Call(name string, args ...string) string {
	return name + "(" + strings.Join(args, ", ") + ")"
}

// Quoted renders string arguments as Go literals.
func Quoted(args []string) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = fmt.Sprintf("%q", arg)
	}
	return out
}
