package clock

import (
	"os"
	"testing"
	"time"
)

func Test_aaaaaaaa_Sleeps(t *testing.T) {
	// Arrange: nothing, the test waits.

	// Act
	time.Sleep(time.Millisecond)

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
		err := os.Setenv("CLOCK", want)

		// Assert
		if err != nil {
			t.Error(err)
		}
	})
}

func scratch() string { return os.TempDir() }
