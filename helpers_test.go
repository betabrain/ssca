package ssca_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"d9s.ch/golang-stack/ssca"
)

// recorder is a testing.TB that keeps what ssca reports instead of failing the test, so that a
// test can compare the failures of a rule with the ones it expects. Every other method goes to the
// test's own TB. Like testing's own TB it remembers the functions that called Helper, and records
// for each failure the function it would be reported at: the first caller that is no helper.
type recorder struct {
	testing.TB
	errors  []string
	fatals  []string
	helpers map[string]bool
	callers []string
}

func record(t *testing.T) *recorder { return &recorder{TB: t, helpers: map[string]bool{}} }

func (r *recorder) Helper() {
	if pc, _, _, ok := runtime.Caller(1); ok {
		r.helpers[runtime.FuncForPC(pc).Name()] = true
	}
}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
	r.callers = append(r.callers, r.reportedAt())
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
	r.callers = append(r.callers, r.reportedAt())
}

// reportedAt is the function a failure is reported at: the first caller of Errorf or Fatalf that
// did not call Helper.
func (r *recorder) reportedAt() string {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	for {
		frame, more := frames.Next()
		if !r.helpers[frame.Function] {
			return frame.Function
		}
		if !more {
			return ""
		}
	}
}

// loaded loads the module the options name and fails the test on an error: a module that does not
// load is no fixture to judge.
func loaded(t testing.TB, options ...ssca.Option) ssca.Code {
	t.Helper()
	code, err := ssca.Load(options...)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// cacheOptOut is ssca's one opt-out of its own defaults: internal/load's stdlibs, the standard
// library and the modules loaded against it, the one package-level var decision nehegqjq allows.
func cacheOptOut() ssca.Option {
	return ssca.OptOut(ssca.PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "decision nehegqjq")
}

// own loads ssca itself, with its one opt-out, and fails the test on an error.
func own(t testing.TB) ssca.Code {
	t.Helper()
	return loaded(t, cacheOptOut())
}

// wantLoadError fails the test unless err is a LoadError whose text contains want; with want "",
// unless err is nil.
func wantLoadError(t *testing.T, err error, want string) {
	t.Helper()
	var loadErr ssca.LoadError
	switch {
	case want == "" && err != nil:
		t.Errorf("Load: %v, want no error", err)
	case want != "" && (!errors.As(err, &loadErr) || !strings.Contains(err.Error(), want)):
		t.Errorf("Load: %v, want a LoadError containing %q", err, want)
	}
}

// problemsOf returns the problems of err, a LoadError, or nil for any other error.
func problemsOf(err error) []string {
	var loadErr ssca.LoadError
	if !errors.As(err, &loadErr) {
		return nil
	}
	return loadErr.Problems()
}

// wantProblems fails the test unless err is a LoadError whose problems are exactly want, in order;
// with want nil, unless err is nil.
func wantProblems(t *testing.T, err error, want []string) {
	t.Helper()
	var loadErr ssca.LoadError
	switch {
	case want == nil && err != nil:
		t.Errorf("Load: %v, want no error", err)
	case want != nil && (!errors.As(err, &loadErr) || !slices.Equal(loadErr.Problems(), want)):
		t.Errorf("Load: %v\nwant a LoadError whose problems are:\n%s", err, strings.Join(want, "\n"))
	}
}

// wantProblemsEndingIn fails the test unless err is a LoadError whose problems end, in order, in
// want, one each: a module that writeModule writes lies in a temporary directory, whose path the
// problems name relative to the test's.
func wantProblemsEndingIn(t *testing.T, err error, want []string) {
	t.Helper()
	problems := problemsOf(err)
	ok := len(problems) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = strings.HasSuffix(problems[i], want[i])
	}
	if !ok {
		t.Errorf("Load: %v\nwant a LoadError whose problems end in:\n%s", err, strings.Join(want, "\n"))
	}
}

// wantLoadErrorText fails the test unless err is a LoadError whose text is want.
func wantLoadErrorText(t *testing.T, err error, want string) {
	t.Helper()
	var loadErr ssca.LoadError
	if !errors.As(err, &loadErr) || err.Error() != want {
		t.Errorf("Load: %v, want a LoadError %q", err, want)
	}
}

// checker is a rule of any kind, ready to be checked.
type checker interface{ Check(t testing.TB) }

// checkEach checks every rule through t.
func checkEach(t testing.TB, rules []checker) {
	for _, rule := range rules {
		rule.Check(t)
	}
}

// wantErrors fails the test unless the recorded errors are exactly want, in order.
func wantErrors(t *testing.T, r *recorder, want []string) {
	t.Helper()
	if len(r.fatals) > 0 {
		t.Errorf("fatal failures %q, want none", r.fatals)
	}
	if !slices.Equal(r.errors, want) {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(r.errors, "\n"), strings.Join(want, "\n"))
	}
}

// wantErrorsEndingIn fails the test unless nothing is fatal and the recorded errors end, in order,
// in want, one each: a module that writeModule writes lies in a temporary directory, whose path
// the reports name relative to the test's.
func wantErrorsEndingIn(t *testing.T, r *recorder, want []string) {
	t.Helper()
	ok := len(r.fatals) == 0 && len(r.errors) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = strings.HasSuffix(r.errors[i], want[i])
	}
	if !ok {
		t.Errorf("fatal failures %q and errors:\n%s\nwant no fatal one and errors ending in:\n%s",
			r.fatals, strings.Join(r.errors, "\n"), strings.Join(want, "\n"))
	}
}

// shaped returns the body of a test in the shape Load wants, for the modules the tests write: its
// Arrange opening with arrange, statements each ending in a newline, then each marker once and in
// order, one Act, and an Assert that can fail through t.
func shaped(arrange string) string {
	return "\t// Arrange\n" + arrange + "\twant := 1\n\n\t// Act\n\tgot := len(\"a\")\n\n" +
		"\t// Assert\n\tif got != want {\n\t\tt.Errorf(\"got %d\", got)\n\t}\n"
}

// writeModule writes files, by slash-separated path, into a fresh temporary directory and returns
// the directory.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// importsOf returns the import paths of every Go file below dir, testdata excluded, by file.
func importsOf(dir string) (map[string][]string, error) {
	imports := map[string][]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		paths := []string{}
		for _, spec := range file.Imports {
			p, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			paths = append(paths, p)
		}
		imports[filepath.ToSlash(path)] = paths
		return nil
	})
	return imports, err
}

// methodsOf returns the names of the methods declared in the non-test files of the package in dir,
// by the name of their receiver's type.
func methodsOf(dir string) (map[string][]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	methods := map[string][]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
				continue
			}
			recv := fn.Recv.List[0].Type
			if star, ok := recv.(*ast.StarExpr); ok {
				recv = star.X
			}
			if id, ok := recv.(*ast.Ident); ok {
				methods[id.Name] = append(methods[id.Name], fn.Name.Name)
			}
		}
	}
	return methods, nil
}
