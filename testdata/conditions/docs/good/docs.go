package docs

// Right is documented.
func Right() {}

// Kind is a type.
type Kind int

// String names it.
func (Kind) String() string { return "" }

// A Thing has an article.
type Thing struct{}

// The Other has the other article.
type Other struct{}

// An Item has the third.
type Item struct{}

type (
	// Grouped is documented inside a group.
	Grouped int
)

// Single is documented on its declaration.
type Single int

// An Only
type Only int

// The
type The int
