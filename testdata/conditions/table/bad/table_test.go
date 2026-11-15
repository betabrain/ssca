package table

import "testing"

func Test_aaaaaaaa_ActOutside(t *testing.T) {
	// Arrange
	cases := []int{1}
	for _, c := range cases {
		// Act
		got := c
		t.Run("case", func(t *testing.T) {
			// Assert
			if got != c {
				t.Fatal(got)
			}
		})
	}
}

func Fuzz_bbbbbbbb_AssertOutside(f *testing.F) {
	// Arrange
	f.Add(1)
	seen := 0
	f.Fuzz(func(t *testing.T, n int) {
		// Act
		seen = n
	})
	// Assert
	_ = seen
}

func Test_cccccccc_ArrangeOutside(t *testing.T) {
	// Arrange
	cases := []int{1, 2}
	for _, c := range cases {
		t.Run("case", func(t *testing.T) {
			// Act
			got := c * 2
			// Assert
			if got != c+c {
				t.Fatal(got)
			}
		})
	}
}
