package ssca

import (
	"cmp"
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"10kpm/ssca/internal/model"
)

// The phase types of every unit kind (Packages and PackageRule, Files and FileRule, ...) wrap one
// chain of their unit and add their own selectors, steps down and conditions. A chain is a value:
// every step returns a new one, so a selection shared by two rules, or an operand of a set
// operation, is never changed by either.

// chain is a rule under construction over units of type U.
type chain[U any] struct {
	module     model.Module
	relative   func(string) string // names a file of the module relative to the directory Load ran in
	imports    types.Importer      // resolves the packages a condition's arguments name
	text       string              // the chain as written, e.g. Packages().Inside("10kpm/rtm").Files().NonTest().Must()
	units      []U
	allowEmpty bool
	conditions []condition[U]
	problems   []string // invalid arguments; Check reports them and evaluates nothing
	unmatched  []string // the arguments of At and Inside that matched nothing; Check reports them and evaluates nothing
	afterVars  bool     // the last step was HaveNoVarsExcept or AllowingVar, which an AllowingVar may follow
	afterSkip  bool     // the last step was NotSkip or AllowingSkip, which an AllowingSkip may follow
}

// condition is one condition of a rule: its name, for the report, and its judgement of the
// selection. allow, set on HaveNoVarsExcept alone, returns the condition with one more var allowed;
// allowSkip, set on NotSkip alone, the condition with one more function allowed to skip.
type condition[U any] struct {
	name      string
	judge     func(units []U) []finding
	allow     func(a varAllowance) condition[U]
	allowSkip func(a skipAllowance) condition[U]
}

// finding is one place where the code breaks a condition. A finding of no place, a stale
// allowance, has no valid pos and is reported with the chain as written.
type finding struct {
	pos    token.Pos
	detail string
}

func start[U any](code Code, text string, units []U) chain[U] {
	return chain[U]{module: code.module, relative: code.relative, imports: code.importer(), text: text, units: units}
}

// step records a step that changes nothing but the text, such as Must().
func (c chain[U]) step(text string) chain[U] {
	c.text += "." + text
	c.afterVars, c.afterSkip = false, false
	return c
}

// narrow keeps the units for which keep holds.
func (c chain[U]) narrow(text string, keep func(unit U) bool) chain[U] {
	c.text += "." + text
	c.units = slices.DeleteFunc(slices.Clone(c.units), func(unit U) bool { return !keep(unit) })
	return c
}

func (c chain[U]) allow() chain[U] {
	c.text += ".AllowEmpty()"
	c.allowEmpty = true
	return c
}

// with adds a condition; text is the condition as written, name the condition's method.
func (c chain[U]) with(text, name string, judge func(units []U) []finding) chain[U] {
	return c.add(text, condition[U]{name: name, judge: judge})
}

// add adds a condition; text is the condition as written.
func (c chain[U]) add(text string, cond condition[U]) chain[U] {
	c.text += "." + text
	c.conditions = append(slices.Clone(c.conditions), cond)
	c.afterVars, c.afterSkip = false, false
	return c
}

// invalid records a step whose arguments are invalid, with one problem or more.
func (c chain[U]) invalid(text string, problems ...string) chain[U] {
	c.text += "." + text
	c.problems = slices.Clone(c.problems)
	for _, problem := range problems {
		c.problems = append(c.problems, text+": "+problem)
	}
	c.afterVars, c.afterSkip = false, false
	return c
}

// emptyOnlyAtTheEnd ends the problem of an AllowEmpty that is not on the selection Must() ends.
const emptyOnlyAtTheEnd = ", and only the selection Must() ends may be allowed to be empty"

// descend steps down from the selection c to units, the units inside it; text is the step as
// written. What c failed on, invalid or unmatched arguments, goes with it, and an AllowEmpty of c
// is an invalid argument: it would allow a selection the rule does not judge.
func descend[U, V any](c chain[U], text string, units []V) chain[V] {
	d := chain[V]{
		module: c.module, relative: c.relative, imports: c.imports, text: c.text + "." + text, units: units,
		problems: slices.Clone(c.problems), unmatched: slices.Clone(c.unmatched),
	}
	if c.allowEmpty {
		d.problems = append(d.problems, "AllowEmpty(): written before the step down "+text+emptyOnlyAtTheEnd)
	}
	return d
}

