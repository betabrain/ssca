package ssca

import (
	"cmp"
	"fmt"
	"go/token"
	"slices"
	"strings"
	"testing"

	"10kpm/ssca/internal/model"
)

// The phase types of every unit kind (Packages and PackageRule, Files and FileRule, ...) wrap one
// chain of their unit and add their own selectors and conditions. A chain is a value: every step
// returns a new one, so a selection shared by two rules is never changed by either.

// chain is a rule under construction over units of type U.
type chain[U any] struct {
	module     model.Module
	text       string // the chain as written, e.g. Packages().That().HaveNameSuffix("core").Must()
	units      []U
	allowEmpty bool
	conditions []condition[U]
	problems   []string // invalid arguments; Check reports them and evaluates nothing
}

// condition is one condition of a rule: its name, for the report, and its judgement of the
// selection.
type condition[U any] struct {
	name  string
	judge func(units []U) []finding
}

// finding is one place where the code breaks a condition.
type finding struct {
	pos    token.Pos
	detail string
}

func start[U any](module model.Module, text string, units []U) chain[U] {
	return chain[U]{module: module, text: text, units: units}
}

// step records a step that changes nothing but the text, such as That() or Must().
func (c chain[U]) step(text string) chain[U] {
	c.text += "." + text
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
	c.text += "." + text
	c.conditions = append(slices.Clone(c.conditions), condition[U]{name: name, judge: judge})
	return c
}

// invalid records a step whose arguments are invalid.
func (c chain[U]) invalid(text, problem string) chain[U] {
	c.text += "." + text
	c.problems = append(slices.Clone(c.problems), text+": "+problem)
	return c
}

// position renders a position as file:line:col.
func (c chain[U]) position(pos token.Pos) string {
	p := c.module.Fset().Position(pos)
	return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)
}

// violation is a finding with its position resolved and its condition named.
type violation struct {
	at   token.Position
	text string
}

// check reports through t: every invalid argument; else a rule without a condition or with an
// empty selection; else one Errorf per violation, by file, line, column and text.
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
	if len(c.units) == 0 {
		if !c.allowEmpty {
			t.Errorf("ssca: %s: the selection is empty, and a rule that matches nothing proves nothing; AllowEmpty() permits it", c.text)
		}
		return
	}
	var violations []violation
	for _, cond := range c.conditions {
		for _, f := range cond.judge(c.units) {
			violations = append(violations, violation{at: c.module.Fset().Position(f.pos), text: f.detail + " [" + cond.name + "]"})
		}
	}
	slices.SortStableFunc(violations, func(a, b violation) int {
		return cmp.Or(cmp.Compare(a.at.Filename, b.at.Filename), cmp.Compare(a.at.Line, b.at.Line),
			cmp.Compare(a.at.Column, b.at.Column), cmp.Compare(a.text, b.text))
	})
	for _, v := range violations {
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
