package core

import "testing"

func TestRun(t *testing.T) {
	// Arrange: nothing, Run takes no input.

	// Act
	got := Run()

	// Assert
	if got != 0 {
		t.Errorf("Run() = %d, want 0", got)
	}
}
