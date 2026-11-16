package stop

// again recovers in a test file, which the binary of another package's tests does not hold.
func again() { _ = recover() }
