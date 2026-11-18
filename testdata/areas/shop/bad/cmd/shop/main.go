// Command shop wires the adapters to the domain.
package main

import (
	"os"

	"shop/domain"
	"shop/http"
	"shop/persistence"
)

func main() {
	h := http.NewHandler(domain.NewService(persistence.NewStore()))
	if err := h.Order("1", 3); err != nil {
		os.Exit(1)
	}
}
