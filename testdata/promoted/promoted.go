// Package promoted is a fixture whose exported types gain members from unexported embedded types.
package promoted

// inner is embedded by Box: its exported members are Box's.
type inner struct {
	// Name is promoted into Box.
	Name string
	// Label is shadowed by Box's own.
	Label string
	// Twin is ambiguous in Box, as other has one too.
	Twin int
	deep
}

// Hello is promoted into Box.
func (inner) Hello() {}

// deep is embedded by inner: its members reach Box through inner.
type deep struct {
	// Depth is promoted into Box through inner.
	Depth int
	// Level is Box's through Base, which is nearer.
	Level int
}

// Dig is promoted into Box through inner.
func (*deep) Dig() {}

// other is embedded by Box beside inner.
type other struct {
	// Twin is ambiguous in Box.
	Twin int
}

// Base is exported: its members are pinned as Base's.
type Base struct {
	// ID is Base's.
	ID int
	// Level is Base's, and pinned as Base's in Box as well.
	Level int
}

// Box embeds inner, other and Base.
type Box struct {
	inner
	*other
	Base
	// Label is Box's own.
	Label string
}

// sizer is embedded by Shape: its method is Shape's.
type sizer interface {
	// Size is promoted into Shape.
	Size() int
}

// Shape embeds sizer.
type Shape interface {
	sizer
	// Area is Shape's own.
	Area() int
}
