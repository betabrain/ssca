package writes

import "testing"

var kept *testing.T

func Test_aaaaaaaa_Assigned(t *testing.T) {
	// Arrange
	t = &testing.T{}
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_bbbbbbbb_AssignedByARange(t *testing.T) {
	// Arrange
	for _, t = range []*testing.T{new(testing.T)} {
	}
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_cccccccc_AddressTaken(t *testing.T) {
	// Arrange
	p := &t
	*p = new(testing.T)
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_dddddddd_RedeclaredInACase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		t, ok := new(testing.T), false

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}

func Test_eeeeeeee_BoundNameAssigned(t *testing.T) {
	// Arrange
	var tb testing.TB = t
	var ok bool
	tb, ok = new(testing.T), false

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		tb.Errorf("not ok")
	}
}

func Test_ffffffff_AnotherTestingVarAssigned(t *testing.T) {
	// Arrange
	kept = t
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_gggggggg_BoundNotWritten(t *testing.T) {
	// Arrange
	tb := testing.TB(t)
	var also testing.TB = t
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		tb.Errorf("not ok")
		also.Errorf("not ok")
	}
}

func Test_hhhhhhhh_Shadowed(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		t.Helper()
		var ok bool

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	})
}
