package user_test

import (
	"testing"

	"refs/lib"
)

func TestHidden(t *testing.T) {
	// Arrange
	want := 1

	// Act
	got := lib.Hidden

	// Assert
	if got != want {
		t.Errorf("Hidden = %d, want %d", got, want)
	}
}
