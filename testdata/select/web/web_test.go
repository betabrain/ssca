package web_test

import "testing"

func TestWeb(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}
