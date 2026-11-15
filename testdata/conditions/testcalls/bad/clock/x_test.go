package clock_test

import (
	deep "reflect"
	"testing"
)

func Test_cccccccc_Compares(t *testing.T) {
	if !deep.DeepEqual([]int{1}, []int{1}) {
		t.Error("differs")
	}
}
