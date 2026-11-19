package load

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// stdlibs is the standard library of every build configuration a Load of this process asked for,
// with the modules loaded against it and their file sets (cache.go), shared by every Load. It is
// ssca's one package-level var besides sentinel errors and compiled regexps, by the owner's
// choice (decision nehegqjq): it holds what was read from GOROOT, which does not change while a
// process runs, and each module loaded under a fingerprint of its files, which a Load takes again
// only while its files have not changed. Every Load of ssca opts out of the PackageVar default for
// it by this name and this package's path, OptOut(PackageVar,
// "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "decision nehegqjq").
var stdlibs = newShelf() //nolint:gochecknoglobals // the process-wide standard-library cache, the one exception (decision nehegqjq)

// maxOpen bounds the files the standard library of one configuration holds open at once.
const maxOpen = 32

// shelf holds the standard library of each build configuration, and the file sets the loads of
// one module under every configuration share (cache.go).
type shelf struct {
	mu    sync.Mutex
	libs  map[configuration]*stdlib
	files *fileSets
}

// configuration is what decides which files of GOROOT build and how; cgo is always off.
type configuration struct {
	goroot, goos, goarch, releaseTags, toolTags, buildTags string
}

func newShelf() *shelf { return &shelf{libs: map[configuration]*stdlib{}, files: newFileSets()} }

