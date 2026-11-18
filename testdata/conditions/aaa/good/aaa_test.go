package aaa

import "testing"

func Test_aaaaaaaa_Plain(t *testing.T) {
	// Arrange
	x := 1
	// Act
	y := x + 1
	// Assert
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_bbbbbbbb_Notes(t *testing.T) {
	// Arrange: nothing to arrange
	// Action is a word, not a marker.
	// Act
	y := 2
	// Assert: the value
	if y != 2 {
		t.Fatal(y)
	}
}

// runner has methods named like the testing ones, which take no case literal.
type runner struct{}

func (runner) Run(name string, f func()) { f() }

func (runner) Fuzz(f func()) { f() }

func Test_cccccccc_NoCaseLiterals(t *testing.T) {
	// Arrange: literals passed to a plain call, to t.Cleanup and to another type's Run, and a
	// subtest that is a func value, not a literal
	each := func(f func()) { f() }
	sub := func(t *testing.T) {}
	t.Cleanup(func() {})
	runner{}.Run("x", func() {})
	each(func() {})
	// Act
	ok := t.Run("named", sub)
	// Assert
	if !ok {
		t.Fatal("named failed")
	}
}

func Fuzz_dddddddd_NoCaseLiterals(f *testing.F) {
	// Arrange: literals passed to f.Cleanup and to another type's Fuzz
	f.Cleanup(func() {})
	runner{}.Fuzz(func() {})
	// Act
	f.Add(1)
	// Assert
	if f.Failed() {
		f.Fatal("failed")
	}
}
