package tool

import "importedby/domain"

// Use uses the domain.
func Use() string { return domain.Name() }
