// Package report lies in no area, unless a catch-all area holds it.
package report

import "shop/domain"

// Count counts the orders, and reads what no surface of the domain holds.
func Count(orders []domain.Order) int { return len(orders) + domain.Hidden }
