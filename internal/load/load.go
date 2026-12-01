// Package load is ssca's edge: it finds a module's root from the working directory, reads its
// go.mod, walks its directories, picks the files with go/build (cgo disabled), parses them with
// go/parser and type-checks them with go/types, the standard library from GOROOT's source, and
// refuses what could circumvent ssca's rules (refusals.go). The
// standard library and the modules loaded against it are kept once per process and shared by
// every Load (stdlib.go, cache.go). It is the only package of ssca that touches the file system,
// and it runs no program.
package load

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// Load loads a whole module: with dir "", the module the working directory lies in, found by
// walking up from it to the nearest directory that holds a go.mod; else the module whose root is
// dir, relative to the working directory or absolute, which must hold the module's go.mod. It
// loads every package of the module, in its root and every directory below it but those named
// testdata or vendor, starting with "." or "_", holding a nested module, or ignored by go.mod,
// each with its test files, once for each of configs, in their order, or for the host's
// configuration alone when configs is empty. It returns a module for each configuration, whose
// positions one file set resolves; an importer that goes on resolving import paths as the
// module's files import them, a package the Load did not check included, under the first
// configuration that resolves it; and the function that names a file of the module, given by its
// absolute path, relative to the working directory. Its error joins every problem it found, each
// once, and every refusal: a file of a directory the walk lists that no configuration builds by
// its constraints, its //go:build line or its name, is refused at its first line and column, the
// refusal of one whose //go:build line is ignore alone naming the rule Ignored and the file, by
// its directory's import path and its name, as its scope (ignored.go), and
// the fixed defaults of refusals.go refuse a file that imports C, assembly and the other sources
// go build hands to another tool, //go:linkname, an import of unsafe, whose refusal names the rule
// Unsafe and its file as its scope, as Ignored's does, and a call through reflect by name, each
// refusal once and naming no configuration. The problems are sorted by file, line and
// column, those that name no position first, every file named relative to the working directory
// and every position as the file holds it, whatever //line directives say; with several
// configurations, each problem that type-checking or parsing found names the configurations that
// found it after it. Each configuration's module, once it type-checks, is handed to judge, nil for
// none, and each problem judge returns, file:line:col: detail [Rule] with the file named by its
// absolute path, is a refusal beside those of refusals.go, listed once whatever configurations
// found it: so the caller's defaults are judged once with the module they judge and kept with it,
// and every Load of a process passes the same judge. A refusal of a default that names its rule and
// scope is left out where one of optOuts names the same rule and scope; each of optOuts whose
// paths name no package the walk lists, or, of Ignored or Unsafe, whose scope names no file of a directory
// the walk lists, is a problem, and once every configuration's module
// type-checked and was judged, so is each other one that left out no refusal: so the opt-outs of
// each Load filter the refusals kept with the module, and a module is not loaded again for them.
// A refusal that names a convention of markers, Markers, is kept only where it is the Load's own,
// markers: a judge judges the test shape under every convention, and each Load keeps its own's.
// A package of a module that go.mod requires is opaque (requires.go). A module is loaded once per
// process and configuration while its files are unchanged, and a load that failed fails again
// (cache.go).
func Load(dir string, configs []Config, judge func(model.Module) []Refusal, optOuts []OptOut, markers string) ([]model.Module, types.Importer, func(string) string, error) {
	return stdlibs.load(dir, configs, judge, optOuts, markers)
}

// Refusal is one refusal a judge finds in a module: Text, file:line:col: detail [Rule], the file
// named by its absolute path; for a default a Load can opt out of, Rule, its name, and Scope, what
// an opt-out names to leave it out, both empty for a fixed default; and Markers, the convention of
// markers the refusal holds under, a refusal of the test shape's, empty for one that holds under
// every convention.
type Refusal struct {
	Text    string
	Rule    string
	Scope   string
	Markers string
}

// OptOut is one opt-out of a Load as the loader reads it: the Rule and Scope of the refusals it
// leaves out, Paths, the import paths its scope may name a package of the module by, one of which,
// or that path without a _test suffix, the walk must list, and Text, the opt-out as written, which
// its problems quote.
type OptOut struct {
	Rule  string
	Scope string
	Paths []string
	Text  string
}

// load loads dir for configs as Load does, against the shelf's standard libraries and through the
// modules and file sets they keep.
func (s *shelf) load(dir string, configs []Config, judge func(model.Module) []Refusal, optOuts []OptOut, markers string) ([]model.Module, types.Importer, func(string) string, error) {
	if len(configs) == 0 {
		configs = []Config{{}}
	}
	stds := make([]*stdlib, len(configs))
	for i, config := range configs {
		stds[i] = s.of(config.context())
	}
	return loadThrough(dir, configs, stds, s.files, (*stdlib).loaded, judge, optOuts, markers)
}

// hostContext is the build configuration of the host, with cgo disabled.
func hostContext() build.Context { return Config{}.context() }

// hostStdlib is the standard library of the host's configuration that every Load shares.
func hostStdlib() *stdlib { return stdlibs.of(hostContext()) }

