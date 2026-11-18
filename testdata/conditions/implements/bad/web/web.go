package web

import "implements/domain"

// Handler saves, and so implements Repository, which a web type may not.
type Handler struct{}

// Save saves.
func (Handler) Save(domain.Entity) error { return nil }

// Page does not.
type Page struct{}
