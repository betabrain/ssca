package chain

import (
	"strings"
	"unicode"
)

// ValidPath reports whether path is an import path: not empty, and none of its elements empty, "."
// or "..", or holding a character that may not appear in one.
func ValidPath(path string) bool {
	if path == "" {
		return false
	}
	for _, elem := range strings.Split(path, "/") {
		if elem == "" || elem == "." || elem == ".." || strings.ContainsFunc(elem, notPathRune) {
			return false
		}
	}
	return true
}

// notPathRune reports whether r may not appear in an element of an import path.
func notPathRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-._~+", r)
}
