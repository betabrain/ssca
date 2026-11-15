package load

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/types"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The standard-library cache (decision nehegqjq), tested in the package: a test hands the loader a
// GOROOT file system of its own, which counts what is opened, and caches that no other test shares.
// Patterns are relative to this directory, where go test runs.

// stringsModule is a fixture module whose one file imports strings, whose directory in GOROOT holds
// test files.
const stringsModule = "../../testdata/load/prefix/..."

func Test_gnmqewhd_SecondLoadOpensNoFileUnderGoroot(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh cache over a counting GOROOT, warmed by one Load.
	goroot := countingGoroot()
	std := newStdlib(hostContext(), goroot)
	if _, _, err := loadWith(stringsModule, std); err != nil {
		t.Fatalf("first load: %v", err)
	}
	first := len(goroot.opened())

	// Act
	_, _, err := loadWith(stringsModule, std)
	// Assert
	if err != nil {
		t.Fatalf("second load: %v", err)
	}
	if second := len(goroot.opened()) - first; first == 0 || second != 0 {
		t.Errorf("the first Load opened %d files under GOROOT and the second %d, want some and none", first, second)
	}
}

func Test_zqrxyaca_GoBuildOpensNoTestFileUnderGoroot(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh cache over a counting GOROOT.
	goroot := countingGoroot()
	std := newStdlib(hostContext(), goroot)

	// Act
	_, _, err := loadWith(stringsModule, std)
	// Assert
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	opened := goroot.opened()
	tests := slices.DeleteFunc(slices.Clone(opened), func(name string) bool { return !strings.HasSuffix(name, "_test.go") })
	if len(opened) == 0 || len(tests) > 0 {
		t.Errorf("opened %d files under GOROOT, %d of them test files %q; want some and no test file", len(opened), len(tests), tests)
	}
}

func Test_d9afpvqh_ImportOnlyGorootVendorsFails(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		warm    string // a Load made before on the same cache, "" for none
		pattern string
		want    string
	}{
		{
			"fresh, beside an import of net", "", "../../testdata/load/besidenet/...",
			"golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module besidenet",
		},
		{
			"warm after a Load of net", "../../testdata/load/usesnet/...", "../../testdata/load/vendoredonly/...",
			"golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module vendoredonly",
		},
		{
			"by its directory below GOROOT/src", "", "../../testdata/load/vendorpath/...",
			"vendor/golang.org/x/net/dns/dnsmessage is neither in the standard library nor in module vendorpath",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange: a fresh cache, warmed by tc.warm; net imports golang.org/x/net/dns/dnsmessage,
			// which GOROOT vendors.
			std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))
			if tc.warm != "" {
				if _, _, err := loadWith(tc.warm, std); err != nil {
					t.Fatalf("warm load: %v", err)
				}
			}

			// Act
			_, _, err := loadWith(tc.pattern, std)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("load %s: %v, want an error containing %q", tc.pattern, err, tc.want)
			}
		})
	}
}

func Test_bm8g0nn3_WarmCacheLoadsEveryFixtureAsAFreshOne(t *testing.T) {
	t.Parallel()
	// Arrange: every fixture module, each loaded with a fresh cache, and an order drawn from a
	// seeded source for one cache that each Load leaves warmer.
	fixtures := fixtureModules(t)
	fresh := loadFresh(fixtures)
	order := slices.Clone(fixtures)
	rand.New(rand.NewPCG(1, 2)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))

	// Act
	warm := loadInOrder(order, std)

	// Assert
	for _, fixture := range fixtures {
		if warm[fixture] != fresh[fixture] {
			t.Errorf("%s from a warm cache:\n%s\nfrom a fresh one:\n%s", fixture, warm[fixture], fresh[fixture])
		}
	}
}

func Test_c4t8gsq1_LoadsAtOnceShareOneCache(t *testing.T) {
	t.Parallel()
	// Arrange: every fixture module, each loaded with a fresh cache, and one fresh cache for all.
	fixtures := fixtureModules(t)
	fresh := loadFresh(fixtures)
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))

	// Act
	together := loadAtOnce(fixtures, std)

	// Assert
	for _, fixture := range fixtures {
		if together[fixture] != fresh[fixture] {
			t.Errorf("%s loaded at once with the others:\n%s\nalone from a fresh cache:\n%s", fixture, together[fixture], fresh[fixture])
		}
	}
}

