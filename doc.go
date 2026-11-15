// Package ssca (Structure and Source Code Analysis) lets ordinary unit tests check the structure of
// Go code. A test loads a module's packages and states rules over them as chains that read like
// sentences:
//
//	code := ssca.Load(t, "./...")
//	code.Packages().That().HaveNameSuffix("core").Must().NotImport("os", "net/...").Check(t)
//	code.Tests().Must().HaveIDInName().HaveAAAMarkers().HaveUniqueIDs().Check(t)
//
// A chain starts on the loaded Code (Packages, Files, Funcs, Types, Tests), narrows the units with
// selectors after an optional That(), switches to conditions with Must() and reports with
// Check(t): one t.Errorf per violation, naming its file:line:col. A rule whose selection is empty
// fails unless the selection says AllowEmpty(), because a rule that matches nothing proves
// nothing.
//
// Loading uses only the standard library: go/build picks the files (cgo disabled), go/parser
// parses them and go/types type-checks them, the standard library from GOROOT's source. Imports
// from other modules are not supported.
package ssca
