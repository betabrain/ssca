package skip

import "testing"

// player has a method named like testing's, which skips nothing.
type player struct{}

func (player) Skip(string) {}

func Test_aaaaaaaa_OtherSkip(t *testing.T) {
	// Arrange: nothing, player holds no state.

	// Act
	player{}.Skip("not testing's")

	// Assert
	if t.Skipped() {
		t.Fatal("skipped")
	}
}
