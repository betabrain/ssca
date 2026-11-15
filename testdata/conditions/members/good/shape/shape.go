// Package shape is a fixture whose members ExportExactly pins.
package shape

import "fmt"

// Base is embedded by Box.
type Base struct {
	// ID is an exported field.
	ID int
}

// Box has fields, embedded fields and methods.
type Box struct {
	Base
	*Lid
	// Width and Height are exported fields.
	Width, Height int
	depth         int
}

// Lid is embedded by pointer.
type Lid struct{}

// Area is a method on the value.
func (b Box) Area() int { return b.Width * b.Height * b.volume() }

// Grow is a method on the pointer.
func (b *Box) Grow() { b.Width++ }

func (b Box) volume() int { return b.depth }

// Shape is an exported interface; String, from fmt.Stringer, is promoted.
type Shape interface {
	fmt.Stringer
	// Area returns the area.
	Area() int
	hidden()
}

// List is a generic type.
type List[T any] struct {
	// Items are exported.
	Items []T
}

// Len is a method of a generic type.
func (l List[T]) Len() int { return len(l.Items) }

type inner struct {
	// Visible is exported, but its type is not.
	Visible int
}

// Exported is exported, but its receiver's type is not.
func (inner) Exported() {}

// Wrapped is defined over Base, whose fields are not declared here.
type Wrapped Base
