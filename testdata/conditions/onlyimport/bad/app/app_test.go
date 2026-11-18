package app

import (
	"onlyimport/extra"
	"testing"
)

func TestUse(t *testing.T) {
	// Arrange: nothing, Extra takes no input.

	// Act
	extra.Extra()

	// Assert
	if t.Failed() {
		t.Error("Extra failed the test")
	}
}
