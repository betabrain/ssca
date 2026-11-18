package fine

import "testing"

func helper_in_test() {}

func TestNoID(t *testing.T) {
	// Arrange: nothing, Fine takes no input.

	// Act
	Fine()

	// Assert
	if t.Failed() {
		t.Error("Fine failed the test")
	}
}
