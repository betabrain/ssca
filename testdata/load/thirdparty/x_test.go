package a_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"thirdparty"
)

func TestSum(t *testing.T) {
	// Arrange: nothing, the input is a literal.

	// Act
	got := a.Sum(1, 2)

	// Assert
	require.Equal(t, 3, got)
}
