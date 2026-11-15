package subtests

import "testing"

func Test_aaaaaaaa_SecondUnmarked(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	t.Run("second", func(t *testing.T) {
		t.Log("no markers")
	})
}

func Test_bbbbbbbb_Twice(t *testing.T) {
	t.Run("only", func(t *testing.T) {
		// Arrange
		// Act
		// Act
		// Assert
	})
}

func Test_cccccccc_Order(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	t.Run("second", func(t *testing.T) {
		// Act
		// Arrange
		// Assert
	})
}

func Test_dddddddd_NestedSplit(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		// Arrange
		t.Run("inner", func(t *testing.T) {
			// Act
			// Assert
		})
		t.Run("again", func(t *testing.T) {
			// Act
			// Assert
		})
	})
}

func Fuzz_eeeeeeee_Missing(f *testing.F) {
	f.Add(1)
	f.Fuzz(func(t *testing.T, n int) {
		// Act
		got := n * 2
		// Assert
		if got != n+n {
			t.Fatal(got)
		}
	})
}
