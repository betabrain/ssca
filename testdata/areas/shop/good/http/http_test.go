package http_test

import (
	"testing"

	"shop/domain"
	"shop/http"
)

// accepting accepts every order.
type accepting struct{}

func (accepting) Place(domain.Order) error { return nil }

func TestOrder(t *testing.T) {
	// Arrange
	h := http.NewHandler(accepting{})

	// Act
	err := h.Order("1", 3)

	// Assert
	if err != nil {
		t.Errorf("Order: %v", err)
	}
}
