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

// Cache implements Repository by value.
type Cache struct{}

// Save saves.
func (Cache) Save(domain.Entity) error { return nil }

// Reader is an interface.
type Reader interface{ Read() }
