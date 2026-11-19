// Package chain is the chain of an ssca rule (spec ADR-0006, ADR-0009): the loaded code a Code
// holds, the units a rule judges, the selections over them with their selectors, set operations
// and steps down, and Check, which reports what the conditions find. The public package's types
// wrap its values and delegate to it (spec ADR-0019); it reads no file.
package chain
