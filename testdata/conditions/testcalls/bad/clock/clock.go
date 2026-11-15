package clock

import (
	"os"
	"time"
)

// Wait sleeps and reads the temporary directory: a non-test file is not judged.
func Wait() string {
	time.Sleep(time.Millisecond)
	return os.TempDir()
}