// loadCached loads dir as Load does for the configuration of std alone, against std and through
// the modules and file sets std keeps.
func loadCached(dir string, std *stdlib) (model.Module, types.Importer, func(string) string, error) {
	return loadOne(dir, std, std.files, (*stdlib).loaded)
}

// loadWith loads dir as Load does for the configuration of std alone, against std, but anew: it
// neither takes nor keeps a module std keeps, so its file set, packages, files and type
// information are built anew.
func loadWith(dir string, std *stdlib) (model.Module, types.Importer, func(string) string, error) {
	return loadOne(dir, std, nil, func(_ *stdlib, _ moduleKey, load func() result) result { return load() })
}

// loadOne loads dir for the configuration of std alone.
func loadOne(dir string, std *stdlib, files *fileSets, cache cacheFunc) (model.Module, types.Importer, func(string) string, error) {
	modules, imports, rel, err := loadThrough(dir, []Config{{}}, []*stdlib{std}, files, cache, nil, nil, "")
	if err != nil {
		return model.Module{}, nil, rel, err
	}
	return modules[0], imports, rel, nil
}

// cacheFunc returns the result std keeps under key, running load for a key it does not keep.
type cacheFunc func(std *stdlib, key moduleKey, load func() result) result

// loadThrough finds and walks the module of dir and loads it for each of configs, against the
// standard library of each, stds, through cache, the configurations' loads at once, each parsing
// into the file set files keeps for the module's key, each module that type-checks judged by judge
// and its refusals left out by optOuts and kept by markers as Load says. The errors of a load name
// files by their absolute paths until they are returned, so that one load serves every working
// directory.
func loadThrough(dir string, configs []Config, stds []*stdlib, files *fileSets, cache cacheFunc, judge func(model.Module) []Refusal, optOuts []OptOut, markers string) ([]model.Module, types.Importer, func(string) string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("working directory: %w", err)
	}
	rel := relativeTo(wd)
	root, goMod, err := findRoot(wd, dir, rel)
	if err != nil {
		return nil, nil, rel, err
	}
	walker := newLoader(root, stds[0], nil)
	if goModErr := walker.readGoMod(goMod); goModErr != nil {
		return nil, nil, rel, relative(goModErr, root, rel)
	}
	dirs, fingerprint, err := walker.walk()
	if err != nil {
		return nil, nil, rel, relative(err, root, rel)
	}
	key := moduleKey{root: root, fingerprint: fingerprint}
	fset := files.of(key)
	results := make([]result, len(stds))
	var wg sync.WaitGroup
	for i, std := range stds {
		wg.Go(func() {
			results[i] = cache(std, key, func() result {
				l := newLoader(root, std, fset)
				if goModErr := l.readGoMod(goMod); goModErr != nil {
					return result{err: goModErr}
				}
				return l.loadDirs(dirs, judge)
			})
		})
	}
	wg.Wait()
	paths := walker.packagePaths(dirs)
	names := func(o OptOut) string {
		switch {
		case o.Rule == ignoredRule, o.Rule == unsafeRule:
			return walker.fileProblem(o.Scope, dirs)
		case !namesPackage(o, paths):
			return "its scope names no package of the module"
		}
		return ""
	}
	modules, imports, err := gather(configs, results, optOuts, markers, names)
	if err != nil {
		return nil, nil, rel, sorted(relative(err, root, rel))
	}
	return modules, imports, rel, nil
}

// gather returns the modules and an importer of the results, one for each of configs, or every
// problem they found, every file none of them builds that none of optOuts leaves out, every
// refusal that none of optOuts leaves out and that holds under markers or under every convention,
// and every opt-out whose scope names nothing of the module, why names says, or, the results all
// judged, that leaves out nothing.
func gather(configs []Config, results []result, optOuts []OptOut, markers string, names func(OptOut) string) ([]model.Module, types.Importer, error) {
	var problems []string
	found := map[string][]string{} // the configurations that found each problem, by its text
	modules := make([]model.Module, 0, len(results))
	var imports firstOf
	for i, r := range results {
		if r.err == nil {
			modules = append(modules, r.module)
			imports = append(imports, r.imports)
			continue
		}
		for _, problem := range split(r.err) {
			if _, seen := found[problem]; !seen {
				problems = append(problems, problem)
			}
			found[problem] = append(found[problem], configs[i].name())
		}
	}
	if len(configs) > 1 {
		for i, problem := range problems {
			problems[i] = problem + " (in " + strings.Join(found[problem], "; ") + ")"
		}
	}
	type scope struct{ rule, scope string }
	excused := map[scope]bool{}
	for _, o := range optOuts {
		excused[scope{o.Rule, o.Scope}] = false
	}
	refused := map[string]bool{}
	refuse := func(refusal Refusal) {
		if refusal.Markers != "" && refusal.Markers != markers {
			return
		}
		key := scope{refusal.Rule, refusal.Scope}
		if _, out := excused[key]; out && refusal.Rule != "" {
			excused[key] = true
			return
		}
		if !refused[refusal.Text] {
			refused[refusal.Text] = true
			problems = append(problems, refusal.Text)
		}
	}
	for _, path := range unbuiltByAll(results) {
		refusal := Refusal{Text: filepath.ToSlash(path) + ":1:1: no declared build configuration builds it [Unbuilt]"}
		if scope, ok := results[0].scripts[path]; ok {
			refusal.Rule, refusal.Scope = ignoredRule, scope
		}
		refuse(refusal)
	}
	judged := true
	for _, r := range results {
		judged = judged && r.err == nil
		for _, refusal := range r.refused {
			refuse(refusal)
		}
	}
	for _, o := range optOuts {
		if problem := names(o); problem != "" {
			problems = append(problems, o.Text+": "+problem)
			continue
		}
		if judged && !excused[scope{o.Rule, o.Scope}] {
			problems = append(problems, o.Text+": stale: Load refuses nothing of "+o.Rule+" in "+o.Scope)
		}
	}
	if len(problems) == 0 {
		return modules, imports, nil
	}
	return nil, nil, joinTexts(problems)
}

