package a_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"thirdparty"
)

func TestSum(t *testing.T) { require.Equal(t, 3, a.Sum(1, 2)) }
