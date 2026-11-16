package gotos

import "testing"

func Test_aaaaaaaa_GotoPastTheAssert(t *testing.T) {
	// Arrange
	var ok bool
	if t.Name() != "" {
		goto end
	}

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
end:
}

func Test_bbbbbbbb_GotoInASubtest(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		var ok bool
		if t.Name() != "" {
			goto end
		}

		// Act
		ok = t.Name() == ""

		// Assert
		if !ok {
			t.Errorf("not ok")
		}
	end:
	})
}

func Test_cccccccc_NoGoto(t *testing.T) {
	// Arrange
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}
