package parse

import "errors"

// errEmpty is what MustParse returns for an empty string.
var errEmpty = errors.New("empty")

// MustParse returns an error on an empty string.
func MustParse(s string) (int, error) {
	if s == "" {
		return 0, errEmpty
	}
	return len(s), nil
}

// Parse returns the length of s.
func Parse(s string) int { return len(s) }

func fail() { panic("fail") }
