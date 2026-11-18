package clock_test

import (
	"slices"
	"testing"
)

func Test_cccccccc_Compares(t *testing.T) {
	// Arrange
	want := []int{1}

	// Act
	same := slices.Equal([]int{1}, want)

	// Assert
	if !same {
		t.Error("differs")
	}
}
