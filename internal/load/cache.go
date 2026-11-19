package load

import (
	"errors"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"sync"

	"d9s.ch/golang-stack/ssca/internal/model"
)

// The modules loaded against one standard library (decision nehegqjq). A loaded module is kept
// beside the standard library its type information was checked against, under its root and a
// fingerprint of its files, and served to every Load of that root whose walk finds the same files
// again. So a module is parsed and type-checked once per process while its files are unchanged,
// and once more after a file of it is added, removed or rewritten with another size, mode or
// modification time. A rewrite that keeps all three goes unseen: the files are not read to tell.
// A load that failed is kept as well and fails every Load of its key with the same problems.
//
// What a load keeps names files by their absolute paths; each Load names them relative to its own
// working directory, so one load serves a test that changed its directory as well.
//
// A module is kept once for each configuration it is loaded for, beside that configuration's
// standard library, and the loads of one key under every configuration of a shelf parse into one
// file set, which the shelf keeps under the key: a Load of several configurations returns a module
// for each whose positions one file set resolves, so that a violation in a file two of them build
// is told by its position as one.

// moduleKey is what a loaded module is kept under.
type moduleKey struct {
	root        string // the module's root, absolute
	fingerprint string // of the files in the directories the walk of the module lists (loader.walk)
}

// result is what one load of a module for one configuration gave: the module and its importer, or
// the problems found; and, either way, the files of the directories its walk lists that the
// configuration's constraints leave out, and the refusals of the fixed defaults of refusals.go and,
// once the module type-checks, the judge's, whatever opt-outs a Load names.
type result struct {
	module  model.Module
	imports types.Importer
	err     error             // the problems, joined, naming files by their absolute paths
	unbuilt []string          // absolute paths
	scripts map[string]string // the walked .go files behind //go:build ignore alone, by absolute path, each's scope
	refused []Refusal         // each naming its file by its absolute path, the judge's after refusals.go's
}

// fileSets holds the file set of each module key, which the loads of that key under every
// configuration share.
type fileSets struct {
	mu   sync.Mutex
	sets map[moduleKey]*token.FileSet
}

func newFileSets() *fileSets { return &fileSets{sets: map[moduleKey]*token.FileSet{}} }

// of returns the file set of key, a new one for a key it does not hold yet, and a new one on every
// call of a nil fileSets.
func (f *fileSets) of(key moduleKey) *token.FileSet {
	if f == nil {
		return token.NewFileSet()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	fset, ok := f.sets[key]
	if !ok {
		fset = token.NewFileSet()
		f.sets[key] = fset
	}
	return fset
}

// loading is the result of one load of a module, published when done is closed.
type loading struct {
	done chan struct{}
	result
}

// loaded returns the result kept under key, running load when no Load has started to load it,
// while the Loads of the same key that start meanwhile wait for its result.
func (s *stdlib) loaded(key moduleKey, load func() result) result {
	s.mu.Lock()
	l, started := s.modules[key]
	if !started {
		l = &loading{done: make(chan struct{})}
		s.modules[key] = l
	}
	s.mu.Unlock()
	if !started {
		l.result = load()
		close(l.done)
	}
	<-l.done
	return l.result
}

// relative returns err, the problems a load found, joined, with every path below root, where a
// path starts at root and runs to the first character that ends a position or a quotation, named
// by rel instead.
func relative(err error, root string, rel func(string) string) error {
	problems := []error{err}
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		problems = joined.Unwrap()
	}
	out := make([]error, 0, len(problems))
	for _, problem := range problems {
		out = append(out, errors.New(relativePaths(problem.Error(), filepath.ToSlash(root), rel)))
	}
	return errors.Join(out...)
}

// relativePaths names every path in text that starts with root and lies below it by rel.
func relativePaths(text, root string, rel func(string) string) string {
	var b strings.Builder
	for {
		i := strings.Index(text, root)
		if i < 0 {
			b.WriteString(text)
			return b.String()
		}
		end := len(text)
		if j := strings.IndexFunc(text[i+len(root):], endsPath); j >= 0 {
			end = i + len(root) + j
		}
		path := text[i:end]
		b.WriteString(text[:i])
		if path == root || strings.HasPrefix(path, root+"/") {
			b.WriteString(rel(path))
		} else {
			b.WriteString(path)
		}
		text = text[end:]
	}
}

// endsPath reports whether r ends a path in a load's problem: the colon before a line, a space, a
// quotation mark or a parenthesis.
func endsPath(r rune) bool {
	return strings.ContainsRune(":\"' ()\n\t,", r)
}