// namesPackage reports whether one of the paths o's scope may name a package by, or that path
// without a _test suffix, which names an external test package by its directory's, is one of
// paths.
func namesPackage(o OptOut, paths map[string]bool) bool {
	for _, path := range o.Paths {
		if paths[path] || paths[strings.TrimSuffix(path, "_test")] {
			return true
		}
	}
	return false
}

// joinTexts joins problems, each an error of its own.
func joinTexts(problems []string) error {
	errs := make([]error, len(problems))
	for i, problem := range problems {
		errs[i] = errors.New(problem)
	}
	return errors.Join(errs...)
}

// split returns the text of each problem err joins.
func split(err error) []string {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		return []string{err.Error()}
	}
	var out []string
	for _, problem := range joined.Unwrap() {
		out = append(out, problem.Error())
	}
	return out
}

// unbuiltByAll returns the files that every result's configuration leaves out, in path order.
func unbuiltByAll(results []result) []string {
	counts := map[string]int{}
	for _, r := range results {
		for _, path := range r.unbuilt {
			counts[path]++
		}
	}
	var out []string
	for path, n := range counts {
		if n == len(results) {
			out = append(out, path)
		}
	}
	slices.Sort(out)
	return out
}

// position reads the file, line and column a problem starts with, "file:line:col: ", and matches
// no problem that names no position.
var position = regexp.MustCompile(`^([^\s:][^:]*):([0-9]+):([0-9]+): `)

// sorted returns the problems err joins sorted by file, line and column as they are named, those
// that name no position first, each keeping the order it was found in otherwise.
func sorted(err error) error {
	problems := split(err)
	slices.SortStableFunc(problems, func(a, b string) int {
		ma, mb := position.FindStringSubmatch(a), position.FindStringSubmatch(b)
		switch {
		case ma == nil || mb == nil:
			return cmp.Compare(boolRank(ma != nil), boolRank(mb != nil))
		default:
			return cmp.Or(cmp.Compare(ma[1], mb[1]), cmp.Compare(atoi(ma[2]), atoi(mb[2])), cmp.Compare(atoi(ma[3]), atoi(mb[3])))
		}
	})
	return joinTexts(problems)
}

// boolRank ranks false before true.
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// atoi reads a line or column the position pattern matched.
func atoi(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0 // the pattern matched digits alone; only an overflow is left, which no file holds
	}
	return n
}

// firstOf resolves an import path through the first of its importers that resolves it, one for
// each configuration of a Load in its order.
type firstOf []types.Importer

// Import implements types.Importer: the first importer's error when none resolves path.
func (f firstOf) Import(path string) (*types.Package, error) {
	var first error
	for _, importer := range f {
		pkg, err := importer.Import(path)
		if err == nil {
			return pkg, nil
		}
		if first == nil {
			first = err
		}
	}
	return nil, first
}

// findRoot returns the absolute path of the root of the module dir names, as Load reads dir, and
// its go.mod's text. Its errors name directories relative to the working directory, by rel.
func findRoot(wd, dir string, rel func(string) string) (root, goMod string, err error) {
	if dir == "" {
		return walkUp(wd, rel)
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(wd, dir)
	}
	dir = filepath.Clean(dir)
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", "", fmt.Errorf("directory %s does not exist", rel(dir))
	case err != nil:
		return "", "", fmt.Errorf("stat %s: %w", rel(dir), err)
	case !info.IsDir():
		return "", "", fmt.Errorf("%s is not a directory", rel(dir))
	}
	goMod, found, err := readGoModOf(dir, rel)
	switch {
	case err != nil:
		return "", "", err
	case found:
		return dir, goMod, nil
	}
	above, _, err := walkUp(dir, rel)
	if err != nil {
		return "", "", err
	}
	return "", "", fmt.Errorf("%s is no module root: the root of the module that holds it is %s", rel(dir), rel(above))
}

// walkUp returns the nearest directory at or above start that holds a go.mod, and its text.
func walkUp(start string, rel func(string) string) (root, goMod string, err error) {
	for current := start; ; {
		text, found, err := readGoModOf(current, rel)
		if err != nil {
			return "", "", err
		}
		if found {
			return current, text, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", "", fmt.Errorf("no go.mod in %s or any directory above it", rel(start))
		}
		current = parent
	}
}

