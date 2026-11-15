package table

import "testing"

func Test_bbbbbbbb_AllInside(t *testing.T) {
	cases := []int{1, 2}
	for _, c := range cases {
		t.Run("case", func(t *testing.T) {
			// Arrange
			want := c + c
			// Act
			got := c * 2
			// Assert
			if got != want {
				t.Fatal(got)
			}
		})
	}
}

func Fuzz_cccccccc_Inside(f *testing.F) {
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
