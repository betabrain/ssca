package clock

import (
	"testing"
	"time"
)

// Sleep is a local function of the same name as time.Sleep.
func Sleep(time.Duration) {}

func Test_aaaaaaaa_Waits(t *testing.T) {
	// Arrange: nothing, the test waits.

	// Act
	Sleep(time.Millisecond)

	// Assert
	if t.Failed() {
		t.Error("the wait failed the test")
	}
}

func Test_bbbbbbbb_Sets(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		// Arrange
		want := "fixed"

		// Act
		t.Setenv("CLOCK", want)

		// Assert
		if t.Failed() {
			t.Error("Setenv failed the test")
		}
	})
}

func scratch(t *testing.T) string { return t.TempDir() }
