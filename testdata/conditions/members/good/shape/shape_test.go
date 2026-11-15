package shape

// Extra is exported, but by a test file.
func (b Box) Extra() int { return b.Area() }
