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
