package foreign

import "testing"

func Test_aaaaaaaa_ArrangeActAssert(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_bbbbbbbb_Both(t *testing.T) {
	// given
	// Arrange
	x := 1
	// when
	y := x + 1
	z := y + 1
	// then
	_ = z
}

func Test_cccccccc_InACase(t *testing.T) {
	t.Run("one", func(t *testing.T) {
		// given
		x := 1
		// when
		y := x + 1
		y++
		// Assert: the value
		// then
		if y != 3 {
			t.Fatal(y)
		}
	})
}

func Test_dddddddd_Words(t *testing.T) {
	// given
	// Action and Asserting are words, not markers, and so are Arranged and Actor.
	x := 1
	// when
	y := x + 1
	// then
	if y != 2 {
		t.Fatal(y)
	}
}
