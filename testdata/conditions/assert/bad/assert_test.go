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

func Test_ffffffff_DiscardedLiteral(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	_ = func() { t.Errorf("y = %d", y) }
}

func Test_gggggggg_LiteralCalledByName(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	check := func() {
		if y != 2 {
			t.Errorf("y = %d", y)
		}
	}
	check()
}

func Test_hhhhhhhh_LiteralPassedOn(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	keep(func() {
		if y != 2 {
			t.Errorf("y = %d", y)
		}
	})
}

func Test_jjjjjjjj_HelperInLiteral(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	_ = func() { wantTwo(t, y) }
}

func Test_kkkkkkkk_GoStatement(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	go wantTwo(t, y)
}

func Test_mmmmmmmm_LiteralInCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		_ = func() { t.Fatal(y) }
	})
}

// keep keeps a function and never calls it.
func keep(f func()) { _ = f }

// wantTwo fails the test unless n is two.
func wantTwo(t *testing.T, n int) {
	t.Helper()
	if n != 2 {
		t.Errorf("%d, want 2", n)
	}
}
