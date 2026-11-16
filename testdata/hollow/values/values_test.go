package values

import "testing"

// quiet is a testing.TB whose Errorf drops the failure.
type quiet struct{ testing.TB }

func (quiet) Errorf(string, ...any) {}

func check(t testing.TB, ok bool) {
	t.Helper()
	if !ok {
		t.Errorf("not ok")
	}
}

func Test_aaaaaaaa_QuietTB(t *testing.T) {
	// Arrange
	var tb testing.TB = quiet{t}
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		tb.Errorf("not ok")
	}
}

func Test_bbbbbbbb_HelperGivenAQuietTB(t *testing.T) {
	// Arrange
	var tb testing.TB = quiet{t}
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	check(tb, ok)
}

func Test_cccccccc_MethodExpressionOnAQuietTB(t *testing.T) {
	// Arrange
	var tb testing.TB = quiet{t}
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		testing.TB.Errorf(tb, "not ok")
	}
}

func Test_dddddddd_OwnValues(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		var ok bool

		// Act
		ok = t.Name() != ""

		// Assert
		check(t, ok)
	})
}

func Fuzz_eeeeeeee_OwnValue(f *testing.F) {
	f.Add("x")
	f.Fuzz(func(t *testing.T, in string) {
		// Arrange: nothing — the input

		// Act
		ok := in != ""

		// Assert
		if !ok {
			t.Errorf("empty input")
		}
	})
}

func Test_ffffffff_MethodExpression(t *testing.T) {
	// Arrange
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		(*testing.T).Errorf(t, "not ok")
	}
}

func Test_gggggggg_ConvertedToTB(t *testing.T) {
	// Arrange
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		testing.TB(t).Errorf("not ok")
	}
}

func Test_hhhhhhhh_BoundToAConversion(t *testing.T) {
	// Arrange
	var tb testing.TB = testing.TB(t)
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		tb.Errorf("not ok")
	}
}

func Fuzz_jjjjjjjj_TargetAssertsThroughItsF(f *testing.F) {
	// Arrange
	var ok bool

	// Act
	ok = f.Name() == ""

	// Assert
	if !ok {
		f.Errorf("not ok")
	}
}

func Test_kkkkkkkk_OnlyAConversion(t *testing.T) {
	// Arrange
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	_, _ = testing.TB(t), ok
}
