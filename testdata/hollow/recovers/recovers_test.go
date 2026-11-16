package recovers

import "testing"

func ignore() { _ = recover() }

// catch runs f and returns what it panicked with: its recover ends catch, not the test.
func catch(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

func Test_aaaaaaaa_DeferredLiteral(t *testing.T) {
	// Arrange
	defer func() { _ = recover() }()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_bbbbbbbb_DeferredHelper(t *testing.T) {
	// Arrange
	defer ignore()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_cccccccc_DeferredRecoverItself(t *testing.T) {
	// Arrange
	defer recover()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_dddddddd_RecoverInACaughtCall(t *testing.T) {
	// Arrange
	var p any

	// Act
	p = catch(func() {})

	// Assert
	if p != nil {
		t.Errorf("caught %v", p)
	}
}

// stopper recovers in a method that a test reaches through an interface.
type stopper struct{}

func (stopper) Stop() { _ = recover() }

var stopVar = func() { _ = recover() }

// recovering returns a literal that recovers.
func recovering() func() { return func() { _ = recover() } }

func Test_eeeeeeee_ByName(t *testing.T) {
	// Arrange
	stop := func() { _ = recover() }
	defer stop()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_ffffffff_ThroughAnInterface(t *testing.T) {
	// Arrange
	var s interface{ Stop() } = stopper{}
	defer s.Stop()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_gggggggg_ThroughAVar(t *testing.T) {
	// Arrange
	defer stopVar()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_hhhhhhhh_Parenthesised(t *testing.T) {
	// Arrange
	defer (func() { _ = recover() })()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_jjjjjjjj_Returned(t *testing.T) {
	// Arrange
	defer recovering()()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_kkkkkkkk_InALiteralOfTheDeferred(t *testing.T) {
	// Arrange: the deferred literal calls no recover itself; the literal it holds does, and is not
	// deferred where it stands
	defer func() { _ = func() { _ = recover() } }()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_mmmmmmmm_NotTheBuiltin(t *testing.T) {
	// Arrange: a local function named recover
	recover := func() any { return nil }
	defer func() { _ = recover() }()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}
