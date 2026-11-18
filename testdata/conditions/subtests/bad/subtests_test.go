package subtests

import "testing"

func Test_aaaaaaaa_SecondUnmarked(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// Arrange
		// Act
		_ = len("a")
		// Assert
		if len("a") != 1 {
			t.Error("len")
		}
	})
	t.Run("second", func(t *testing.T) {
		t.Log("no markers")
	})
}

func Test_bbbbbbbb_Twice(t *testing.T) {
	t.Run("only", func(t *testing.T) {
		// Arrange
		// Act
		_ = len("a")
		// Act
		_ = len("a")
		// Assert
		if len("a") != 1 {
			t.Error("len")
		}
	})
}

func Test_cccccccc_Order(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// Arrange
		// Act
		_ = len("a")
		// Assert
		if len("a") != 1 {
			t.Error("len")
		}
	})
	t.Run("second", func(t *testing.T) {
		// Act
		_ = len("a")
		// Arrange
		// Assert
		if len("a") != 1 {
			t.Error("len")
		}
	})
}

func Test_dddddddd_NestedSplit(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		// Arrange
		t.Run("inner", func(t *testing.T) {
			// Act
			_ = len("a")
			// Assert
			if len("a") != 1 {
				t.Error("len")
			}
		})
		t.Run("again", func(t *testing.T) {
			// Act
			_ = len("a")
			// Assert
			if len("a") != 1 {
				t.Error("len")
			}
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
