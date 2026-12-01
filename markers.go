package ssca

import "d9s.ch/golang-stack/ssca/internal/engine/rules"

// Convention is a convention of the markers that mark the phases of a test, which a Load selects
// with Markers (spec ADR-0021). The zero value is none of them.
type Convention int

// The conventions of markers, each named in a Load's text by its constant's name.
const (
	// ArrangeActAssert marks the phases // Arrange, // Act and // Assert, each optionally followed
	// by a note: the default, which a Load without Markers holds its tests to.
	ArrangeActAssert Convention = iota + 1
	// GivenWhenThen marks the phases // given, // when and // then, lower-case, each optionally
	// followed by a note: given is the Arrange, when the Act, one statement, and then the Assert.
	// A marker of ArrangeActAssert in a test's body is refused under it.
	GivenWhenThen
)

// String names the convention as Go source does, Convention(n) for a value that is none of them.
func (c Convention) String() string { return rules.Convention(c).String() }

// Markers selects the convention of markers that Load holds every test to (spec ADR-0021): the
// rules of the test shape stay as they are, by the names [AAAMarkers], [OneAct] and [Assertion],
// and the markers they find the phases by, and that their refusals name, are the convention's.
// Under GivenWhenThen, each marker of ArrangeActAssert in a test's body is refused as
// [AAAMarkers], and the body is judged for its markers alone; under ArrangeActAssert, the
// default, a comment that starts with given, when or then is a comment like any other. A
// Convention that names none of the constants, and more than one Markers, the same convention
// twice included, fail the Load, reading nothing.
func Markers(convention Convention) Option {
	return option{rules.Markers(rules.Convention(convention))}
}
