package clock_test

import (
	deep "reflect"
	"testing"
)

func Test_cccccccc_Compares(t *testing.T) {
	// Arrange
	want := []int{1}

	// Act
	same := deep.DeepEqual([]int{1}, want)

	// Assert
	if !same {
		t.Error("differs")
	}
}
