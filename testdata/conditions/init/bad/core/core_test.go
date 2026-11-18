package core

import "testing"

func init() {}

func TestValue(t *testing.T) {
	// Arrange: nothing, Value takes no input.

	// Act
	got := Value()

	// Assert
	if got != 1 {
		t.Errorf("Value() = %d, want 1", got)
	}
}
