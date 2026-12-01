package rules

import (
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"d9s.ch/golang-stack/ssca/internal/engine/chain"
	"d9s.ch/golang-stack/ssca/internal/model"
)

// The options of Load as the engine reads them, and Load, which declares them, loads the module
// through the loader the public package hands it and judges it by the defaults.

// Option is an option of Load: a Module, a Build, an OptOut or a Markers.
//
//sumtype:decl
type Option interface{ option() }

// Module is the option Module(dir) declares.
func Module(dir string) Option { return moduleOption{dir: dir} }

// Build is the option Build(target, tags...) declares.
func Build(target string, tags []string) Option {
	return buildOption{target: target, tags: slices.Clone(tags)}
}

// OptOut is the option OptOut(rule, scope, reason) declares.
func OptOut(rule Default, scope, reason string) Option {
	return optOutOption{rule: rule, scope: scope, reason: reason}
}

// LoaderRefusal is the loader's Refusal as a constraint: the engine builds one without importing
// the loader.
type LoaderRefusal interface {
	~struct{ Text, Rule, Scope, Markers string }
}

// LoaderOptOut is the loader's OptOut as a constraint: the engine builds one without importing
// the loader.
type LoaderOptOut interface {
	~struct {
		Rule  string
		Scope string
		Paths []string
		Text  string
	}
}

// Load loads the module the options declare, each read by spec, through the loader's newConfig
// and load, judged by the defaults (refusals) under the convention of markers the options select,
// whose name load keeps the test shape's refusals of: it returns the loaded module, or the failure
// that lists every problem, the call as written with it, when the options are invalid or the load
// fails. A nil option is read as nil.
func Load[O any, C any, X LoaderOptOut, R LoaderRefusal](options []O, spec func(O) Option,
	newConfig func(target string, tags []string) (C, error),
	load func(dir string, configs []C, judge func(model.Module) []R, optOuts []X, markers string) ([]model.Module, types.Importer, func(string) string, error),
) (chain.Code, Failure) {
	specs := make([]Option, len(options))
	for i, o := range options {
		if any(o) != nil {
			specs[i] = spec(o)
		}
	}
	call := "Load(" + strings.Join(rendered(specs), ", ") + ")"
	d, problems := declare[C, X](specs, newConfig)
	if len(problems) > 0 {
		return chain.Code{}, Failure{call: call, problems: problems}
	}
	modules, imports, rel, err := load(d.dir, d.configs, refusals[R], d.optOuts, d.markers.String())
	if err != nil {
		return chain.Code{}, Failure{call: call, problems: problemsOf(err)}
	}
	return chain.NewCode(modules, d.builds, imports, rel), Failure{}
}

// Failure is what kept a Load from returning a Code: the call as written and every problem it
// found, each once, sorted as the loader sorts them. Its zero value holds no problem.
type Failure struct {
	call     string
	problems []string
}

// Failed reports whether the failure holds a problem.
func (f Failure) Failed() bool { return len(f.problems) > 0 }

// Text is the text of a LoadError: "ssca: ", the call as written, ": " and the problems, one a
// line; the zero failure's call is Load().
func (f Failure) Text() string {
	call := f.call
	if call == "" {
		call = "Load()"
	}
	return "ssca: " + call + ": " + strings.Join(f.problems, "\n")
}

// List returns every problem, each once, in the order of the failure's text.
func (f Failure) List() []string { return slices.Clone(f.problems) }

// Default is a default of Load that a Load can opt out of, as the engine reads Default: the
// same values, in the same order, each named by its constant's name.
type Default int

// The defaults a Load can opt out of, in Default's order.
const (
	Plugin Default = iota + 1
	Templates
	Skip
	Fallthrough
	NakedReturn
	Goto
	PackageVar
	Init
	DocComment
	Ignored
	Unsafe
)

