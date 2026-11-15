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
