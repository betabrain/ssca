package helpers

import "testing"

func run(t *testing.T, name string, f func(t *testing.T)) {
	t.Helper()
	t.Run(name, f)
}

func wrapped(t *testing.T, f func(*testing.T)) {
	t.Run("wrapped", func(t *testing.T) {
		t.Parallel()
		f(t)
	})
}

func through(t *testing.T, f func(*testing.T)) { run(t, "through", f) }

func direct(t *testing.T, f func(*testing.T)) { f(t) }

type suite struct{}

func (suite) each(t *testing.T, f func(*testing.T)) { t.Run("each", f) }

func Test_aaaaaaaa_Helpers(t *testing.T) {
	run(t, "one", func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	wrapped(t, func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	through(t, func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	suite{}.each(t, func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
}

func Test_bbbbbbbb_HelperCaseMissesAMarker(t *testing.T) {
	run(t, "one", func(t *testing.T) {
		// Arrange
		// Act
	})
}

func Test_cccccccc_MarkerOutsideAHelperCase(t *testing.T) {
	// Arrange
	run(t, "one", func(t *testing.T) {
		// Act
		// Assert
	})
}

func Test_dddddddd_LiteralOfAHelperThatRunsNoCase(t *testing.T) {
	// Arrange
	direct(t, func(t *testing.T) {})
	// Act
	// Assert
}

func Test_eeeeeeee_RunNestedInAHelperCase(t *testing.T) {
	run(t, "outer", func(t *testing.T) {
		// Arrange
		t.Run("inner", func(t *testing.T) {})
		// Act
		// Assert
	})
}

// bodiless has no body to run a case in.
//
//go:wasmimport env bodiless
func bodiless(t *testing.T, f func(*testing.T))

func Test_gggggggg_HelperOfANonTestFile(t *testing.T) {
	runCase(t, func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
	runCase(t, func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
}

func Test_ffffffff_LiteralOfABodilessFunction(t *testing.T) {
	// Arrange
	bodiless(t, func(t *testing.T) {})
	// Act
	// Assert
}
