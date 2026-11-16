package load

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// importPathError says why go rejects path as an import path, as module.CheckImportPath of
// golang.org/x/mod does, which the go command applies to every import before it looks for the
// package: nil when go accepts it. An element of path may not be empty, ".", "..", or end in a dot,
// and holds only ASCII letters and digits and -._~+.
func importPathError(path string) error {
	if err := checkImportPath(path); err != nil {
		return fmt.Errorf("malformed import path %q: %w", path, err)
	}
	return nil
}

// checkImportPath says what is wrong with path as an import path, as checkPath of
// golang.org/x/mod/module does for an import path.
func checkImportPath(path string) error {
	switch {
	case !utf8.ValidString(path):
		return errors.New("invalid UTF-8")
	case path == "":
		return errors.New("empty string")
	case path[0] == '-':
		return errors.New("leading dash")
	case strings.Contains(path, "//"):
		return errors.New("double slash")
	case path[len(path)-1] == '/':
		return errors.New("trailing slash")
	}
	for _, elem := range strings.Split(path, "/") {
		if err := checkElement(elem); err != nil {
			return err
		}
	}
	return nil
}

// checkElement checks one element of an import path.
func checkElement(elem string) error {
	switch {
	case elem == "":
		return errors.New("empty path element")
	case strings.Count(elem, ".") == len(elem):
		return fmt.Errorf("invalid path element %q", elem)
	case elem[len(elem)-1] == '.':
		return errors.New("trailing dot in path element")
	}
	if i := strings.IndexFunc(elem, func(r rune) bool { return !importPathRune(r) }); i >= 0 {
		r, _ := utf8.DecodeRuneInString(elem[i:])
		return fmt.Errorf("invalid char %q", r)
	}
	short, _, _ := strings.Cut(elem, ".")
	for _, bad := range windowsReserved() {
		if strings.EqualFold(bad, short) {
			return fmt.Errorf("%q disallowed as path element component on Windows", short)
		}
	}
	// A Windows short name ends in a tilde and digits.
	if tilde := strings.LastIndexByte(short, '~'); tilde >= 0 && tilde < len(short)-1 &&
		strings.Trim(short[tilde+1:], "0123456789") == "" {
		return errors.New("trailing tilde and digits in path element")
	}
	return nil
}

// importPathRune reports whether r may appear in an element of an import path.
func importPathRune(r rune) bool {
	return r == '-' || r == '.' || r == '_' || r == '~' || r == '+' ||
		'0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z'
}

// windowsReserved are the names Windows reserves for devices, which no path element may take.
func windowsReserved() []string {
	return []string{
		"CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
	}
}
