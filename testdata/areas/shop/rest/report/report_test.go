package report_test

import (
	"testing"

	"shop/report"
)

func TestCount(t *testing.T) {
	// Arrange: nothing — no order

	// Act
	n := report.Count(nil)

	// Assert
	if n != 1 {
		t.Errorf("Count(nil) = %d, want 1", n)
	}
}
