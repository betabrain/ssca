package a

import "testing"

type suite struct{}

func TestMain(m *testing.M) { m.Run() }

func TestPlain(t *testing.T) {}

func Test(t *testing.T) {}

func Testlower(t *testing.T) {}

func FuzzThing(f *testing.F) {}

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

func TestÄrger(t *testing.T) {}

func Testzed(t *testing.T) {}

func Testaé(t *testing.T) {}

type T struct{}

func TestLocalT(t *T) {}

func TestPointerToError(e *error) {}

func TestPointerToSlice(t *[]int) {}
