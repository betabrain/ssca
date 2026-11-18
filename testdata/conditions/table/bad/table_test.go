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

func Test_dddddddd_RunInsideOtherCalls(t *testing.T) {
	// Arrange
	each := func(f func()) { f() }
	each(func() {
		t.Run("in a plain call's literal", func(t *testing.T) {
			// Act
			_ = len("a")
			// Assert
			if len("a") != 1 {
				t.Error("len")
			}
		})
	})
	runner{}.Report(t.Run("as an argument", func(t *testing.T) {
		// Act
		_ = len("a")
		// Assert
	}), "argument")
	runner{}.Do(func() {
		t.Run("in a method's literal", func(t *testing.T) {
			// Act
			_ = len("a")
			// Assert
			if len("a") != 1 {
				t.Error("len")
			}
		})
	})
}

// runner takes a literal that is not a case, and a result of t.Run.
type runner struct{}

func (runner) Do(f func()) { f() }

func (runner) Report(ok bool, what string) {}
