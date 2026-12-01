package rules

import (
	"fmt"
	"regexp"
)

// Convention is a convention of the test shape's markers, as the engine reads ssca's Convention:
// the same values, in the same order, each named by its constant's name (spec ADR-0021).
type Convention int

// The conventions of markers, in Convention's order.
const (
	ArrangeActAssert Convention = iota + 1
	GivenWhenThen
)

// String names the convention as Go source does, Convention(n) for a value that is none of them.
func (c Convention) String() string {
	switch c {
	case ArrangeActAssert:
		return "ArrangeActAssert"
	case GivenWhenThen:
		return "GivenWhenThen"
	default:
		return fmt.Sprintf("Convention(%d)", int(c))
	}
}

// Markers is the option Markers(convention) declares.
func Markers(convention Convention) Option { return markersOption{convention: convention} }

// markersOption is what Markers returns.
type markersOption struct{ convention Convention }

func (markersOption) option() {}

// conventions returns every convention, in Convention's order: the test shape is judged under each
// once per module and configuration, and each Load keeps the refusals of its own.
func conventions() []Convention { return []Convention{ArrangeActAssert, GivenWhenThen} }

// valid reports whether c is one of the constants.
func (c Convention) valid() bool { return c == ArrangeActAssert || c == GivenWhenThen }

// aaaMarker is a marker of ArrangeActAssert: // Arrange, // Act or // Assert, optionally
// followed by a note.
var aaaMarker = regexp.MustCompile(`^//\s*(Arrange|Act|Assert)\b`)

// gwtMarker is a marker of GivenWhenThen: // given, // when or // then, lower-case, optionally
// followed by a note.
var gwtMarker = regexp.MustCompile(`^//\s*(given|when|then)\b`)

// marker returns the regexp of the convention's markers, the phase its first group.
func (c Convention) marker() *regexp.Regexp {
	if c == GivenWhenThen {
		return gwtMarker
	}
	return aaaMarker
}

// foreign returns the convention whose markers a test's body may not hold under c, with ok false
// for none: under GivenWhenThen, those of ArrangeActAssert; under ArrangeActAssert, none, since
// given, when and then are common words at the head of a comment.
func (c Convention) foreign() (Convention, bool) {
	if c == GivenWhenThen {
		return ArrangeActAssert, true
	}
	return 0, false
}

// phases returns the convention's markers in the order a test holds them: the Arrange's, the
// Act's and the Assert's.
func (c Convention) phases() []string {
	if c == GivenWhenThen {
		return []string{"given", "when", "then"}
	}
	return []string{"Arrange", "Act", "Assert"}
}

// act names the convention's Act phase, as its marker does.
func (c Convention) act() string { return c.phases()[1] }

// assert names the convention's Assert phase, as its marker does.
func (c Convention) assert() string { return c.phases()[2] }

// asserts names the Assert phases of several case literals.
func (c Convention) asserts() string {
	if c == GivenWhenThen {
		return "then phases"
	}
	return "Asserts"
}