// readGoModOf reads the go.mod of directory; found is false when it holds none.
func readGoModOf(directory string, rel func(string) string) (text string, found bool, err error) {
	goMod := filepath.Join(directory, "go.mod")
	data, err := os.ReadFile(goMod) //nolint:gosec // reading the module the test names is the loader's job
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", false, nil
	case err != nil:
		return "", false, fmt.Errorf("read %s: %w", rel(goMod), err)
	default:
		return string(data), true, nil
	}
}

// relativeTo returns the function that names a path relative to wd, slash-separated: the path
// itself, slash-separated, where it has no such name.
func relativeTo(wd string) func(string) string {
	return func(path string) string {
		if rel, err := filepath.Rel(wd, path); err == nil {
			return filepath.ToSlash(rel)
		}
		return filepath.ToSlash(path)
	}
}

// newLoader returns the loader of the module whose root is root for the configuration of std,
// parsing into fset.
func newLoader(root string, std *stdlib, fset *token.FileSet) *loader {
	return &loader{
		fset: fset, root: root, ctxt: std.build, std: std, checked: map[string]*types.Package{},
		variants: map[string]*types.Package{}, busy: map[string]bool{}, standard: map[string]bool{},
		dirs: map[string]*dir{}, opaque: map[token.Pos]bool{}, scripts: map[string]string{},
	}
}

// loadDirs loads the module from the directories its walk found and, when it type-checks, adds the
// refusals judge, unless nil, finds in it to those of the fixed defaults.
func (l *loader) loadDirs(dirs []string, judge func(model.Module) []Refusal) result {
	module, err := l.load(dirs)
	refused := slices.Clone(l.refused)
	if err != nil {
		return result{err: err, unbuilt: l.unbuilt, scripts: l.scripts, refused: refused}
	}
	if judge != nil {
		refused = append(refused, judge(module)...)
	}
	return result{module: module, imports: &importer{l: l}, unbuilt: l.unbuilt, scripts: l.scripts, refused: refused}
}

// loader holds the state of one load of a module and of its importer, which std keeps with the
// module (cache.go). It names every file by its absolute path.
type loader struct {
	fset     *token.FileSet
	ctxt     build.Context
	std      *stdlib
	root     string // the module's directory
	path     string // the module's path
	version  string // the module's go version, "" when go.mod names none
	dirs     map[string]*dir
	checked  map[string]*types.Package // the non-test variant of every package checked, by import path
	variants map[string]*types.Package // the variants with test files, by import path; an external test package's by path_test
	busy     map[string]bool           // the import paths being checked, to catch cycles
	standard map[string]bool           // the module's imports that resolved to the standard library
	requires []string                  // the module paths go.mod requires
	ignores  []string                  // the directory paths go.mod ignores, as written
	opaque   map[token.Pos]bool        // the import paths, by position, of the module's imports of a required module
	unbuilt  []string                  // the files of the walked directories the configuration's constraints leave out
	scripts  map[string]string         // the .go files of the walked directories behind //go:build ignore alone, by path, each's scope (ignored.go)
	refused  []Refusal                 // the refusals of the fixed defaults (refusals.go), each naming its file by its absolute path, an import of unsafe's scoped to its file
	errs     []error
}

// importer resolves import paths after a Load as the module's files import them: a package of the
// module by its variant with test files when it has one, else as the loader checked it or checks
// it now, and a package of the standard library from the cache. It serves one call at a time.
type importer struct {
	mu sync.Mutex
	l  *loader
}

// Import implements types.Importer. A package of the module it checks now is returned as far as it
// type-checks; its errors are no Load's to report.
func (i *importer) Import(path string) (*types.Package, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if pkg, ok := i.l.variants[path]; ok {
		return pkg, nil
	}
	return i.l.Import(path)
}

// dir is one package directory of the module, parsed.
type dir struct {
	path   string
	name   string
	files  []*ast.File // non-test files
	tests  []*ast.File // in-package test files
	xtests []*ast.File // external test files
	info   *types.Info // of the package as its non-test files build it, which its surface is
	tinfo  *types.Info // of the variant with the in-package test files, nil without them
	xinfo  *types.Info
	// unparsed tells that a non-test file did not parse.
	unparsed bool
}

// name is how the loader names a path in what it reports: absolute and slash-separated, until
// Load names it relative to the working directory.
func (l *loader) name(path string) string { return filepath.ToSlash(path) }

