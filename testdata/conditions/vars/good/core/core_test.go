package core

import "testing"

func TestX(t *testing.T) {
	// Arrange
	want := "gone"

	// Act
	got := ErrGone.Error()

	// Assert
	if got != want {
		t.Errorf("ErrGone = %q, want %q", got, want)
	}
}
