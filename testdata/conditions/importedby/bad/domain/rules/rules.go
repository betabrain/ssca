package rules

import "importedby/domain"

// Check uses the domain from inside it.
func Check() string { return domain.Name() }
