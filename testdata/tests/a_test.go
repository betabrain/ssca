package a

import "testing"

type suite struct{}

func TestMain(m *testing.M) { m.Run() }

func TestPlain(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Test(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Testlower(t *testing.T) {}

func FuzzThing(f *testing.F) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		f.Errorf("got %d, want 1", got)
	}
}

func BenchmarkThing(b *testing.B) {}

func ExampleThing() {}

func TestWrongParam(n int) {}

func helper(t *testing.T) {}

func (suite) TestMethod(t *testing.T) {}

func TestTwoParams(t *testing.T, n int) {}

func TestResult(t *testing.T) error { return nil }

func TestGeneric[P any](t *testing.T) {}

func TestValue(t testing.T) {}

func FuzzWrongParam(t *testing.T) {}

func TestÄrger(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Testzed(t *testing.T) {}

func Testaé(t *testing.T) {}

type T struct{}

func TestLocalT(t *T) {}

func TestPointerToError(e *error) {}

func TestPointerToSlice(t *[]int) {}
