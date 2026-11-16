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
	_ = fmt.Sprint(named{t})
}

func Test_bbbbbbbb_ThroughAReceiver(t *testing.T) {
	need(t).Close()
}

func Test_cccccccc_ThroughAVarOfTwo(t *testing.T) {
	first(t)
}

func Test_dddddddd_ThroughAnInterface(t *testing.T) {
	var n needer = env{}
	n.Need()
}

func Test_eeeeeeee_ThroughTestingTB(t *testing.T) {
	var tb testing.TB = t
	tb.Helper()
}
