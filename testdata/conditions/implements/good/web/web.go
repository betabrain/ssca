package web

import "implements/domain"

// Handler handles.
type Handler struct{}

// Serve serves an entity.
func (Handler) Serve(domain.Entity) error { return nil }

// Page does not save.
type Page struct{}
