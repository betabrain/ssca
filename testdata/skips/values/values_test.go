package values

import "testing"

func Test_aaaaaaaa_MethodValue(t *testing.T) {
	// Arrange
	skip := t.Skip

	// Act
	skip("no tool")

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_bbbbbbbb_SkipNowValue(t *testing.T) {
	// Arrange
	f := t.SkipNow

	// Act
	f()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_cccccccc_PassedValue(t *testing.T) {
	// Arrange: nothing, the skip is passed as it is.

	// Act
	call(t.SkipNow)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_dddddddd_HelperValue(t *testing.T) {
	// Arrange
	need := requireTool

	// Act
	need(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_eeeeeeee_ReturnedValue(t *testing.T) {
	// Arrange: nothing, the helper returns the skip.

	// Act
	later(t)()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_ffffffff_NoSkip(t *testing.T) {
	// Arrange: nothing, the test only logs.

	// Act
	t.Log("a value of Log is no skip")

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func call(f func()) { f() }

func requireTool(tb testing.TB) {
	tb.Skipf("no %s", "tool")
}

func later(tb testing.TB) func() {
	return tb.SkipNow
}
