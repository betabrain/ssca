package core

import (
	"os"
	"testing"
)

func TestUse(t *testing.T) {
	// Arrange
	args := len(os.Args)

	// Act
	Use()

	// Assert
	if len(os.Args) != args {
		t.Errorf("Use changed os.Args")
	}
}
