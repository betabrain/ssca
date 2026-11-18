package core

import "testing"

func TestArgs(t *testing.T) {
	// Arrange
	want := 2

	// Act
	got := len(Args())

	// Assert
	if got != want || local() != 2 {
		t.Errorf("Args() holds %d, want %d", got, want)
	}
}
