package ssca

import (
	"errors"
	"fmt"
	"strings"
)

// pattern is a parsed import path pattern: a path, a path and everything below it ("p/..."), or
// the standard library ("std").
type pattern struct {
	path     string
	tree     bool
	standard bool
}

// parsePatterns parses import path patterns; it rejects an empty list, an empty pattern and "..."
// anywhere but as a trailing "/...".
func parsePatterns(raw []string) ([]pattern, error) {
	if len(raw) == 0 {
		return nil, errors.New("no pattern")
	}
	patterns := make([]pattern, 0, len(raw))
	for _, text := range raw {
		if text == "std" {
			patterns = append(patterns, pattern{standard: true})
			continue
		}
		path, tree := strings.CutSuffix(text, "/...")
		if path == "" || strings.Contains(path, "...") || strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
			return nil, fmt.Errorf("invalid import path pattern %q", text)
		}
		patterns = append(patterns, pattern{path: path, tree: tree})
	}
	return patterns, nil
}

// matches reports whether path, standard library or not, matches the pattern.
func (p pattern) matches(path string, standard bool) bool {
	switch {
	case p.standard:
		return standard
	case p.tree:
		return path == p.path || strings.HasPrefix(path, p.path+"/")
	default:
		return path == p.path
	}
}

// matchesAny reports whether path matches one of the patterns.
func matchesAny(patterns []pattern, path string, standard bool) bool {
	for _, p := range patterns {
		if p.matches(path, standard) {
			return true
		}
	}
	return false
}
