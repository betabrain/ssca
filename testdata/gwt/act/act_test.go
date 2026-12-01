package act

import "testing"

func Test_aaaaaaaa_Two(t *testing.T) {
	// given
	x := 1
	// when
	y := x + 1
	z := y + 1
	// then
	if z != 3 {
		t.Fatal(z)
	}
}

func Test_bbbbbbbb_None(t *testing.T) {
	// given
	x := 1
	// when
	// then
	if x != 1 {
		t.Fatal(x)
	}
}

func Test_cccccccc_Loop(t *testing.T) {
	// given
	n := 0
	// when
	for range 3 {
		n += 1
	}
	// then
	if n != 3 {
		t.Fatal(n)
	}
}

func Test_dddddddd_Literal(t *testing.T) {
	// given
	n := 0
	// when
	n = func() int { return n + 1 }()
	// then
	if n != 1 {
		t.Fatal(n)
	}
}

func Test_eeeeeeee_Increment(t *testing.T) {
	for _, tc := range []int{1} {
		t.Run("one", func(t *testing.T) {
			// given
			x := tc
			// when
			x++
			// then
			if x != 2 {
				t.Fatal(x)
			}
		})
	}
}

func Test_ffffffff_WhenInLoop(t *testing.T) {
	// given
	n := 0
	for range 1 {
		// when
		n = 1
	}
	// then
	if n != 1 {
		t.Fatal(n)
	}
}

func Test_gggggggg_ThenInBlock(t *testing.T) {
	// given
	n := 0
	// when
	n = 1
	{
		// then
		if n != 1 {
			t.Fatal(n)
		}
	}
}
