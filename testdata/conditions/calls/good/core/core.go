package core

import "strings"

// Clock has a Now of its own.
type Clock struct{}

// Now is not time.Now.
func (Clock) Now() int { return 0 }

func panic(string) {}

// Run calls the look-alikes.
func Run() int {
	panic("not the builtin")
	var b strings.Builder
	b.WriteString("x")
	return Clock{}.Now()
}
