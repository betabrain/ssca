package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSum(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := Sum(1, 2)

	// Assert
	assert.Equal(t, 3, got)
}
