package assert

import "testing"

func Test_aaaaaaaa_Empty(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	_ = y
}

func Test_bbbbbbbb_LogOnly(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	t.Log(y)
}

func Test_cccccccc_Nothing(t *testing.T) {
	// Arrange
	x := 1
	// Act
	_ = x + 1
	// Assert: nothing follows
}

func Test_dddddddd_HollowCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		t.Logf("%d", y)
	})
}

func Test_eeeeeeee_NoMarkers(t *testing.T) {
	if 1+1 != 2 {
		t.Fatal("arithmetic")
	}
}
