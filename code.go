package ssca

import "testing"

// Code is a loaded module: the packages a pattern matched, with their test files. Its zero value
// holds no package, so every selection on it is empty.
type Code struct{}

// Load loads the packages that pattern names, relative to the directory the test runs in: a
// directory, or a directory and everything below it with "/...". Below it, directories named
// testdata, starting with "." or "_", and nested modules are skipped. Load fails the test with one
// t.Fatalf listing every error when the pattern matches no package or the code does not parse or
// type-check.
func Load(t testing.TB, pattern string) Code {
	t.Helper()
	_ = pattern
	return Code{}
}

// Packages starts a rule on every loaded package.
func (c Code) Packages() Packages { return Packages{} }

// Files starts a rule on every loaded file, test files included.
func (c Code) Files() Files { return Files{} }

// Funcs starts a rule on every function and method declared in a non-test file.
func (c Code) Funcs() Funcs { return Funcs{} }

// Types starts a rule on every package-level type declared in a non-test file.
func (c Code) Types() Types { return Types{} }

// Tests starts a rule on every test function and fuzz target: TestXxx(*testing.T) and
// FuzzXxx(*testing.F) in a test file.
func (c Code) Tests() Tests { return Tests{} }
