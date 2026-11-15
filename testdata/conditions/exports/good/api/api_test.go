package api

// TestOnly is exported, but by a test file.
const TestOnly = 2

// Helper is exported, but by a test file.
func Helper() Store { return open() }