// of returns the standard library of ctxt's configuration, read from ctxt.GOROOT.
func (s *shelf) of(ctxt build.Context) *stdlib {
	key := configuration{
		goroot: ctxt.GOROOT, goos: ctxt.GOOS, goarch: ctxt.GOARCH, releaseTags: strings.Join(ctxt.ReleaseTags, ","),
		toolTags: strings.Join(ctxt.ToolTags, ","), buildTags: strings.Join(ctxt.BuildTags, ","),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lib, ok := s.libs[key]
	if !ok {
		lib = newStdlib(ctxt, os.DirFS(ctxt.GOROOT))
		lib.files = s.files
		s.libs[key] = lib
	}
	return lib
}

// stdlib is the standard library of one build configuration, type-checked from GOROOT's source
// without function bodies, package by package as Loads import them. It keeps each package, or the
// error that kept it from loading, by its directory below GOROOT/src: vendor/... for a package
// GOROOT vendors. Every file it reads comes through fsys, GOROOT as a file system, and its
// positions are in a file set of its own. It also keeps the modules loaded against it (cache.go).
// It is safe for concurrent use: each package and each module is checked once, by the first Load
// that needs it, while the others wait for the result. The file set of a module's load is not its
// own: the loads of one module under every configuration of a shelf share one (cache.go), so that
// their positions resolve through it alike.
type stdlib struct {
	goroot string // GOROOT's path, as go/build and the positions name it
	fsys   fs.FS
	build  build.Context // the configuration as given, which picks the files of the modules loaded against it
	ctxt   build.Context // the configuration reading GOROOT through fsys, listing no _test.go file
	files  *fileSets     // the modules' file sets, which its shelf's other configurations share
	fset   *token.FileSet
	sizes  types.Sizes
	open   chan struct{} // one token per file or directory held open

	mu      sync.Mutex
	pkgs    map[string]*future
	lookup  map[lookup]found // where each import path was found, or that it was not
	modules map[moduleKey]*loading
}

// lookup is an import path and whether its importer is a package of GOROOT.
type lookup struct {
	path       string
	fromGoroot bool
}

// found is the directory below GOROOT/src that a lookup found, if ok.
type found struct {
	dir string
	ok  bool
}

// future is the result of one package's check, published when done is closed.
type future struct {
	done chan struct{}
	pkg  *types.Package
	err  error
}

// newStdlib returns an empty standard library of ctxt's configuration, with cgo disabled, that
// reads the files of ctxt.GOROOT from fsys.
func newStdlib(ctxt build.Context, fsys fs.FS) *stdlib {
	s := &stdlib{
		goroot: ctxt.GOROOT, fsys: fsys, fset: token.NewFileSet(), sizes: types.SizesFor("gc", ctxt.GOARCH),
		open: make(chan struct{}, maxOpen), pkgs: map[string]*future{}, lookup: map[lookup]found{},
		modules: map[moduleKey]*loading{}, files: newFileSets(),
	}
	ctxt.CgoEnabled = false
	s.build = ctxt
	ctxt.IsDir = s.isDir
	ctxt.HasSubdir = hasSubdir
	ctxt.ReadDir = s.readDir
	ctxt.OpenFile = s.openFile
	s.ctxt = ctxt
	return s
}

// forModule returns the standard-library package path as a file of the module imports it: from
// GOROOT/src/<path>, never from GOROOT's vendor directory.
func (s *stdlib) forModule(path, module string) (*types.Package, error) {
	if s.goroot == "" {
		return nil, errors.New("GOROOT is unknown, so the standard library cannot be loaded")
	}
	if inCmd(path) {
		return nil, fmt.Errorf("%s is in cmd, the go command's own module, which no module can import", path)
	}
	dir, ok := s.dirOf(path, false)
	if !ok {
		return nil, fmt.Errorf("%s is neither in the standard library nor in module %s; ssca loads no other module", path, module)
	}
	return s.get(dir)
}

// inCmd reports whether path is cmd or below it: GOROOT/src/cmd holds the module of the go command
// and its tools, which is no part of the standard library.
func inCmd(path string) bool { return path == "cmd" || strings.HasPrefix(path, "cmd/") }

// forGoroot returns the package path as a package of GOROOT imports it, which finds what GOROOT
// vendors as go does.
func (s *stdlib) forGoroot(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	dir, ok := s.dirOf(path, true)
	if !ok {
		return nil, fmt.Errorf("standard library package %s is not in GOROOT", path)
	}
	return s.get(dir)
}

// dirOf returns the directory below GOROOT/src that holds the package path: GOROOT/src/<path>, or
// for an importer in GOROOT, GOROOT/src/vendor/<path>. It looks in GOROOT once per path and
// importer kind.
func (s *stdlib) dirOf(path string, fromGoroot bool) (string, bool) {
	key := lookup{path: path, fromGoroot: fromGoroot}
	s.mu.Lock()
	result, known := s.lookup[key]
	s.mu.Unlock()
	if !known {
		result.dir, result.ok = s.findDir(path, fromGoroot)
		s.mu.Lock()
		s.lookup[key] = result
		s.mu.Unlock()
	}
	return result.dir, result.ok
}

// findDir looks for the directory of dirOf in GOROOT. A path into the vendor directory itself, or
// into cmd, is never one an importer may name.
func (s *stdlib) findDir(path string, fromGoroot bool) (string, bool) {
	if path == "vendor" || strings.HasPrefix(path, "vendor/") || inCmd(path) {
		return "", false
	}
	if s.isDirName("src/" + path) {
		return path, true
	}
	if fromGoroot && s.isDirName("src/vendor/"+path) {
		return "vendor/" + path, true
	}
	return "", false
}

// get returns the package of dir, checking it when no Load has started to.
func (s *stdlib) get(dir string) (*types.Package, error) {
	s.mu.Lock()
	f, started := s.pkgs[dir]
	if !started {
		f = &future{done: make(chan struct{})}
		s.pkgs[dir] = f
	}
	s.mu.Unlock()
	if !started {
		f.pkg, f.err = s.check(dir)
		close(f.done)
	}
	<-f.done
	return f.pkg, f.err
}

// check picks, parses and type-checks the package of dir. Its imports are read ahead, each in a
// goroutine of its own, while its files are parsed; the type-checker then takes their results, and
// every goroutine has ended before check returns.
func (s *stdlib) check(dir string) (*types.Package, error) {
	directory := filepath.Join(s.goroot, "src", filepath.FromSlash(dir))
	bp, err := s.ctxt.ImportDir(directory, 0)
	if err != nil {
		return nil, fmt.Errorf("standard library package %s: %w", dir, err)
	}
	var ahead sync.WaitGroup
	defer ahead.Wait()
	for _, imp := range bp.Imports {
		if imp != "unsafe" && imp != "C" {
			// The result is the type-checker's to take below; reading ahead only starts the check.
			ahead.Go(func() { _, _ = s.forGoroot(imp) })
		}
	}
	files, err := s.parse(directory, bp.GoFiles)
	if err != nil {
		return nil, fmt.Errorf("standard library package %s does not parse: %w", dir, err)
	}
	var errs []error
	config := &types.Config{
		Importer:         gorootImporter{s},
		IgnoreFuncBodies: true,
		Sizes:            s.sizes,
		Error:            func(err error) { errs = append(errs, err) },
	}
	pkg, _ := config.Check(dir, s.fset, files, nil) // the errors are in errs
	if len(errs) > 0 {
		return nil, fmt.Errorf("standard library package %s: %w", dir, errs[0])
	}
	return pkg, nil
}

// parse parses the named files of a directory of GOROOT, all at once.
func (s *stdlib) parse(directory string, names []string) ([]*ast.File, error) {
	files := make([]*ast.File, len(names))
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			path := filepath.Join(directory, name)
			src, err := s.read(path)
			if err != nil {
				errs[i] = err
				return
			}
			files[i], errs[i] = parser.ParseFile(s.fset, path, src, parser.SkipObjectResolution)
		})
	}
	wg.Wait()
	return files, errors.Join(errs...)
}

