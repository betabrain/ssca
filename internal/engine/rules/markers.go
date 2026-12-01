package rules

import "fmt"

// Convention is a convention of the test shape's markers, as the engine reads ssca's Convention:
// the same values, in the same order, each named by its constant's name.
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
