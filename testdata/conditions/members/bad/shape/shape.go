// Package shape is a fixture whose members break the list ExportExactly is given.
package shape

import "fmt"

// Base is embedded by Box.
type Base struct {
	// ID is an exported field.
	ID int
}

// Box has lost its embedded Lid and its Grow, and gained Color and Shrink.
type Box struct {
	Base
	// Width and Height are exported fields.
	Width, Height int
	// Color is an exported field that is not listed.
	Color string
}

// Lid is no longer embedded.
type Lid struct{}

// Area is a method on the value.
func (b Box) Area() int { return b.Width * b.Height }

// Shrink is a method on the pointer that is not listed.
func (b *Box) Shrink() { b.Width-- }

// Shape is an exported interface with a method that is not listed.
type Shape interface {
	fmt.Stringer
	// Area returns the area.
	Area() int
	// Perimeter is not listed.
	Perimeter() int
}

// List is a generic type that has lost its Items.
type List[T any] struct {
	items []T
}

// Len is a method of a generic type.
func (l List[T]) Len() int { return len(l.items) }

// Wrapped is defined over Base, whose fields are not declared here.
type Wrapped Base