func Test_axabpry3_LoadFillsTheProcessWideCache(t *testing.T) {
	t.Parallel()
	// Arrange: nothing; Load takes the cache of the host's configuration, which every Load of this
	// process shares.

	// Act
	_, _, err := Load(stringsModule)
	// Assert
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !holds(hostStdlib(), "strings") {
		t.Errorf("the cache of the host's configuration does not hold strings, checked, after a Load that imports it")
	}
}

// holds reports whether std has checked the package of dir.
func holds(std *stdlib, dir string) bool {
	std.mu.Lock()
	f := std.pkgs[dir]
	std.mu.Unlock()
	if f == nil {
		return false
	}
	select {
	case <-f.done:
		return f.pkg != nil && f.pkg.Path() == dir
	default:
		return false
	}
}

// counting is GOROOT as a file system that records the name of every file and directory opened
// through it. It offers Open alone, so that every read, listing and stat goes through Open.
type counting struct {
	fsys  fs.FS
	mu    sync.Mutex
	names []string
}

func countingGoroot() *counting { return &counting{fsys: os.DirFS(build.Default.GOROOT)} }

func (c *counting) Open(name string) (fs.File, error) {
	c.mu.Lock()
	c.names = append(c.names, name)
	c.mu.Unlock()
	return c.fsys.Open(name)
}

// opened returns the names opened so far, in order.
func (c *counting) opened() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.names)
}

// fixtureModules returns the pattern of every module under ssca's testdata, in path order.
func fixtureModules(t *testing.T) []string {
	t.Helper()
	var patterns []string
	err := filepath.WalkDir("../../testdata", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "go.mod" {
			patterns = append(patterns, filepath.ToSlash(filepath.Dir(path))+"/...")
		}
		return nil
	})
	if err != nil || len(patterns) == 0 {
		t.Fatalf("fixture modules: %q, %v", patterns, err)
	}
	return patterns
}

// loadFresh loads each pattern with a fresh cache of its own, all at once, and returns what each
// Load gave, rendered.
func loadFresh(patterns []string) map[string]string {
	return loadConcurrently(patterns, func() *stdlib { return newStdlib(hostContext(), os.DirFS(build.Default.GOROOT)) })
}

// loadAtOnce loads every pattern at once on std and returns what each Load gave, rendered.
func loadAtOnce(patterns []string, std *stdlib) map[string]string {
	return loadConcurrently(patterns, func() *stdlib { return std })
}

func loadConcurrently(patterns []string, cache func() *stdlib) map[string]string {
	rendered := make([]string, len(patterns))
	var wg sync.WaitGroup
	for i, pattern := range patterns {
		wg.Go(func() { rendered[i] = loadRendered(pattern, cache()) })
	}
	wg.Wait()
	results := map[string]string{}
	for i, pattern := range patterns {
		results[pattern] = rendered[i]
	}
	return results
}

// loadInOrder loads the patterns one after another on std and returns what each Load gave,
// rendered.
func loadInOrder(patterns []string, std *stdlib) map[string]string {
	results := map[string]string{}
	for _, pattern := range patterns {
		results[pattern] = loadRendered(pattern, std)
	}
	return results
}

// loadRendered loads pattern on std and writes what Load returned as text: its error, or each
// package with its files, their imports and whether each is of the standard library, and the object
// of every identifier and the type and value of every expression, by position.
func loadRendered(pattern string, std *stdlib) string {
	module, _, err := loadWith(pattern, std)
	if err != nil {
		return "error: " + err.Error()
	}
	var b strings.Builder
	for _, pkg := range module.Packages() {
		fmt.Fprintf(&b, "package %s %s\n", pkg.Path(), pkg.Name())
		for _, file := range pkg.Files() {
			fmt.Fprintf(&b, "file %s test=%t\n", file.Name(), file.IsTest())
			for _, spec := range file.Syntax().Imports {
				path, unquoteErr := strconv.Unquote(spec.Path.Value)
				if unquoteErr != nil {
					path = spec.Path.Value
				}
				fmt.Fprintf(&b, "import %s standard=%t\n", path, module.IsStandard(path))
			}
			info := file.Info()
			ast.Inspect(file.Syntax(), func(n ast.Node) bool {
				expr, ok := n.(ast.Expr)
				if !ok {
					return true
				}
				at := module.Fset().Position(expr.Pos())
				if id, ok := expr.(*ast.Ident); ok {
					if obj := info.ObjectOf(id); obj != nil {
						fmt.Fprintf(&b, "%s %s: %s\n", at, id.Name, types.ObjectString(obj, nil))
					}
				}
				if tv, ok := info.Types[expr]; ok {
					fmt.Fprintf(&b, "%s: %s %v\n", at, tv.Type, tv.Value)
				}
				return true
			})
		}
	}
	return b.String()
}
