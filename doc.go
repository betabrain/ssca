// Package ssca (Structure and Source Code Analysis) lets ordinary unit tests check the structure of
// Go code. A test loads a whole module and states rules over it as chains that read like
// sentences:
//
//	code, err := ssca.Load()
//	if err != nil {
//		t.Fatal(err)
//	}
//	code.Packages().That().HaveNameSuffix("core").Must().NotImport("os", "net/...").Check(t)
//	code.Files().That().AreTests().Must().NotCall("time.Sleep", "os.Setenv").HaveNoInit().Check(t)
//	code.Tests().Must().HaveAAAMarkers().Check(t)
//
// Load loads the module the test runs in, or with Module(dir) the module whose root is dir, every
// package of it with its test files; it takes no test and returns the Code, or a LoadError listing
// every problem. A chain starts on the loaded Code (Packages, Files, Funcs, Types, Tests), narrows
// the units with selectors after an optional That(), switches to conditions with Must() and
// reports with Check(t): one t.Errorf per violation, naming its file:line:col. A rule whose
// selection is empty fails unless the selection says AllowEmpty(), because a rule that matches
// nothing proves nothing.
//
// Loading uses only the standard library: go/build picks the files (cgo disabled), go/parser
// parses them and go/types type-checks them, the standard library from GOROOT's source. The
// standard library is checked once per process, and each module once while its files are
// unchanged; both are shared by every Load. A package of a module that go.mod requires is opaque:
// it is read from nowhere, and what the module takes from it carries no type. Imports from any
// other module are not supported: a file, a test file included, that imports one, a nested
// module's included, fails the load, as does an import of an internal package that Go's rule
// forbids. ssca judges code shape; a test's ID in its name is linkage, which rtm check decides.
package ssca
