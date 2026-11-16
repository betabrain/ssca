// Package load is ssca's edge: it resolves a pattern against the working directory, reads the
// module's go.mod, picks the files with go/build (cgo disabled), parses them with go/parser and
// type-checks them with go/types, the standard library from GOROOT's source, once per process and
// shared by every Load (stdlib.go). It is the only package of ssca that touches the file system,
// and it runs no program.
package load

import (
	"bytes"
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
	"slices"
	"strconv"
	"strings"
	"sync"

	"10kpm/ssca/internal/model"
)

// Load loads the packages pattern names, relative to the working directory: a directory, or a
// directory and every directory below it with "/...", skipping directories named testdata or
// vendor, starting with "." or "_", nested modules, and those go.mod ignores. It returns every
// error it finds, each naming its position in the file as it is, whatever //line directives say,
// joined. With the module it returns an importer that goes on resolving
// import paths as the module's files import them, a package the Load did not check included. A
// package of a module that go.mod requires is opaque (requires.go).
func Load(pattern string) (model.Module, types.Importer, error) {
	return loadWith(pattern, hostStdlib())
}

// hostContext is the build configuration of the host, with cgo disabled.
func hostContext() build.Context {
	ctxt := build.Default
	ctxt.CgoEnabled = false
	return ctxt
}

// hostStdlib is the standard library of the host's configuration that every Load shares.
func hostStdlib() *stdlib { return stdlibs.of(hostContext()) }

// loadWith loads pattern as Load does, taking the standard library from std. Nothing of the
// module is kept in std: its packages, files and type information are built anew.
func loadWith(pattern string, std *stdlib) (model.Module, types.Importer, error) {
	wd, err := os.Getwd()
	if err != nil {
		return model.Module{}, nil, fmt.Errorf("working directory: %w", err)
	}
	base, recursive := strings.CutSuffix(pattern, "/...")
	if pattern == "..." {
		base, recursive = ".", true
	}
	if !filepath.IsAbs(base) {
		base = filepath.Join(wd, base)
	}
	base = filepath.Clean(base)
	l := &loader{
		fset: token.NewFileSet(), wd: wd, ctxt: hostContext(), std: std, checked: map[string]*types.Package{},
		variants: map[string]*types.Package{}, busy: map[string]bool{}, standard: map[string]bool{},
		dirs: map[string]*dir{}, opaque: map[token.Pos]bool{},
	}
	if !isDir(base) {
		return model.Module{}, nil, fmt.Errorf("directory %s does not exist", l.rel(base))
	}
	if moduleErr := l.findModule(base); moduleErr != nil {
		return model.Module{}, nil, moduleErr
	}
	dirs, err := l.directories(base, recursive)
	if err != nil {
		return model.Module{}, nil, err
	}
	module, err := l.load(pattern, dirs)
	if err != nil {
		return model.Module{}, nil, err
	}
	return module, &importer{l: l}, nil
}

// loader holds the state of one Load and of its importer; nothing survives them but what std
// keeps.
type loader struct {
	fset     *token.FileSet
	wd       string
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
	// unparsed tells that a non-test file did not parse; complete that the directory holds no
	// source but Go's, so that go build tells the compiler it has the whole package.
	unparsed, complete bool
}

