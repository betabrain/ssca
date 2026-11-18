package app

import (
	"onlyimport/lib"
	"testing"
)

func TestUse(t *testing.T) {
	// Arrange: nothing, Lib takes no input.

	// Act
	lib.Lib()

	// Assert
	if t.Failed() {
		t.Error("Lib failed the test")
	}
}
