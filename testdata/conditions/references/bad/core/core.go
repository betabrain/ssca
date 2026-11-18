package core

import (
	"os"
	"time"

	"references/lib"
)

// Args reads the arguments and a configuration.
func Args() []string {
	args := os.Args
	c := lib.Config{Port: lib.Limit}
	c.Port++
	o := other{Port: 1}
	return append(args, c.Host, string(rune(o.Port)))
}

// Wait waits as long as the limit says.
func Wait() time.Duration { return time.Duration(lib.Limit) }

// Later takes Default as a value, and reads a promoted Port.
func Later() func() lib.Config {
	var o lib.Outer
	_ = o.Port
	return lib.Default
}

// other has a field of the name Port, which is not lib.Config's.
type other struct{ Port int }

func local() int {
	Args := 2
	return Args
}
