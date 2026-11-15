// Package fixture sets up a test through testenv.
package fixture

import (
	"testing"

	"across/internal/testenv"
)

// Setup needs the tool.
func Setup(tb testing.TB) {
	testenv.Need(tb)
}
