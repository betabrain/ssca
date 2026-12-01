package markers

import "testing"

func Test_aaaaaaaa_Plain(t *testing.T) {
	// given
	x := 1
	// when
	y := x + 1
	// then
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_bbbbbbbb_Notes(t *testing.T) {
	// given: a store, with nothing in it
	// whenever is a word, not a marker, and so are thence and givens.
	// when
	y := 2
	// then: the value
	if y != 2 {
		t.Fatal(y)
	}
}

func Test_cccccccc_Cases(t *testing.T) {
	for _, tc := range []struct{ in, want int }{{1, 2}, {2, 3}} {
		t.Run("case", func(t *testing.T) {
			// given
			in := tc.in
			// when
			got := in + 1
			// then
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func Fuzz_dddddddd_Cases(f *testing.F) {
	f.Add(1)
	f.Fuzz(func(t *testing.T, n int) {
		// given
		want := n
		// when
		got := n * 1
		// then
		if got != want {
			t.Fatal(got)
		}
	})
}
