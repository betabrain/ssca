package p_test

import (
	"testing"

	"testcycle/q"
)

func TestQ(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := q.Q()

	// Assert
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}
