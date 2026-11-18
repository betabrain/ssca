// Package http serves the use cases: an adapter that drives the domain.
package http

import (
	"shop/domain"
	"shop/domain/repo"
)

// Handler places orders.
type Handler struct{ s domain.Service }

// NewHandler returns a handler over the use cases.
func NewHandler(s domain.Service) Handler { return Handler{s: s} }

// Order places an order of id with total.
func (h Handler) Order(id string, total int) error {
	return h.s.Place(domain.Order{ID: id, Total: total})
}

// Limit reads past the use cases into the repository.
func (h Handler) Limit() int { return repo.MaxRecords }
