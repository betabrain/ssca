package values

import "testing"

func Test_aaaaaaaa_MethodValue(t *testing.T) {
	skip := t.Skip
	skip("no tool")
}

func Test_bbbbbbbb_SkipNowValue(t *testing.T) {
	f := t.SkipNow
	f()
}

func Test_cccccccc_PassedValue(t *testing.T) {
	call(t.SkipNow)
}

func Test_dddddddd_HelperValue(t *testing.T) {
	need := requireTool
	need(t)
}

func Test_eeeeeeee_ReturnedValue(t *testing.T) {
	later(t)()
}

func Test_ffffffff_NoSkip(t *testing.T) {
	t.Log("a value of Log is no skip")
}

func call(f func()) { f() }

func requireTool(tb testing.TB) {
	tb.Skipf("no %s", "tool")
}

func later(tb testing.TB) func() {
	return tb.SkipNow
}
