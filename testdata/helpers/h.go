package helpers

import "testing"

// runCase is a helper of a non-test file that runs f as a case.
func runCase(t *testing.T, f func(*testing.T)) { t.Run("case", f) }
