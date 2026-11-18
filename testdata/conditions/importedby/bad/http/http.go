package http

import "importedby/domain"

// Serve serves the domain.
func Serve() string { return domain.Name() }