// String names the default as Go source does, Default(n) for a value that is none of them.
func (d Default) String() string {
	switch d {
	case Plugin:
		return "Plugin"
	case Templates:
		return "Templates"
	case Skip:
		return "Skip"
	case Fallthrough:
		return "Fallthrough"
	case NakedReturn:
		return "NakedReturn"
	case Goto:
		return "Goto"
	case PackageVar:
		return "PackageVar"
	case Init:
		return "Init"
	case DocComment:
		return "DocComment"
	case Ignored:
		return "Ignored"
	case Unsafe:
		return "Unsafe"
	default:
		return fmt.Sprintf("Default(%d)", int(d))
	}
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
// target and tags, so that the configurations declared in any order are one Load's; the opt-outs,
// in the order written; and the convention of markers, ArrangeActAssert unless a Markers selects
// another.
type declaration[C, X any] struct {
	dir     string
	configs []C
	builds  string // the configurations, ordered, as one key
	optOuts []X
	markers Convention
}

// declare returns what the options declare, or their problems: a nil Option, an empty Module
// directory, more than one Module, an invalid Build, two Builds of one configuration, an invalid
// OptOut, two OptOuts of one rule and scope, a Markers that names no convention, and more than one
// Markers.
func declare[C any, X LoaderOptOut](options []Option, newConfig func(target string, tags []string) (C, error)) (declaration[C, X], []string) {
	var problems, modules, markers []string
	d := declaration[C, X]{markers: ArrangeActAssert}
	type build struct {
		key    string
		config C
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
			config, err := newConfig(o.target, o.tags)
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
		case markersOption:
			markers = append(markers, render(o))
			if !o.convention.valid() {
				problems = append(problems, render(o)+": no convention of markers: name one of the Convention constants")
				continue
			}
			d.markers = o.convention
		case optOutOption:
			optOut, problem := excuse[X](o)
			if problem != "" {
				problems = append(problems, render(o)+": "+problem)
				continue
			}
			key := [2]string{o.rule.String(), o.scope} // the opt-out's Rule and Scope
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
	if len(markers) > 1 {
		problems = append(problems, fmt.Sprintf("%d Markers options, and a Load holds its tests to one convention", len(markers)))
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
		return chain.Call("Build", chain.Quoted(append([]string{o.target}, o.tags...))...)
	case optOutOption:
		return renderOptOut(o)
	case markersOption:
		return "Markers(" + o.convention.String() + ")"
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%T", option)
	}
}

// optOutOption is what OptOut returns.
type optOutOption struct {
	rule   Default
	scope  string
	reason string
}

func (optOutOption) option() {}

// renderOptOut renders an OptOut as written.
func renderOptOut(o optOutOption) string {
	return "OptOut(" + o.rule.String() + ", " + strconv.Quote(o.scope) + ", " + strconv.Quote(o.reason) + ")"
}

// excuse returns the opt-out as the loader reads it, or why it is invalid.
func excuse[X LoaderOptOut](o optOutOption) (X, string) {
	text := renderOptOut(o)
	var paths []string
	var problem string
	switch o.rule {
	case Plugin, Templates:
		paths = []string{o.scope}
		if !chain.IsPath(o.scope) {
			problem = "a package, named by its import path"
		}
	case Skip, Fallthrough, NakedReturn, Goto:
		paths = funcPaths(o.scope)
		if !validFuncName(o.scope) {
			problem = "a function or var, named by its package's import path and its name joined by a dot, path.name, a method as path.Type.name"
		}
	case PackageVar:
		v, ok := parseVarName(o.scope)
		paths = []string{v.path}
		if !ok {
			problem = "a var, named by its package's import path and its name joined by a dot, path.name"
		}
	case Init:
		v, ok := parseVarName(o.scope)
		paths = []string{v.path}
		if !ok || v.name != "init" {
			problem = "the init functions of a package, named path.init"
		}
	case DocComment:
		paths = funcPaths(o.scope)
		if !validFuncName(o.scope) {
			problem = "a declaration, named by its package's import path and its name joined by a dot, path.Name, a method as path.Type.Name"
		}
	case Ignored, Unsafe:
		if !isFileScope(o.scope) {
			problem = "a file, named by its package's import path and its name joined by a slash, path/name.go"
		}
	default:
		return X{}, "no default a Load can opt out of: name one of the Default constants"
	}
	switch {
	case problem != "":
		return X{}, fmt.Sprintf("invalid scope %q: %s opts out for %s", o.scope, o.rule, problem)
	case strings.TrimSpace(o.reason) == "":
		return X{}, "an empty reason"
	}
	return X{Rule: o.rule.String(), Scope: o.scope, Paths: paths, Text: text}, ""
}

// isFileScope reports whether scope names a file as an opt-out of Ignored or Unsafe does, by an import path
// and a name joined by a slash: an import path of two elements at least, whose last is the file's
// name, so neither empty, nor absolute, nor holding an empty, . or .. element or a backslash.
func isFileScope(scope string) bool { return chain.IsPath(scope) && strings.Contains(scope, "/") }

// funcPaths returns the import paths a function's name may name its package by: before its last
// dot, and before the dot before that, where a method's receiver type stands between them.
func funcPaths(name string) []string {
	path, _, found := CutLastDot(name)
	if !found {
		return nil
	}
	paths := []string{path}
	if outer, typeName, ok := CutLastDot(path); ok && token.IsIdentifier(typeName) {
		paths = append(paths, outer)
	}
	return paths
}

// problemsOf returns the problems the loader's error joins, each its text.
func problemsOf(err error) []string {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		return []string{err.Error()}
	}
	var problems []string
	for _, problem := range joined.Unwrap() {
		problems = append(problems, problem.Error())
	}
	return problems
}
