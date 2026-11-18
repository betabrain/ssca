package core

import "testing"

var fixture = 3

func TestX(t *testing.T) {
	// Arrange
	want := 3

	// Act
	got := fixture

	// Assert
	if got != want {
		t.Errorf("fixture = %d, want %d", got, want)
	}
}
