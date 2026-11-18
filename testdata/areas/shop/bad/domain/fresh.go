package domain

import "shop/persistence"

// fresh returns a store, which the domain may not reach.
func fresh() *persistence.Store { return persistence.NewStore() }
