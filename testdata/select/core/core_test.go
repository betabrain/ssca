package core

import "testing"

func TestCore(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func helperInTest() {}

type fixture struct{}

func FuzzCore(f *testing.F) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		f.Errorf("got %d, want 1", got)
	}
}
