package skip

import "testing"

func Test_aaaaaaaa_Direct(t *testing.T) {
	// Arrange
	t.Skip("no reason to run")

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Test_bbbbbbbb_Formatted(t *testing.T) {
	// Arrange
	t.Skipf("skipped %d", 1)

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Test_cccccccc_ThroughHelpers(t *testing.T) {
	// Arrange
	needTool(t)

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Test_dddddddd_SameHelper(t *testing.T) {
	// Arrange
	needTool(t)

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func Test_eeeeeeee_InCase(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		t.SkipNow()

		// Act
		got := len("a")

		// Assert
		if got != 1 {
			t.Errorf("got %d, want 1", got)
		}
	})
}

func Test_ffffffff_Method(t *testing.T) {
	// Arrange
	fixture{tb: t}.need()

	// Act
	got := len("a")

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

// needTool skips through another helper.
func needTool(t *testing.T) { requireIt(t) }

// requireIt skips by its testing.TB.
func requireIt(tb testing.TB) { tb.Skip("tool missing") }

// fixture skips in a method.
type fixture struct{ tb testing.TB }

func (f fixture) need() { f.tb.Skip("method") }
