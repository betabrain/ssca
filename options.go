package ssca

import "d9s.ch/golang-stack/ssca/internal/engine/rules"

// Option is an option of Load: Module names the module, Build declares a build configuration,
// OptOut takes a default off for a scope, Markers selects the convention of the test shape's
// markers. A Load without one loads the module the test runs in for the host's build
// configuration, every default on, its tests marked // Arrange, // Act and // Assert.
//
//sumtype:decl
type Option interface{ engine() rules.Option }

// option is what Module, Build, OptOut and Markers return: the option as the engine reads it.
type option struct{ spec rules.Option }

func (o option) engine() rules.Option { return o.spec }

// Module names the module Load loads by its root, the directory that holds its go.mod, relative
// to the directory the test runs in or absolute: another module than the test's, or a fixture
// module under testdata, which a Load of the module around it skips. A directory below a module's
// root fails the Load, naming the root above it, as do an empty dir, one that does not exist, a
// file, and a directory with no go.mod at or above it.
func Module(dir string) Option { return option{rules.Module(dir)} }

// Build declares one build configuration Load type-checks the module for: target, GOOS/GOARCH as
// go tool dist list lists it ("linux/amd64"), with the build tags, cgo off. The configurations a
// Load declares replace the host's, which a Load without Build type-checks alone. A target the Go
// release does not list, one without an architecture ("linux") or an empty one, an empty tag, one
// holding a character other than ASCII letters, digits, _ and ., a tag listed twice, and a
// configuration declared twice, its tags in another order included, fail the Load.
func Build(target string, tags ...string) Option { return option{rules.Build(target, tags)} }
