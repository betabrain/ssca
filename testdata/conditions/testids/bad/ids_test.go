package ids

import "testing"

func TestPlain(t *testing.T) {}

func Test_abcdefgh_Good(t *testing.T) {}

func Test_0bcdefgh_DigitFirst(t *testing.T) {}

func Test_abcdefgi_BadLetter(t *testing.T) {}

func Test_abcdefg_Short(t *testing.T) {}

func Test_abcdefgh_lowerSlug(t *testing.T) {}

func Test_abcdefgh(t *testing.T) {}

func FuzzPlain(f *testing.F) {}

func Fuzz_abcdefgh_Fine(f *testing.F) {}
