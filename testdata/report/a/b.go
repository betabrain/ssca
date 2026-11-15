package a

import "os"

// Name is the program's name.
func Name() string { return os.Args[0] }
