package ssca

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/load"
)

// Option is an option of Load: Module names the module, Build declares a build configuration,
// OptOut takes a default off for a scope. A Load without one loads the module the test runs in for
// the host's build configuration, every default on.
//
//sumtype:decl
type Option interface{ option() }

// Module names the module Load loads by its root, the directory that holds its go.mod, relative
// to the directory the test runs in or absolute: another module than the test's, or a fixture
// module under testdata, which a Load of the module around it skips. A directory below a module's
// root fails the Load, naming the root above it, as do an empty dir, one that does not exist, a
// file, and a directory with no go.mod at or above it.
func Module(dir string) Option { return moduleOption{dir: dir} }

// Build declares one build configuration Load type-checks the module for: target, GOOS/GOARCH as
// go tool dist list lists it ("linux/amd64"), with the build tags, cgo off. The configurations a
// Load declares replace the host's, which a Load without Build type-checks alone. A target the Go
// release does not list, one without an architecture ("linux") or an empty one, an empty tag, one
// holding a character other than ASCII letters, digits, _ and ., a tag listed twice, and a
// configuration declared twice, its tags in another order included, fail the Load.
func Build(target string, tags ...string) Option {
	return buildOption{target: target, tags: slices.Clone(tags)}
}

// moduleOption is what Module returns.
type moduleOption struct{ dir string }

func (moduleOption) option() {}

// buildOption is what Build returns.
type buildOption struct {
	target string
	tags   []string
}

func (buildOption) option() {}

// declaration is what a Load's options declare: the directory they name the module by, "" for the
// module the test runs in; the build configurations, none for the host's alone, ordered by their
// target and tags, so that the configurations declared in any order are one Load's; and the
// opt-outs, in the order written.
type declaration struct {
	dir     string
	configs []load.Config
	builds  string // the configurations, ordered, as one key
	optOuts []load.OptOut
}

// declare returns what the options declare, or their problems: a nil Option, an empty Module
// directory, more than one Module, an invalid Build, two Builds of one configuration, an invalid
// OptOut, and two OptOuts of one rule and scope.
func declare(options []Option) (declaration, []string) {
	var problems, modules []string
	var d declaration
	type build struct {
		key    string
		config load.Config
	}
	var builds []build
	byKey := map[string]string{}
	byScope := map[[2]string]string{}
	for _, option := range options {
		switch o := option.(type) {
		case nil:
			problems = append(problems, "an Option is nil")
		case moduleOption:
			modules = append(modules, render(o))
			d.dir = o.dir
			if o.dir == "" {
				problems = append(problems, render(o)+": an empty directory names no module")
			}
		case buildOption:
			config, err := load.NewConfig(o.target, o.tags)
			if err != nil {
				problems = append(problems, render(o)+": "+err.Error())
				continue
			}
			key := o.target + " " + strings.Join(slices.Sorted(slices.Values(o.tags)), " ")
			if first, twice := byKey[key]; twice {
				problems = append(problems, first+" and "+render(o)+" declare one configuration, and a Load type-checks each once")
				continue
			}
			byKey[key] = render(o)
			builds = append(builds, build{key: key, config: config})
		case optOutOption:
			optOut, problem := o.excuse()
			if problem != "" {
				problems = append(problems, render(o)+": "+problem)
				continue
			}
			key := [2]string{optOut.Rule, optOut.Scope}
			if first, twice := byScope[key]; twice {
				problems = append(problems, first+" and "+render(o)+" opt out of one default for one scope")
				continue
			}
			byScope[key] = render(o)
			d.optOuts = append(d.optOuts, optOut)
		}
	}
	if len(modules) > 1 {
		problems = append(problems, fmt.Sprintf("%d Module options, and a Load loads one module", len(modules)))
	}
	slices.SortFunc(builds, func(a, b build) int { return strings.Compare(a.key, b.key) })
	keys := make([]string, 0, len(builds))
	for _, b := range builds {
		d.configs = append(d.configs, b.config)
		keys = append(keys, b.key)
	}
	d.builds = strings.Join(keys, "\n")
	return d, problems
}

// rendered renders the options as written.
func rendered(options []Option) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		out = append(out, render(option))
	}
	return out
}

// render renders an option as written: nil for a nil Option.
func render(option Option) string {
	switch o := option.(type) {
	case moduleOption:
		return "Module(" + strconv.Quote(o.dir) + ")"
	case buildOption:
		return call("Build", quoted(append([]string{o.target}, o.tags...))...)
	case optOutOption:
		return renderOptOut(o)
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%T", option)
	}
}
