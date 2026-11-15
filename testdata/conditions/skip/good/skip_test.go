package skip

import "testing"

// player has a method named like testing's, which skips nothing.
type player struct{}

func (player) Skip(string) {}

func Test_aaaaaaaa_OtherSkip(t *testing.T) {
	player{}.Skip("not testing's")
	if t.Skipped() {
		t.Fatal("skipped")
	}
}

// unreached skips, but no test calls it.
func unreached(t *testing.T) { t.Skip("never reached") }
