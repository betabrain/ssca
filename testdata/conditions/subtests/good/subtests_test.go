package subtests

import "testing"

func Test_aaaaaaaa_Sequential(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		if y != 2 {
			t.Fatal(y)
		}
	})
	t.Run("second", func(t *testing.T) {
		// Arrange: nothing to arrange
		// Act
		y := 2
		// Assert
		if y != 2 {
			t.Fatal(y)
		}
	})
}

func Test_bbbbbbbb_Nested(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		// Arrange
		x := 1
		// Act
		y := x + 1
		// Assert
		t.Run("inner", func(t *testing.T) {
			if y != 2 {
				t.Fatal(y)
			}
		})
	})
}

// runner has a Run of its own, which is not testing's.
type runner struct{}

func (runner) Run(name string, f func() int) int { return len(name) + f() }

func Test_cccccccc_OtherRun(t *testing.T) {
	// Arrange
	r := runner{}
	// Act
	got := r.Run("x", func() int { return 1 })
	// Assert
	if got != 2 {
		t.Fatal(got)
	}
}

func Fuzz_dddddddd_Fuzz(f *testing.F) {
	f.Add(1)
	f.Fuzz(func(t *testing.T, n int) {
		// Arrange
		want := n + n
		// Act
		got := n * 2
		// Assert
		if got != want {
			t.Fatal(got)
		}
	})
}
