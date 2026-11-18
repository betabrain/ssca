package persistence

import "implements/domain"

// Store implements Repository through its pointer.
type Store struct{}

// Save saves.
func (*Store) Save(domain.Entity) error { return nil }

// Box is generic, and implements Repository through its pointer.
type Box[T any] struct{ item T }

// Save saves.
func (*Box[T]) Save(domain.Entity) error { return nil }

// Cache does not implement Repository.
type Cache struct{}

// Reader is an interface.
type Reader interface{ Read() }
