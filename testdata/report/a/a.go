package a

import (
	"os"
	"time"
)

// Run reads the arguments and the clock.
func Run() { _, _ = os.Args, time.Now() }
