package clock

import (
	"testing"
	"time"
)

// Sleep is a local function of the same name as time.Sleep.
func Sleep(time.Duration) {}

func Test_aaaaaaaa_Waits(t *testing.T) {
	Sleep(time.Millisecond)
}

func Test_bbbbbbbb_Sets(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		t.Setenv("CLOCK", "fixed")
	})
}

func scratch(t *testing.T) string { return t.TempDir() }
