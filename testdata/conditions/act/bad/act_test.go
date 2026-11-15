package act

import "testing"

func Test_aaaaaaaa_Two(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	z := y + 1
	// Assert
	if z != 3 {
		t.Fatal(z)
	}
}

func Test_bbbbbbbb_None(t *testing.T) {
	// Arrange
	x := 1
	// Act
	// Assert
	if x != 1 {
		t.Fatal(x)
	}
}

func Test_cccccccc_Loop(t *testing.T) {
	// Arrange
	n := 0
	// Act
	for range 3 {
		n += 1
	}
	// Assert
	if n != 3 {
		t.Fatal(n)
	}
}

func Test_dddddddd_Branch(t *testing.T) {
	// Arrange
	n := 0
	// Act
	if n == 0 {
		n = 1
	}
	// Assert
	if n != 1 {
		t.Fatal(n)
	}
}

func Test_eeeeeeee_Literal(t *testing.T) {
	// Arrange
	n := 0
	// Act
	n = func() int { return n + 1 }()
	// Assert
	if n != 1 {
		t.Fatal(n)
	}
}

func Test_ffffffff_Increment(t *testing.T) {
	for _, tc := range []int{1} {
		t.Run("one", func(t *testing.T) {
			// Arrange
			x := tc
			// Act
			x++
			// Assert
			if x != 2 {
				t.Fatal(x)
			}
		})
	}
}

func Test_gggggggg_NoMarkers(t *testing.T) {
	t.Log("no phases")
}

func Test_hhhhhhhh_LiteralInArgument(t *testing.T) {
	// Arrange
	n := 0
	// Act
	n = add(func() int { return n }())
	// Assert
	if n != 1 {
		t.Fatal(n)
	}
}

func Test_jjjjjjjj_ActInLoop(t *testing.T) {
	// Arrange
	n := 0
	for range 3 {
		// Act
		n = add(n)
	}
	// Assert
	if n != 3 {
		t.Fatal(n)
	}
}

func Test_kkkkkkkk_AssertInBlock(t *testing.T) {
	// Arrange
	n := 0
	// Act
	n = add(n)
	{
		// Assert
		if n != 1 {
			t.Fatal(n)
		}
	}
}
