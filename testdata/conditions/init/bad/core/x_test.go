package core_test

import (
	"testing"

	"noinit/core"
)

func init() {}

func TestExternal(t *testing.T) {
	// Arrange: nothing, Value takes no input.

	// Act
	got := core.Value()

	// Assert
	if got != 1 {
		t.Errorf("Value() = %d, want 1", got)
	}
}
