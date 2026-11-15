package skip

import "testing"

func Test_aaaaaaaa_Direct(t *testing.T) {
	t.Skip("no reason to run")
}

func Test_bbbbbbbb_Formatted(t *testing.T) {
	t.Skipf("skipped %d", 1)
}

func Test_cccccccc_ThroughHelpers(t *testing.T) {
	needTool(t)
}

func Test_dddddddd_SameHelper(t *testing.T) {
	needTool(t)
}

func Test_eeeeeeee_InCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		t.SkipNow()
	})
}

func Test_ffffffff_Method(t *testing.T) {
	fixture{tb: t}.need()
}

// needTool skips through another helper.
func needTool(t *testing.T) { requireIt(t) }

// requireIt skips by its testing.TB.
func requireIt(tb testing.TB) { tb.Skip("tool missing") }

// fixture skips in a method.
type fixture struct{ tb testing.TB }

func (f fixture) need() { f.tb.Skip("method") }
