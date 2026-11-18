package core

import "references/lib"

// Args returns a configuration's host.
func Args() []string {
	c := lib.Config{Host: "h"}
	o := other{Port: 1}
	o.Port++
	return []string{c.Host, string(rune(o.Port))}
}

// other has a field of the name Port, which is not lib.Config's.
type other struct{ Port int }

func local() int {
	Args := 2
	return Args
}

// Wait waits for nothing.
func Wait() int { return 0 }
