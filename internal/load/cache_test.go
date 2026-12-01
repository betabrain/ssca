package load

import (
	"errors"
	"go/build"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// The modules a standard library keeps (spec ADR-0004, cache.go), tested in the package: each
// test but the last hands the loader a standard library of its own, so that it alone holds the
// modules the test loads.

func Test_nevrw8tgk6_ASecondLoadOfAnUnchangedModuleTakesTheFirstOnesLoad(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh standard library, and the module loaded once against it.
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))
	first, _, _, err := loadCached(stringsModule, std)
	if err != nil {
		t.Fatalf("first load: %v", err)
	}

	// Act
	second, _, _, err := loadCached(stringsModule, std)
	// Assert
	if err != nil {
		t.Fatalf("second load: %v", err)
	}
	if first.Fset() == nil || second.Fset() != first.Fset() || len(first.Packages()) != 1 || len(second.Packages()) != 1 ||
		second.Packages()[0].Files()[0].Info() != first.Packages()[0].Files()[0].Info() {
		t.Errorf("the second load has a file set or type information of its own; want the first load's")
	}
}

func Test_yavjncm8d2_LoadsOfOneKeyAtOnceRunOneLoad(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh standard library, and a load that counts its runs and fails with a value of
	// its own, which every Load of the key should get.
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))
	var runs atomic.Int32
	failure := errors.New("the one load")
	load := func() result {
		runs.Add(1)
		return result{err: failure}
	}

	// Act
	results := loadKeyAtOnce(std, moduleKey{root: "/m", fingerprint: "f"}, 16, load)

	// Assert
	if runs.Load() != 1 {
		t.Errorf("%d loads ran, want one", runs.Load())
	}
	for i, r := range results {
		if !errors.Is(r.err, failure) {
			t.Errorf("Load %d got %v, want the one load's result", i, r.err)
		}
	}
}

func Test_snxjaxmmze_AFailedLoadIsKeptUnderItsKey(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh standard library holding a load of the key that failed.
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))
	key := moduleKey{root: "/m", fingerprint: "f"}
	failure := errors.New("the failed load")
	std.loaded(key, func() result { return result{err: failure} })
	var runs atomic.Int32

	// Act
	r := std.loaded(key, func() result {
		runs.Add(1)
		return result{}
	})

	// Assert
	if runs.Load() != 0 || !errors.Is(r.err, failure) {
		t.Errorf("a later Load ran %d loads and got %v; want none and the failed load's error", runs.Load(), r.err)
	}
}

func Test_b416yfk33k_ALoadBelowTheRootTakesTheLoadOfTheRoot(t *testing.T) {
	// Not parallel: it changes the directory the test runs in.
	// Arrange: a fresh standard library, testdata/load/tree loaded by its root from here, and the
	// test then in a directory below the root.
	std := newStdlib(hostContext(), os.DirFS(build.Default.GOROOT))
	first, _, _, err := loadCached("../../testdata/load/tree", std)
	if err != nil {
		t.Fatalf("load by the root: %v", err)
	}
	t.Chdir("../../testdata/load/tree/a/b")

	// Act
	second, _, _, err := loadCached("", std)
	// Assert
	if err != nil {
		t.Fatalf("load below the root: %v", err)
	}
	if first.Fset() == nil || second.Fset() != first.Fset() {
		t.Errorf("the load below the root has a file set of its own; want the load by the root's")
	}
}

func Test_w99nye80sy_LoadKeepsTheModuleBesideTheHostsStandardLibrary(t *testing.T) {
	t.Parallel()
	// Arrange: the module's root as the cache names it.
	root, err := filepath.Abs(stringsModule)
	if err != nil {
		t.Fatal(err)
	}

	// Act
	_, _, _, err = Load(stringsModule, nil, nil, nil, "")
	// Assert
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !keeps(hostStdlib(), root) {
		t.Errorf("the standard library of the host's configuration keeps no load of %s, done, after a Load of it", root)
	}
}

// keeps reports whether std keeps a load of the module whose root is root, done.
func keeps(std *stdlib, root string) bool {
	std.mu.Lock()
	defer std.mu.Unlock()
	for key, l := range std.modules {
		if key.root != root {
			continue
		}
		select {
		case <-l.done:
			return l.err == nil && len(l.module.Packages()) > 0
		default:
		}
	}
	return false
}

// loadKeyAtOnce runs n Loads of key on std at once, each with load, and returns what each got.
func loadKeyAtOnce(std *stdlib, key moduleKey, n int, load func() result) []result {
	results := make([]result, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { results[i] = std.loaded(key, load) })
	}
	wg.Wait()
	return results
}