// readGoMod reads go.mod's module path, its go version, the paths of the modules it requires and
// the directories it ignores, by lines and in blocks; it ignores every other directive. A
// parenthesis is a token of its own, as go reads it: require( opens a block.
func (l *loader) readGoMod(text string) error {
	block := ""
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := unquoted(strings.Fields(strings.NewReplacer("(", " ( ", ")", " ) ").Replace(line)))
		switch {
		case len(fields) == 2 && fields[1] == "(":
			block = fields[0]
		case len(fields) == 1 && fields[0] == ")":
			block = ""
		case block == "require" && len(fields) == 2:
			l.requires = append(l.requires, fields[0])
		case block == "ignore" && len(fields) == 1:
			l.ignores = append(l.ignores, fields[0])
		case block != "":
		case len(fields) == 3 && fields[0] == "require":
			l.requires = append(l.requires, fields[1])
		case len(fields) == 2 && fields[0] == "ignore":
			l.ignores = append(l.ignores, fields[1])
		case len(fields) == 2 && fields[0] == "module":
			l.path = fields[1]
		case len(fields) == 2 && fields[0] == "go":
			l.version = "go" + fields[1]
		}
	}
	if l.path == "" {
		return fmt.Errorf("%s: no module line", l.name(filepath.Join(l.root, "go.mod")))
	}
	return nil
}

// unquoted returns the fields of a go.mod line, each unquoted when it is a quoted string.
func unquoted(fields []string) []string {
	out := make([]string, len(fields))
	for i, field := range fields {
		out[i] = field
		if value, err := strconv.Unquote(field); err == nil {
			out[i] = value
		}
	}
	return out
}

// walk lists the module's root and every directory below it that a Load reaches, skipping those
// named testdata or vendor, starting with "." or "_", holding a nested module's go.mod, and those
// go.mod ignores, each with everything below it. It fingerprints the files of the directories it
// lists, go.mod's included, by their paths, sizes, modes and modification times.
func (l *loader) walk() (dirs []string, fingerprint string, err error) {
	var files strings.Builder
	err = filepath.WalkDir(l.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			fmt.Fprintf(&files, "%q %d %v %d\n", path, info.Size(), info.Mode(), info.ModTime().UnixNano())
			return nil
		}
		if l.ignored(path) {
			return filepath.SkipDir
		}
		if path != l.root {
			name := entry.Name()
			if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
		}
		dirs = append(dirs, path)
		return nil
	})
	if err != nil {
		return nil, "", fmt.Errorf("walk %s: %w", l.name(l.root), err)
	}
	sum := sha256.Sum256([]byte(files.String()))
	return dirs, hex.EncodeToString(sum[:]), nil
}

// ignored reports whether go.mod's ignore directives name directory, a directory of the module, or
// one above it, as go matches them: a path that starts with ./ is one directory relative to the
// module's root, any other path every directory whose path ends in it.
func (l *loader) ignored(directory string) bool {
	rel, err := filepath.Rel(l.root, directory)
	if err != nil {
		return false
	}
	within := "/" + filepath.ToSlash(rel) + "/"
	for _, ignore := range l.ignores {
		if fromRoot, ok := strings.CutPrefix(ignore, "./"); ok {
			if strings.HasPrefix(within, "/"+path.Clean(fromRoot)+"/") {
				return true
			}
		} else if strings.Contains(within, "/"+path.Clean(ignore)+"/") {
			return true
		}
	}
	return false
}

// importPath is the import path of a directory of the module.
func (l *loader) importPath(directory string) string {
	rel, err := filepath.Rel(l.root, directory)
	if err != nil || rel == "." {
		return l.path
	}
	return l.path + "/" + filepath.ToSlash(rel)
}

// packagePaths returns the import paths of dirs, directories of the module.
func (l *loader) packagePaths(dirs []string) map[string]bool {
	paths := make(map[string]bool, len(dirs))
	for _, directory := range dirs {
		paths[l.importPath(directory)] = true
	}
	return paths
}

// inModule reports whether an import path names a package of the module.
func (l *loader) inModule(path string) bool {
	return path == l.path || strings.HasPrefix(path, l.path+"/")
}

// load parses and type-checks the packages of dirs, the directories the walk found, as go test
// builds them: each package with its test files.
func (l *loader) load(dirs []string) (model.Module, error) {
	var walked []*dir
	for _, directory := range dirs {
		d, found := l.parseDir(l.importPath(directory), directory, true)
		if found {
			walked = append(walked, d)
		}
	}
	if len(l.errs) > 0 {
		return model.Module{}, l.joined()
	}
	if len(walked) == 0 {
		return model.Module{}, fmt.Errorf("module %s holds no package", l.path)
	}
	slices.SortFunc(walked, func(a, b *dir) int { return strings.Compare(a.path, b.path) })
	for _, d := range walked {
		l.checkVariants(d)
	}
	l.checkBuild(walked)
	l.refuseReflect(walked)
	if len(l.errs) > 0 {
		return model.Module{}, l.joined()
	}
	packages := make([]model.Package, 0, len(walked))
	for _, d := range walked {
		packages = append(packages, l.modelOf(d))
	}
	return model.NewModule(l.fset, packages, l.imported(walked), l.standard), nil
}

