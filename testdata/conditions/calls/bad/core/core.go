package core

import (
	"os"
	"strings"
	clock "time"
)

// Run uses everything forbidden.
func Run() string {
	now := clock.Now
	_ = now
	if os.Getenv("X") == "" {
		panic("no X")
	}
	var b strings.Builder
	b.Reset()
	return b.String()
}
