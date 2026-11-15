package early

import "testing"

func Test_aaaaaaaa_ReturnInArrange(t *testing.T) {
	// Arrange
	x := 1
	if x > 0 {
		return
	}
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.Errorf("y = %d", y)
	}
}

func Test_bbbbbbbb_ReturnInLoopOfArrange(t *testing.T) {
	// Arrange
	xs := []int{1, -1}
	for _, x := range xs {
		if x < 0 {
			return
		}
	}
	// Act
	n := len(xs)
	// Assert
	if n != 2 {
		t.Errorf("n = %d", n)
	}
}

func Test_cccccccc_ReturnInAct(t *testing.T) {
	// Arrange
	x := 1
	// Act
	if x > 0 {
		return
	}
	// Assert
	if x != 1 {
		t.Errorf("x = %d", x)
	}
}

func Test_dddddddd_ReturnBeforeArrangeInCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		if testing.Short() {
			return
		}
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		if y != 2 {
			t.Errorf("y = %d", y)
		}
	})
}

func Test_eeeeeeee_ReturnOutsideCases(t *testing.T) {
	for _, n := range []int{1, 2} {
		if n > 1 {
			return
		}
		t.Run("case", func(t *testing.T) {
			// Arrange
			x := n
			// Act
			y := x + 1
			// Assert
			if y != 2 {
				t.Errorf("y = %d", y)
			}
		})
	}
}
