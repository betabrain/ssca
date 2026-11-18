package fine

import "testing"

func helper_in_test() {}

func Test_aaaaaaaa_HasID(t *testing.T) {
	// Arrange: nothing, Doit takes no input.

	// Act
	Doit()

	// Assert
	if t.Failed() {
		t.Error("Doit failed the test")
	}
}
