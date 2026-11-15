package aaa

import "testing"

func Test_aaaaaaaa_Plain(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_bbbbbbbb_Notes(t *testing.T) {
	// Arrange: nothing to arrange
	// Action is a word, not a marker.
	// Act
	y := 2
	// Assert: the value
	if y != 2 {
		t.Fatal(y)
	}
}
