package recovers

import (
	"testing"

	"hollow/recovers/stop"
)

func Test_nnnnnnnn_ThroughAnImportedPackage(t *testing.T) {
	// Arrange
	defer stop.Stop()
	var ok bool

	// Act
	ok = t.Name() == ""

	// Assert
	if !ok {
		t.Errorf("not ok")
	}
}
