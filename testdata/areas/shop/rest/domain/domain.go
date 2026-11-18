// Package domain holds the orders, on the surface orders, and what no surface holds.
package domain

// Order is an order of a customer.
type Order struct{ ID string }

// Hidden is off every surface.
const Hidden = 1
