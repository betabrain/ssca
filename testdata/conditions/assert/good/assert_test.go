package assert

import "testing"

func Test_aaaaaaaa_Errorf(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.Errorf("y = %d", y)
	}
}

func Test_bbbbbbbb_Nested(t *testing.T) {
	// Arrange
	xs := []int{1, 2}
	// Act
	n := len(xs)
	// Assert
	for _, x := range xs {
		if x > n {
			t.Fatalf("%d > %d", x, n)
		}
	}
}

func Test_cccccccc_Helper(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	wantTwo(t, y)
}

func Test_dddddddd_FailNow(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.FailNow()
	}
}

func Test_eeeeeeee_ThroughTB(t *testing.T) {
	// Arrange
	var tb testing.TB = t
	// Act
	y := 2
	// Assert
	if y != 2 {
		tb.Error(y)
	}
}

func Test_ffffffff_CalledLiteral(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	func() {
		if y != 2 {
			t.Errorf("y = %d", y)
		}
	}()
}

func Test_gggggggg_DeferredLiteral(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	defer func() {
		if y != 2 {
			t.Errorf("y = %d", y)
		}
	}()
}

func Test_hhhhhhhh_Subtest(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		t.Run("two", func(t *testing.T) {
			if y != 2 {
				t.Errorf("y = %d", y)
			}
		})
	})
}

func Test_jjjjjjjj_CaseHelper(t *testing.T) {
	s := suite{t}
	t.Run("case", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		s.run(func(t *testing.T) {
			if y != 2 {
				t.Errorf("y = %d", y)
			}
		})
	})
}

// wantTwo fails the test unless n is two.
func wantTwo(t *testing.T, n int) {
	t.Helper()
	if n != 2 {
		t.Errorf("%d, want 2", n)
	}
}

// suite runs cases on the test it holds.
type suite struct{ t *testing.T }

// run runs f as a case.
func (s suite) run(f func(*testing.T)) { s.t.Run("sub", f) }
