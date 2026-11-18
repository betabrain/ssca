package unreached

import (
	"fmt"
	"testing"
)

// named skips in the String method that fmt calls through an interface.
type named struct{ t *testing.T }

func (n named) String() string { n.t.SkipNow(); return n.t.Name() }

// need skips, and returns what its caller closes.
func need(t *testing.T) closer { t.Skip("no tool"); return closer{} }

type closer struct{}

func (closer) Close() {}

// first and second are given by one call, whose first value skips.
var first, second = pair()

func pair() (func(testing.TB), int) { return func(tb testing.TB) { tb.Skip("no tool") }, 2 }

// Need is a plain function of the name of needer's method.
func Need(t *testing.T) { t.Skip("plain") }

type needer interface{ Need() }

type env struct{}

func (env) Need() {}

// helper has a method of the name of testing.TB's Helper.
type helper struct{ t *testing.T }

func (h helper) Helper() { h.t.Skip("helper") }

func Test_aaaaaaaa_ThroughAStringer(t *testing.T) {
	// Arrange: nothing, fmt calls the String method.

	// Act
	got := fmt.Sprint(named{t})

	// Assert
	if got == "" {
		t.Error("no name")
	}
}

func Test_bbbbbbbb_ThroughAReceiver(t *testing.T) {
	// Arrange: nothing, the helper needs the tool.

	// Act
	need(t).Close()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_cccccccc_ThroughAVarOfTwo(t *testing.T) {
	// Arrange: nothing, the var holds the skip.

	// Act
	first(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_dddddddd_ThroughAnInterface(t *testing.T) {
	// Arrange
	var n needer = env{}

	// Act
	n.Need()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_eeeeeeee_ThroughTestingTB(t *testing.T) {
	// Arrange
	var tb testing.TB = t

	// Act
	tb.Helper()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}
