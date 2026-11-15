package a

import (
	"testing"

	"across/fixture"
	"across/internal/testenv"
)

func Test_aaaaaaaa_Direct(t *testing.T) {
	testenv.Need(t)
}

func Test_bbbbbbbb_Method(t *testing.T) {
	testenv.Env{}.Require(t)
}

func Test_cccccccc_Through(t *testing.T) {
	fixture.Setup(t)
}
