package parse

// MustParse panics on an empty string, and on a long one in a function literal.
func MustParse(s string) int {
	if s == "" {
		panic("empty")
	}
	check := func() {
		if len(s) > 9 {
			panic("long")
		}
	}
	check()
	return len(s)
}

// Parse returns the length of s.
func Parse(s string) int { return len(s) }

func fail() { panic("fail") }