// combine is the set operation op of the selections a and b: it holds each unit of a or b, by key,
// once, in their order, for which keep holds, told whether a and b hold it. What either operand
// failed on goes with it; an AllowEmpty on either, and operands of two loads, are invalid
// arguments.
func combine[U any, K comparable](a, b chain[U], op string, key func(U) K, keep func(inA, inB bool) bool) chain[U] {
	text := op + "(" + b.text + ")"
	inA, inB := keys(a.units, key), keys(b.units, key)
	var units []U
	seen := map[K]bool{}
	for _, unit := range slices.Concat(a.units, b.units) {
		k := key(unit)
		if !seen[k] && keep(inA[k], inB[k]) {
			units = append(units, unit)
		}
		seen[k] = true
	}
	c := chain[U]{
		module: a.module, relative: a.relative, imports: a.imports, text: a.text + "." + text, units: units,
		problems: slices.Concat(a.problems, b.problems), unmatched: slices.Concat(a.unmatched, b.unmatched),
	}
	for _, operand := range []chain[U]{a, b} {
		if operand.allowEmpty {
			c.problems = append(c.problems, "AllowEmpty(): written on an operand of "+op+emptyOnlyAtTheEnd)
		}
	}
	if a.module.Fset() != b.module.Fset() {
		c.problems = append(c.problems, text+": "+a.text+" and "+b.text+
			" come from two loads, and a set operation combines selections of one load")
	}
	return c
}

// keys returns the set of the units' keys.
func keys[U any, K comparable](units []U, key func(U) K) map[K]bool {
	set := make(map[K]bool, len(units))
	for _, unit := range units {
		set[key(unit)] = true
	}
	return set
}

// The set operations, by what they keep of a unit that the first or second operand holds.
func union(inA, inB bool) bool        { return inA || inB }
func intersection(inA, inB bool) bool { return inA && inB }
func difference(inA, inB bool) bool   { return inA && !inB }

// violation is a finding with its position resolved and its condition named.
type violation struct {
	at   token.Position
	text string
}

// check reports through t: every invalid argument; else a rule without a condition; else every
// argument of At and Inside that matched nothing; else an empty selection; else one Errorf per
// violation, by file, line, column and text.
func (c chain[U]) check(t testing.TB) {
	t.Helper()
	if len(c.problems) > 0 {
		for _, problem := range c.problems {
			t.Errorf("ssca: %s: %s", c.text, problem)
		}
		return
	}
	if len(c.conditions) == 0 {
		t.Errorf("ssca: %s: no condition after Must(), and a rule without a condition proves nothing", c.text)
		return
	}
	if len(c.unmatched) > 0 {
		for _, miss := range c.unmatched {
			t.Errorf("ssca: %s: %s, and a rule that names what it does not find proves less than it says", c.text, miss)
		}
		return
	}
	if len(c.units) == 0 {
		if !c.allowEmpty {
			t.Errorf("ssca: %s: the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it", c.text)
		}
		return
	}
	var violations []violation
	for _, cond := range c.conditions {
		for _, f := range cond.judge(c.units) {
			at := c.module.Fset().PositionFor(f.pos, false)
			if at.IsValid() {
				at.Filename = c.relative(at.Filename)
			}
			violations = append(violations, violation{at: at, text: f.detail + " [" + cond.name + "]"})
		}
	}
	slices.SortStableFunc(violations, func(a, b violation) int {
		return cmp.Or(cmp.Compare(a.at.Filename, b.at.Filename), cmp.Compare(a.at.Line, b.at.Line),
			cmp.Compare(a.at.Column, b.at.Column), cmp.Compare(a.text, b.text))
	})
	for _, v := range violations {
		if !v.at.IsValid() {
			t.Errorf("ssca: %s: %s", c.text, v.text)
			continue
		}
		t.Errorf("ssca: %s:%d:%d: %s", v.at.Filename, v.at.Line, v.at.Column, v.text)
	}
}

// call renders a step as written: its name and its arguments.
func call(name string, args ...string) string {
	return name + "(" + strings.Join(args, ", ") + ")"
}

// quoted renders string arguments as Go literals.
func quoted(args []string) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = fmt.Sprintf("%q", arg)
	}
	return out
}
