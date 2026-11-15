package act

import "testing"

func double(n int) int { return 2 * n }

func apply(f func(int) int, n int) int { return f(n) }

func add(to *[]int, n int) { *to = append(*to, n) }

func Test_aaaaaaaa_Assignment(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := double(x)
	// Assert
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_bbbbbbbb_Call(t *testing.T) {
	// Arrange
	var got []int
	// Act
	add(&got, 1)
	// Assert
	if len(got) != 1 {
		t.Fatal(got)
	}
}

func Test_cccccccc_VarDeclaration(t *testing.T) {
	// Arrange: nothing
	// Act
	var y = double(2)
	// Assert
	if y != 4 {
		t.Fatal(y)
	}
}

func Test_dddddddd_LiteralArgument(t *testing.T) {
	// Arrange: nothing
	// Act: a literal passed to the call is not a call of it
	y := apply(func(n int) int { return n + 1 }, 1)
	// Assert
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_eeeeeeee_Cases(t *testing.T) {
	for _, tc := range []int{1, 2} {
		t.Run("case", func(t *testing.T) {
			// Arrange
			x := tc
			// Act
			y := double(x)
			// Assert
			if y != 2*tc {
				t.Fatal(y)
			}
		})
	}
}
