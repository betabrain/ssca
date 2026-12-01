package markers

import "testing"

func Test_aaaaaaaa_Missing(t *testing.T) {
	// given
	x := 1
	// then
	if x != 1 {
		t.Fatal(x)
	}
}

func Test_bbbbbbbb_Twice(t *testing.T) {
	// given
	// given
	// when
	_ = len("a")
	// then
	if len("a") != 1 {
		t.Error("len")
	}
}

func Test_cccccccc_Order(t *testing.T) {
	// when
	_ = len("a")
	// given
	// then
	if len("a") != 1 {
		t.Error("len")
	}
}

func Test_dddddddd_None(t *testing.T) {}

func Test_eeeeeeee_Late(t *testing.T) {
	// given
	// then
	if len("a") != 1 {
		t.Error("len")
	}
	// when
	_ = len("a")
}

func Test_ffffffff_Outside(t *testing.T) {
	// given
	want := 1
	t.Run("one", func(t *testing.T) {
		// when
		got := len("a")
		// then
		if got != want {
			t.Fatal(got)
		}
	})
}

func Test_gggggggg_SecondUnmarked(t *testing.T) {
	t.Run("first", func(t *testing.T) {
		// given
		want := 1
		// when
		got := len("a")
		// then
		if got != want {
			t.Fatal(got)
		}
	})
	t.Run("second", func(t *testing.T) {
		if len("a") != 1 {
			t.Fatal("len")
		}
	})
}

func Test_hhhhhhhh_Capitalised(t *testing.T) {
	// Given
	want := 1
	// When
	got := len("a")
	// Then
	if got != want {
		t.Fatal(got)
	}
}

func Test_iiiiiiii_CapitalisedCase(t *testing.T) {
	// Given
	want := 1
	// When
	// Then
	t.Run("one", func(t *testing.T) {
		if len("a") != want {
			t.Fatal("len")
		}
	})
}
