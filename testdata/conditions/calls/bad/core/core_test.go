package core

import (
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	// Arrange
	start := time.Now()

	// Act
	got := Run()

	// Assert
	if got != "" || start.IsZero() {
		t.Errorf("Run() = %q, want \"\"", got)
	}
}
