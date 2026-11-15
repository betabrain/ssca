package a

import "time"

// Wait measures the time from now to now: two uses on one line, the later one first by name.
func Wait() { _ = time.Since(time.Now()) }
