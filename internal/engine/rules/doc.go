// Package rules holds what ssca judges code by (spec ADR-0019): the conditions a rule states on
// packages, files, functions, types and tests, and the options of Load with the defaults it
// applies to every load and their opt-outs, the shape of tests among them. It builds on the chain
// and reads no file: the public package hands it the loader.
package rules
