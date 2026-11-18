package core

import "testing"

func TestUse(t *testing.T) {
	// Arrange: nothing, Use takes no input.

	// Act
	Use()

	// Assert
	if t.Failed() {
		t.Error("Use failed the test")
	}
}
