package early

import (
	"strconv"
	"testing"
)

func Test_aaaaaaaa_ReturnInLiteral(t *testing.T) {
	// Arrange
	abs := func(n int) int {
		if n < 0 {
			return -n
		}
		return n
	}
	// Act
	y := abs(-2)
	// Assert
	if y != 2 {
		t.Errorf("y = %d", y)
	}
}

func Test_bbbbbbbb_ReturnInAssert(t *testing.T) {
	// Arrange
	s := "2"
	// Act
	y, err := strconv.Atoi(s)
	// Assert
	if err != nil {
		t.Errorf("Atoi(%q): %v", s, err)
		return
	}
	if y != 2 {
		t.Errorf("y = %d", y)
	}
}

func Test_cccccccc_ContinueOutsideCases(t *testing.T) {
	for _, n := range []int{1, 2} {
		if n > 1 {
			continue
		}
		t.Run("case", func(t *testing.T) {
			// Arrange
			x := n
			// Act
			y := x + 1
			// Assert
			if y == 2 {
				return
			}
			t.Errorf("y = %d", y)
		})
	}
}

func Test_dddddddd_ReturnInLiteralOfCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		x := 1
		ran := false
		mark := func() {
			if x > 0 {
				ran = true
				return
			}
		}
		mark()
		// Act
		y := x + 1
		// Assert
		if !ran || y != 2 {
			t.Errorf("ran %v, y = %d", ran, y)
		}
	})
}
