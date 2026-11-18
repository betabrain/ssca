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

//go:noinline
func Directive() {}