// imported returns the packages of the module that the loader checked and did not walk to, the
// ones the walked packages import, directly or not, with their non-test files, by import path.
func (l *loader) imported(walked []*dir) []model.Package {
	var out []model.Package
	for path, d := range l.dirs {
		if slices.Contains(walked, d) {
			continue
		}
		files := make([]model.File, 0, len(d.files))
		for _, f := range d.files {
			files = append(files, model.NewFile(l.fset.PositionFor(f.Package, false).Filename, f, d.info, false))
		}
		out = append(out, model.NewPackage(path, d.name, files))
	}
	slices.SortFunc(out, func(a, b model.Package) int { return strings.Compare(a.Path(), b.Path()) })
	return out
}

// joined returns the errors found, each once, in the order found.
func (l *loader) joined() error {
	seen := map[string]bool{}
	var unique []error
	for _, err := range l.errs {
		if !seen[err.Error()] {
			seen[err.Error()] = true
			unique = append(unique, err)
		}
	}
	return errors.Join(unique...)
}

// parseDir picks and parses the files of a module directory once; found is false when the
// directory holds no Go package. For a directory the walk lists, walked, it records the files the
// configuration's constraints leave out. It refuses what the fixed defaults refuse in the files it
// picks, the test files of a walked directory alone among those it parses (refusals.go). A file
// that imports C is refused and kept from go/build, which would leave it out, cgo being disabled,
// or fail on it, in a test file.
func (l *loader) parseDir(path, directory string, walked bool) (*dir, bool) {
	if d, ok := l.dirs[path]; ok {
		return d, true
	}
	ctxt := l.ctxt
	if cgo := l.scanDir(directory, walked); len(cgo) > 0 {
		ctxt.ReadDir = func(directory string) ([]fs.FileInfo, error) { return readDirWithout(directory, cgo) }
	}
	pkg, err := ctxt.ImportDir(directory, 0)
	if walked && pkg != nil {
		l.unbuilt = append(l.unbuilt, l.leftOut(directory, pkg.IgnoredGoFiles)...)
	}
	var noGo *build.NoGoError
	if errors.As(err, &noGo) {
		return nil, false
	}
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", l.name(directory), err))
		return nil, false
	}
	// go/build names a package of external test files alone by them, without the _test suffix.
	d := &dir{path: path, name: pkg.Name}
	d.files = l.parseFiles(directory, pkg.GoFiles, parser.ParseComments, l.name)
	d.tests = l.parseFiles(directory, pkg.TestGoFiles, parser.ParseComments, l.name)
	d.xtests = l.parseFiles(directory, pkg.XTestGoFiles, parser.ParseComments, l.name)
	d.unparsed = len(d.files) < len(pkg.GoFiles)
	for _, file := range slices.Concat(d.files, d.tests, d.xtests) {
		l.checkInternal(path, file)
		l.markOpaque(file)
	}
	refused := d.files
	if walked {
		refused = slices.Concat(d.files, d.tests, d.xtests)
	}
	for _, file := range refused {
		l.refuseSyntax(file)
	}
	l.dirs[path] = d
	return d, true
}

// readDirWithout reads directory as go/build's Context.ReadDir does, sorted by name, without the
// files named hidden.
func readDirWithout(directory string, hidden []string) ([]fs.FileInfo, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	infos := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		if slices.Contains(hidden, entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

// leftOut returns the absolute paths of the files of directory, of those go/build ignored, that
// the configuration's constraints leave out, by a //go:build line or the file's name: go/build also
// ignores a file of package documentation, which matches the constraints and is no file a
// configuration leaves out; a file that imports C and that they build parseDir keeps from it.
func (l *loader) leftOut(directory string, ignored []string) []string {
	var out []string
	for _, name := range ignored {
		if match, err := l.ctxt.MatchFile(directory, name); err == nil && !match {
			out = append(out, filepath.Join(directory, name))
		}
	}
	return out
}

// checkInternal records each import of file, a file of the package importer, that Go's rule for
// internal packages forbids.
func (l *loader) checkInternal(importer string, file *ast.File) {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue // the type-checker reports an import path that does not unquote
		}
		parent, internal := internalParent(path)
		// The standard library's internal packages are rooted in GOROOT, outside every module.
		if internal && (!l.inModule(path) || !strings.HasPrefix(importer+"/", parent)) {
			l.errs = append(l.errs, fmt.Errorf("%s: use of internal package %s not allowed", l.fset.PositionFor(spec.Path.Pos(), false), path))
		}
	}
}

// internalParent returns the parent of the last internal element of path, with a trailing slash,
// or "" when that element starts the path; internal is false when path has no such element.
func internalParent(path string) (parent string, internal bool) {
	switch {
	case strings.HasSuffix(path, "/internal"):
		return strings.TrimSuffix(path, "internal"), true
	case strings.Contains(path, "/internal/"):
		return path[:strings.LastIndex(path, "/internal/")+1], true
	case path == "internal" || strings.HasPrefix(path, "internal/"):
		return "", true
	default:
		return "", false
	}
}

// readSource reads the source file at path, one of the module's files that its walk found: the one
// place the loader reads a source file, for parsing and for the refusals of its defaults alike.
func readSource(path string) ([]byte, error) {
	return os.ReadFile(path) //nolint:gosec // reading the files the test names is the loader's job
}