// gorootImporter imports for the packages of GOROOT.
type gorootImporter struct{ s *stdlib }

// Import implements types.Importer.
func (g gorootImporter) Import(path string) (*types.Package, error) { return g.s.forGoroot(path) }

// name returns the name in fsys of a path under GOROOT.
func (s *stdlib) name(path string) (string, error) {
	rel, err := filepath.Rel(s.goroot, path)
	if err != nil {
		return "", fmt.Errorf("%s is not under GOROOT %s: %w", path, s.goroot, err)
	}
	rel = filepath.ToSlash(rel)
	if !fs.ValidPath(rel) {
		return "", fmt.Errorf("%s is not under GOROOT %s", path, s.goroot)
	}
	return rel, nil
}

// read returns the content of a file under GOROOT.
func (s *stdlib) read(path string) ([]byte, error) {
	name, err := s.name(path)
	if err != nil {
		return nil, err
	}
	s.open <- struct{}{}
	defer func() { <-s.open }()
	src, err := fs.ReadFile(s.fsys, name)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return src, nil
}

// isDirName reports whether name, slash-separated below GOROOT, is a directory.
func (s *stdlib) isDirName(name string) bool {
	if !fs.ValidPath(name) {
		return false
	}
	s.open <- struct{}{}
	defer func() { <-s.open }()
	info, err := fs.Stat(s.fsys, name)
	return err == nil && info.IsDir()
}

// isDir implements build.Context.IsDir.
func (s *stdlib) isDir(path string) bool {
	name, err := s.name(path)
	return err == nil && s.isDirName(name)
}

// readDir implements build.Context.ReadDir. It leaves out every _test.go file, so that go/build
// opens none: the tests of the standard library are never loaded.
func (s *stdlib) readDir(path string) ([]fs.FileInfo, error) {
	name, err := s.name(path)
	if err != nil {
		return nil, err
	}
	s.open <- struct{}{}
	defer func() { <-s.open }()
	entries, err := fs.ReadDir(s.fsys, name)
	if err != nil {
		return nil, err
	}
	infos := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), "_test.go") {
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

// openFile implements build.Context.OpenFile, reading the whole file at once so that it is held
// open no longer than that.
func (s *stdlib) openFile(path string) (io.ReadCloser, error) {
	src, err := s.read(path)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(src)), nil
}

// hasSubdir implements build.Context.HasSubdir lexically, without the symbolic links go/build
// would otherwise resolve on the operating system's file system.
func hasSubdir(root, dir string) (string, bool) {
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}
