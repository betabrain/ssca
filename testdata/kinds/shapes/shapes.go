package shapes

import (
	"io"
	"sync"
)

// Reader reads by value.
type Reader struct{}

// Read reads.
func (Reader) Read([]byte) (int, error) { return 0, nil }

// Writer embeds a mutex, and reads through its pointer.
type Writer struct{ sync.Mutex }

// Read reads.
func (*Writer) Read([]byte) (int, error) { return 0, nil }

// Locked embeds a pointer to a mutex.
type Locked struct{ *sync.Mutex }

// Named holds a mutex in a field it names, which embeds nothing.
type Named struct{ mu sync.Mutex }

// Source is an interface that embeds io.Reader.
type Source interface{ io.Reader }

// Wrapper embeds io.Reader in a struct, and implements it by the promoted method.
type Wrapper struct{ io.Reader }

// Outer embeds Writer, whose mutex it does not embed itself.
type Outer struct{ Writer }

// Plain is neither.
type Plain int

// Number is a constraint.
type Number interface{ ~int | ~float64 }
