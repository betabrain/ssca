package assert

import "testing"

func Test_aaaaaaaa_Empty(t *testing.T) {
	// given
	x := 1
	// when
	y := x + 1
	// then
	_ = y
}

func Test_bbbbbbbb_HollowCase(t *testing.T) {
	t.Run("one", func(t *testing.T) {
		// given
		x := 1
		// when
		y := x + 1
		// then
		t.Log(y)
	})
}

func Test_cccccccc_EarlyReturn(t *testing.T) {
	// given
	x := 1
	if x == 1 {
		return
	}
	// when
	y := x + 1
	// then
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_dddddddd_OuterReturn(t *testing.T) {
	t.Run("one", func(t *testing.T) {
		// given
		x := 1
		// when
		y := x + 1
		// then
		if y != 2 {
			t.Fatal(y)
		}
	})
	return
}

func Test_eeeeeeee_Goto(t *testing.T) {
	// given
	x := 1
	// when
	y := x + 1
	// then
	if y != 2 {
		goto fail
	}
	return
fail:
	t.Fatal(y)
}

func Test_ffffffff_DeferredRecover(t *testing.T) {
	// given
	defer recover()
	x := 1
	// when
	y := x + 1
	// then
	if y != 2 {
		t.Fatal(y)
	}
}

// calm recovers where no defer stands, so that a test can defer it.
func calm() { recover() }

func Test_gggggggg_DefersAHelper(t *testing.T) {
	// given
	defer calm()
	x := 1
	// when
	y := x + 1
	// then
	if y != 2 {
		t.Fatal(y)
	}
}
