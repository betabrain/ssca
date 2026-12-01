package load

import (
	"errors"
	"path/filepath"
	"testing"
)

// The loads of several build configurations (spec ADR-0008): each kept beside its
// configuration's standard library, and taken again whatever the order they are declared in.

func Test_xhzcvfm6ra_LoadKeepsTheModuleBesideEachConfigurationsStandardLibrary(t *testing.T) {
	t.Parallel()
	// Arrange: the module's root as the cache names it, and two configurations.
	root, rootErr := filepath.Abs(stringsModule)
	linux, linuxErr := NewConfig("linux/amd64", nil)
	plan9, plan9Err := NewConfig("plan9/386", nil)
	if err := errors.Join(rootErr, linuxErr, plan9Err); err != nil {
		t.Fatal(err)
	}

	// Act
	_, _, _, err := Load(stringsModule, []Config{linux, plan9}, nil, nil, "")
	// Assert
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for _, config := range []Config{linux, plan9} {
		if !keeps(stdlibs.of(config.context()), root) {
			t.Errorf("the standard library of %s keeps no load of %s, done, after a Load of it", config.name(), root)
		}
	}
}

func Test_dtjkk4mhs9_TheSameConfigurationsInAnotherOrderTakeTheSameLoads(t *testing.T) {
	t.Parallel()
	// Arrange: a fresh shelf, and the module loaded on it for two configurations.
	linux, linuxErr := NewConfig("linux/amd64", nil)
	plan9, plan9Err := NewConfig("plan9/386", nil)
	if err := errors.Join(linuxErr, plan9Err); err != nil {
		t.Fatal(err)
	}
	s := newShelf()
	first, _, _, err := s.load(stringsModule, []Config{linux, plan9}, nil, nil, "")
	if err != nil || len(first) != 2 {
		t.Fatalf("first load: %d modules, %v", len(first), err)
	}

	// Act
	second, _, _, err := s.load(stringsModule, []Config{plan9, linux}, nil, nil, "")

	// Assert
	if err != nil || len(second) != 2 {
		t.Fatalf("second load: %d modules, %v", len(second), err)
	}
	for i, j := range []int{1, 0} {
		if second[i].Fset() != first[j].Fset() || second[i].Packages()[0].Files()[0].Info() != first[j].Packages()[0].Files()[0].Info() {
			t.Errorf("configuration %d of the second load has a file set or type information of its own; want the first load's", i)
		}
	}
}
