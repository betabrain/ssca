package core

import (
	"os"
	"testing"
)

func TestArgs(t *testing.T) {
	// Arrange
	want := len(os.Args)

	// Act
	got := len(Args())

	// Assert
	if got < want || local() != 2 {
		t.Errorf("Args() holds %d, want at least %d", got, want)
	}
}
