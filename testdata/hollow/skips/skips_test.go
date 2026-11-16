package skips

import "testing"

// needer is a capability whose implementation skips.
type needer interface{ Need() }

type env struct{ t *testing.T }

func (e env) Need() { e.t.SkipNow() }

type skipper interface{ Skip(args ...any) }

type skipfer interface{ Skipf(string, ...any) }

func skipVia[T skipfer](t T) { t.Skipf("no %s", "tool") }

func Test_aaaaaaaa_AnonymousInterface(t *testing.T) {
	var s interface{ SkipNow() } = t
	s.SkipNow()
}

func Test_bbbbbbbb_NamedInterface(t *testing.T) {
	var s skipper = t
	s.Skip("no tool")
}

func Test_cccccccc_TypeParameter(t *testing.T) {
	skipVia(t)
}

func Test_dddddddd_ThroughAnInterfaceMethod(t *testing.T) {
	var n needer = env{t}
	n.Need()
}

func Test_eeeeeeee_OtherInterfaceMethods(t *testing.T) {
	var n interface{ Name() string } = t
	_ = n.Name()
}
