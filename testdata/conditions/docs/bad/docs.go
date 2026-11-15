package docs

func Bare() {}

// does things.
func Wrong() {}

// Right is documented.
func Right() {}

// Kind is a type.
type Kind int

// Kind.String names it, but not first.
func (Kind) String() string { return "" }

type Naked struct{}

// A Thing has an article.
type Thing struct{}

// Something else.
type Other struct{}

type (
	// Grouped is documented inside a group.
	Grouped int
	Loose   int
)

// Shapes are a group with a doc of its own, which starts with neither member's name.
type (
	// Circle is documented.
	Circle int
	Square int
)

//go:noinline
func Directive() {}
