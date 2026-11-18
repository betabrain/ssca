// Package domain holds the orders and the use cases on them.
package domain

import (
	"shop/domain/repo"
	"shop/domain/rules"
)

// Order is an order of a customer, stamped when it is placed.
type Order struct {
	ID    string
	Total int
	stamp
}

// stamp is when an order was placed.
type stamp struct{ At int }

// Service is the use cases on orders.
type Service interface {
	Place(o Order) error
}

// NewService returns the use cases, storing orders in r.
func NewService(r repo.Repository) Service { return service{r: r} }

// service is the use cases over a repository.
type service struct{ r repo.Repository }

// Place stores the order if the rules allow it.
func (s service) Place(o Order) error {
	if !rules.Valid(o.Total) {
		return rules.ErrInvalid
	}
	return s.r.Save(repo.Record{ID: o.ID, Total: o.Total})
}
