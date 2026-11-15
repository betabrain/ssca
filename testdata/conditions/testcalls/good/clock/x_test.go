package clock_test

import (
	"slices"
	"testing"
)

func Test_cccccccc_Compares(t *testing.T) {
	if !slices.Equal([]int{1}, []int{1}) {
		t.Error("differs")
	}
}
