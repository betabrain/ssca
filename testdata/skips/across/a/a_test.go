package a

import (
	"testing"

	"across/fixture"
	"across/internal/testenv"
)

func Test_aaaaaaaa_Direct(t *testing.T) {
	// Arrange: nothing, the test needs the tool.

	// Act
	testenv.Need(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_bbbbbbbb_Method(t *testing.T) {
	// Arrange: nothing, the test needs the tool.

	// Act
	testenv.Env{}.Require(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}

func Test_cccccccc_Through(t *testing.T) {
	// Arrange: nothing, the fixture needs the tool.

	// Act
	fixture.Setup(t)

	// Assert
	if t.Failed() {
		t.Error("failed")
	}
}