func (l *loader) rel(path string) string {
	if rel, err := filepath.Rel(l.wd, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

// findModule finds the go.mod at or above start and reads the module path and go version.
func (l *loader) findModule(start string) error {
	for current := start; ; {
		data, err := os.ReadFile(filepath.Join(current, "go.mod")) //nolint:gosec // reading the module the test names is the loader's job
		if err == nil {
			l.root = current
			return l.readGoMod(current, string(data))
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("read %s: %w", l.rel(filepath.Join(current, "go.mod")), err)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return fmt.Errorf("no go.mod in %s or any directory above it", l.rel(start))
		}
		current = parent
	}
}

// readGoMod reads go.mod's module path, its go version, the paths of the modules it requires and
// the directories it ignores, by lines and in blocks; it ignores every other directive. A
// parenthesis is a token of its own, as go reads it: require( opens a block.
func (l *loader) readGoMod(dir, text string) error {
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
		return fmt.Errorf("%s: no module line", l.rel(filepath.Join(dir, "go.mod")))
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

// directories lists base, and with recursive every directory below it that the pattern reaches:
// base too only when go.mod does not ignore it.
func (l *loader) directories(base string, recursive bool) ([]string, error) {
	if !recursive {
		return []string{base}, nil
	}
	var dirs []string
	err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if l.ignored(path) {
			return filepath.SkipDir
		}
		if path != base {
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
		return nil, fmt.Errorf("walk %s: %w", l.rel(base), err)
	}
	return dirs, nil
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

// inModule reports whether an import path names a package of the module.
func (l *loader) inModule(path string) bool {
	return path == l.path || strings.HasPrefix(path, l.path+"/")
}

func (l *loader) load(pattern string, dirs []string) (model.Module, error) {
	var matched []*dir
	for _, directory := range dirs {
		d, found := l.parseDir(l.importPath(directory), directory)
		if found {
			matched = append(matched, d)
		}
	}
	if len(l.errs) > 0 {
		return model.Module{}, l.joined()
	}
	if len(matched) == 0 {
		return model.Module{}, fmt.Errorf("pattern %q matches no packages", pattern)
	}
	slices.SortFunc(matched, func(a, b *dir) int { return strings.Compare(a.path, b.path) })
	for _, d := range matched {
		l.checkVariants(d)
	}
	l.checkBuild(matched)
	if len(l.errs) > 0 {
		return model.Module{}, l.joined()
	}
	packages := make([]model.Package, 0, len(matched))
	for _, d := range matched {
		packages = append(packages, l.modelOf(d))
	}
	return model.NewModule(l.fset, packages, l.imported(matched), l.standard), nil
}

// imported returns the packages of the module that the loader checked and are not matched, the
// ones the matched packages import, directly or not, with their non-test files, by import path.
func (l *loader) imported(matched []*dir) []model.Package {
	var out []model.Package
	for path, d := range l.dirs {
		if slices.Contains(matched, d) {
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
// directory holds no Go package.
func (l *loader) parseDir(path, directory string) (*dir, bool) {
	if d, ok := l.dirs[path]; ok {
		return d, true
	}
	pkg, err := l.ctxt.ImportDir(directory, 0)
	var noGo *build.NoGoError
	if errors.As(err, &noGo) {
		return nil, false
	}
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", l.rel(directory), err))
		return nil, false
	}
	// go/build names a package of external test files alone by them, without the _test suffix.
	d := &dir{path: path, name: pkg.Name}
	d.files = l.parseFiles(directory, pkg.GoFiles, parser.ParseComments, l.rel)
	d.tests = l.parseFiles(directory, pkg.TestGoFiles, parser.ParseComments, l.rel)
	d.xtests = l.parseFiles(directory, pkg.XTestGoFiles, parser.ParseComments, l.rel)
	d.unparsed = len(d.files) < len(pkg.GoFiles)
	d.complete = len(slices.Concat(pkg.CgoFiles, pkg.CFiles, pkg.CXXFiles, pkg.MFiles, pkg.FFiles, pkg.SFiles,
		pkg.SysoFiles, pkg.SwigFiles, pkg.SwigCXXFiles)) == 0
	for _, file := range slices.Concat(d.files, d.tests, d.xtests) {
		l.checkInternal(path, file)
		l.markOpaque(file)
	}
	l.dirs[path] = d
	return d, true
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

// parseFiles parses the named files of a directory, each under the name display gives its path,
// and records every syntax error.
func (l *loader) parseFiles(directory string, names []string, mode parser.Mode, display func(string) string) []*ast.File {
	files := make([]*ast.File, 0, len(names))
	for _, name := range names {
		path := filepath.Join(directory, name)
		src, err := os.ReadFile(path) //nolint:gosec // reading the files the test names is the loader's job
		if err != nil {
			l.errs = append(l.errs, fmt.Errorf("read %s: %w", l.rel(path), err))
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

// checkVariants type-checks a matched package as go test builds it: the package, the package with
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

// modelOf returns the model of a matched package: its non-test files with the type information of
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
	d, found := l.parseDir(path, directory)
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

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
