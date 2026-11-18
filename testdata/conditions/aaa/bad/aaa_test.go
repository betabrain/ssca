package aaa

import "testing"

func Test_aaaaaaaa_Missing(t *testing.T) {
	// Arrange
	x := 1
	// Assert
	if x != 1 {
		t.Fatal(x)
	}
}

func Test_bbbbbbbb_Twice(t *testing.T) {
	// Arrange
	// Arrange
	// Act
	_ = len("a")
	// Assert
	if len("a") != 1 {
		t.Error("len")
	}
}

func Test_cccccccc_Order(t *testing.T) {
	// Act
	_ = len("a")
	// Arrange
	// Assert
	if len("a") != 1 {
		t.Error("len")
	}
}

func Test_dddddddd_None(t *testing.T) {}

func Test_eeeeeeee_Late(t *testing.T) {
	// Arrange
	// Assert
	if len("a") != 1 {
		t.Error("len")
	}
	// Act
	_ = len("a")
}