// parseFiles parses the named files of a directory, each under the name display gives its path,
// and records every syntax error.
func (l *loader) parseFiles(directory string, names []string, mode parser.Mode, display func(string) string) []*ast.File {
	files := make([]*ast.File, 0, len(names))
	for _, name := range names {
		path := filepath.Join(directory, name)
		src, err := readSource(path)
		if err != nil {
			l.errs = append(l.errs, fmt.Errorf("read %s: %w", l.name(path), err))
			continue
		}
		file, err := parser.ParseFile(l.fset, display(path), src, mode|parser.SkipObjectResolution)
		var list scanner.ErrorList
		if errors.As(err, &list) {
			for _, e := range list {
				// The parser names the position as a //line directive moves it; its offset is the file's own.
				e.Pos = filePosition(display(path), src, e.Pos.Offset)
				l.errs = append(l.errs, e)
			}
			continue
		}
		if err != nil {
			l.errs = append(l.errs, err)
			continue
		}
		files = append(files, file)
	}
	return files
}

// filePosition is the position at offset in the file name holds src, by its own lines and columns,
// whatever //line directives it holds.
func filePosition(name string, src []byte, offset int) token.Position {
	offset = min(max(offset, 0), len(src))
	before := src[:offset]
	return token.Position{
		Filename: name,
		Offset:   offset,
		Line:     1 + bytes.Count(before, []byte("\n")),
		Column:   offset - bytes.LastIndexByte(before, '\n'),
	}
}

func newInfo() *types.Info {
	return &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
}

// config is the type-checker configuration for the module's own packages.
func (l *loader) config(importer types.Importer, report func(error)) *types.Config {
	return &types.Config{
		Importer:  importer,
		GoVersion: l.version,
		Sizes:     types.SizesFor("gc", l.ctxt.GOARCH),
		Error:     report,
	}
}

// check type-checks files as the package path, resolving imports through importer, into info, and
// keeps every error but those the opaque packages explain (requires.go). It returns the package as
// far as it type-checks.
func (l *loader) check(path string, importer types.Importer, files []*ast.File, info *types.Info) *types.Package {
	var reported []error
	// Every error goes to the configuration's Error; Check returns only the first of them.
	pkg, _ := l.config(importer, func(err error) { reported = append(reported, err) }).Check(path, l.fset, files, info)
	for _, err := range reported {
		l.record(err, files, info)
	}
	for _, file := range files {
		l.unusedOpaque(file, info)
	}
	return pkg
}

// importsUnparsed reports whether pos is the path of an import, in files, of a package of the module
// whose files do not parse: its syntax errors are reported, and go/types' report of the import
// follows from them.
func (l *loader) importsUnparsed(files []*ast.File, pos token.Pos) bool {
	file := fileAt(files, pos)
	if file == nil {
		return false
	}
	for _, spec := range file.Imports {
		if path, err := strconv.Unquote(spec.Path.Value); err == nil && spec.Path.Pos() == pos {
			d, ok := l.dirs[path]
			return ok && d.unparsed
		}
	}
	return false
}

// checkVariants type-checks a walked package as go test builds it: the package, the package with
// its in-package test files, and its external test package against the latter.
func (l *loader) checkVariants(d *dir) {
	under, err := l.Import(d.path)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", d.path, err))
		return
	}
	if len(d.tests) > 0 {
		l.checkTestCycles(d)
		d.tinfo = newInfo()
		under = l.check(d.path, l, slices.Concat(d.files, d.tests), d.tinfo)
		l.variants[d.path] = under
	}
	if len(d.xtests) > 0 {
		d.xinfo = newInfo()
		xtest := variant{loader: l, path: d.path, pkg: under, checked: map[string]*types.Package{}}
		l.variants[d.path+"_test"] = l.check(d.path+"_test", xtest, d.xtests, d.xinfo)
	}
}

// checkTestCycles records each import of an in-package test file of d that reaches d's package
// through the module's packages, directly or not: go test builds no such package.
func (l *loader) checkTestCycles(d *dir) {
	for _, file := range d.tests {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil || !l.inModule(path) {
				continue
			}
			pkg, err := l.Import(path)
			if err != nil {
				continue // the check of the test variant reports it at the import
			}
			if path == d.path || reaches(l, pkg, d.path) {
				l.errs = append(l.errs, fmt.Errorf("%s: import cycle not allowed in test: %s imports %s",
					l.fset.PositionFor(spec.Path.Pos(), false), path, d.path))
			}
		}
	}
}

// reaches reports whether pkg, a package of the module, imports the package target, directly or
// through other packages of the module, each walked once.
func reaches(l *loader, pkg *types.Package, target string) bool {
	seen := map[string]bool{}
	var walk func(pkg *types.Package) bool
	walk = func(pkg *types.Package) bool {
		for _, imp := range pkg.Imports() {
			switch {
			case imp.Path() == target:
				return true
			case seen[imp.Path()] || !l.inModule(imp.Path()):
			default:
				seen[imp.Path()] = true
				if walk(imp) {
					return true
				}
			}
		}
		return false
	}
	return walk(pkg)
}

