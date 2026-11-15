package clock

import (
	"os"
	"testing"
	"time"
)

func Test_aaaaaaaa_Sleeps(t *testing.T) {
	time.Sleep(time.Millisecond)
}

func Test_bbbbbbbb_Sets(t *testing.T) {
	t.Run("case", func(t *testing.T) {
		_ = os.Setenv("CLOCK", "fixed")
	})
}

func scratch() string { return os.TempDir() }
