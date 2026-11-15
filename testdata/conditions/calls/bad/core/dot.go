package core

import . "os"

// Lookup reads the environment through a dot import.
func Lookup() string { return Getenv("Y") }
