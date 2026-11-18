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
	// Arrange
	var s interface{ SkipNow() } = t

	// Act
	s.SkipNow()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_bbbbbbbb_NamedInterface(t *testing.T) {
	// Arrange
	var s skipper = t

	// Act
	s.Skip("no tool")

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_cccccccc_TypeParameter(t *testing.T) {
	// Arrange: nothing, the constraint skips.

	// Act
	skipVia(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_dddddddd_ThroughAnInterfaceMethod(t *testing.T) {
	// Arrange
	var n needer = env{t}

	// Act
	n.Need()

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_eeeeeeee_OtherInterfaceMethods(t *testing.T) {
	// Arrange
	var n interface{ Name() string } = t

	// Act
	got := n.Name()

	// Assert
	if got == "" {
		t.Error("no name")
	}
}