// modelOf returns the model of a walked package: its non-test files with the type information of
// the package as they build it, which go doc shows and a caller imports, its in-package test files
// with that of the variant they join, and its external test files with their package's.
func (l *loader) modelOf(d *dir) model.Package {
	files := make([]model.File, 0, len(d.files)+len(d.tests)+len(d.xtests))
	for _, f := range d.files {
		files = append(files, model.NewFile(l.fset.PositionFor(f.Package, false).Filename, f, d.info, false))
	}
	for _, f := range d.tests {
		files = append(files, model.NewFile(l.fset.PositionFor(f.Package, false).Filename, f, d.tinfo, true))
	}
	for _, f := range d.xtests {
		files = append(files, model.NewFile(l.fset.PositionFor(f.Package, false).Filename, f, d.xinfo, true))
	}
	slices.SortFunc(files, func(a, b model.File) int { return strings.Compare(a.Name(), b.Name()) })
	return model.NewPackage(d.path, d.name, files)
}

// variant resolves imports as an external test package sees them, as go test builds it: the
// package under test to its variant with test files, every package of the module that imports
// the package under test, directly or not, to a package checked anew against that variant, and
// everything else as the loader does.
type variant struct {
	loader  *loader
	path    string
	pkg     *types.Package
	checked map[string]*types.Package // the packages of the module checked anew, by import path
}

// Import implements types.Importer.
func (v variant) Import(path string) (*types.Package, error) {
	return v.ImportFrom(path, "", 0)
}

// ImportFrom implements types.ImporterFrom.
func (v variant) ImportFrom(path, from string, mode types.ImportMode) (*types.Package, error) {
	if path == v.path {
		return v.pkg, nil
	}
	if pkg, ok := v.checked[path]; ok {
		return pkg, nil
	}
	pkg, err := v.loader.ImportFrom(path, from, mode)
	if err != nil || !v.loader.inModule(path) || !reaches(v.loader, pkg, v.path) {
		return pkg, err
	}
	// The loader has checked the package once and recorded its errors, an import cycle among them;
	// this check finds the same errors again, and the loader reports each once.
	again := v.loader.check(path, v, v.loader.dirs[path].files, newInfo())
	v.checked[path] = again
	return again, nil
}

// Import implements types.Importer.
func (l *loader) Import(path string) (*types.Package, error) {
	return l.ImportFrom(path, "", 0)
}

// ImportFrom implements types.ImporterFrom: the module's packages from its directories, with
// their bodies and type information; the standard library from std, without bodies, and never a
// package of GOROOT's vendor directory. A path go rejects as malformed resolves to nothing, so
// that no file outside the module is read for it.
func (l *loader) ImportFrom(path, _ string, _ types.ImportMode) (*types.Package, error) {
	if path == "unsafe" {
		l.standard[path] = true
		return types.Unsafe, nil
	}
	if pkg, ok := l.checked[path]; ok {
		return pkg, nil
	}
	if err := importPathError(path); err != nil {
		return nil, err
	}
	if l.busy[path] {
		return nil, fmt.Errorf("import cycle through %s", path)
	}
	l.busy[path] = true
	defer delete(l.busy, path)
	if l.isOpaque(path) {
		return opaquePackage(path), errOpaque
	}
	var pkg *types.Package
	var err error
	if l.inModule(path) {
		pkg, err = l.checkModule(path)
	} else {
		pkg, err = l.std.forModule(path, l.path)
	}
	if err != nil {
		return nil, err
	}
	if !l.inModule(path) {
		l.standard[path] = true
	}
	l.checked[path] = pkg
	return pkg, nil
}

func (l *loader) checkModule(path string) (*types.Package, error) {
	directory := filepath.Join(l.root, filepath.FromSlash(strings.TrimPrefix(strings.TrimPrefix(path, l.path), "/")))
	if goMod, nested := l.nestedModule(directory); nested {
		return nil, fmt.Errorf("%s is in the nested module %s; ssca loads no other module", path, goMod)
	}
	d, found := l.parseDir(path, directory, false)
	if !found {
		return nil, fmt.Errorf("no package %s in module %s", path, l.path)
	}
	if d.unparsed {
		// What checking the files that parsed would report follows from those that did not.
		return nil, errBroken
	}
	d.info = newInfo()
	return l.check(path, l, d.files, d.info), nil
}

// errBroken is what the loader answers an import of a package of the module whose files do not
// parse with; the syntax errors are reported, and the report of the import is dropped.
var errBroken = errors.New("its files do not parse")

// nestedModule returns the go.mod, relative to the module's root, of the nearest nested module that
// holds directory, a directory below the module's root: one between the root and directory, or
// directory itself, that holds a go.mod.
func (l *loader) nestedModule(directory string) (string, bool) {
	below := l.root + string(filepath.Separator)
	for current := directory; strings.HasPrefix(current, below); current = filepath.Dir(current) {
		goMod := filepath.Join(current, "go.mod")
		if _, err := os.Stat(goMod); err == nil {
			return filepath.ToSlash(strings.TrimPrefix(goMod, below)), true
		}
	}
	return "", false
}
