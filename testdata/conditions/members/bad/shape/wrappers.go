package shape

import "fmt"

// Pair is a generic type of two parameters.
type Pair[K comparable, V any] struct{}

// Holder embeds a generic type, a pointer to a generic type of two parameters and an interface of
// another package, each by its type's name.
type Holder struct {
	List[int]
	*Pair[string, int]
	fmt.Stringer
}
