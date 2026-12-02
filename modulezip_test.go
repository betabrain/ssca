package ssca_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// ssca is fetched as a module zip through its public mirror (spec ADR-0022), and the go command
// builds no zip that holds a path module.CheckFilePath of golang.org/x/mod rejects. These tests
// hold every path git tracks to a copy of that check, as the loader copies the import path rules
// (spec ADR-0002): golang.org/x/mod is no dependency ssca takes, and ssca runs no git, so the
// paths are read from git's index file.

func Test_wsrtrr6kj9_EveryTrackedPathFitsAModuleZip(t *testing.T) {
	t.Parallel()
	// Arrange: the paths git's index holds, read from this repository's own.
	paths, err := trackedPaths(".")
	if err != nil {
		t.Fatal(err)
	}

	// Act
	rejected := rejectedFilePaths(paths)

	// Assert
	for _, want := range []string{"go.mod", ".githooks/pre-commit"} {
		if !slices.Contains(paths, want) {
			t.Errorf("git's index holds %d paths, %s not among them", len(paths), want)
		}
	}
	for _, problem := range rejected {
		t.Error(problem)
	}
}

func Test_wsrtrr6kj9_FilePathCheckAnswersAsXModDoes(t *testing.T) {
	t.Parallel()
	// The answers of module.CheckFilePath of golang.org/x/mod v0.43.0 for each path, the text
	// after "malformed file path %q: ", or empty where it accepts the path.
	cases := []struct{ path, want string }{
		{"go.mod", ""},
		{".githooks/pre-commit", ""},
		{"-leading dash.md", ""},
		{"backlog/abc A title, with (parentheses) & more.md", ""},
		{"!#$%&()+,-.=@[]^_{}~ x", ""},
		{"spec/é.typ", ""},
		{"日本語.md", ""},
		{"a~1/b~2.go", ""},
		{"COM0", ""},
		{"CON1", ""},
		{"lpt10", ""},
		{"backlog/c1xwnnqme5 An extension point for a project's own conditions.md", `invalid char '\''`},
		{`a"b`, `invalid char '"'`},
		{"a*b", `invalid char '*'`},
		{"a<b", `invalid char '<'`},
		{"a>b", `invalid char '>'`},
		{"a?b", `invalid char '?'`},
		{"a`b", "invalid char '`'"},
		{"a|b", `invalid char '|'`},
		{`a\b`, `invalid char '\\'`},
		{"a:b", `invalid char ':'`},
		{"a\tb", `invalid char '\t'`},
		{"á", "invalid char '́'"},
		{"a😀", "invalid char '😀'"},
		{"", "empty string"},
		{"a//b", "double slash"},
		{"a/", "trailing slash"},
		{"/a", "empty path element"},
		{"a/./b", `invalid path element "."`},
		{"a/../b", `invalid path element ".."`},
		{"...", `invalid path element "..."`},
		{"a/b.", "trailing dot in path element"},
		{"\xff.md", "invalid UTF-8"},
		{"COM1", `"COM1" disallowed as path element component on Windows`},
		{"dir/com1.txt", `"com1" disallowed as path element component on Windows`},
		{"aux.tar.gz", `"aux" disallowed as path element component on Windows`},
		{"LPT9.x", `"LPT9" disallowed as path element component on Windows`},
		{"nul", `"nul" disallowed as path element component on Windows`},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%q", tc.path), func(t *testing.T) {
			t.Parallel()
			// Arrange
			want := ""
			if tc.want != "" {
				want = fmt.Sprintf("malformed file path %q: %s", tc.path, tc.want)
			}

			// Act
			err := filePathError(tc.path)

			// Assert
			if got := errorText(err); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func Test_wsrtrr6kj9_IndexFilesReadAsGitListsThem(t *testing.T) {
	t.Parallel()
	// The index files under testdata/gitindex were written by git 2.56 and are read here as
	// git ls-files lists them. Each fixture's paths include names of 2 and 6 bytes, which end
	// exactly on a multiple of 8 bytes in an entry with a SHA-1 and a SHA-256 hash, where an
	// entry is padded with 8 NULs.
	listed := []string{
		"README.md", "ab", "abcdef", "backlog/a1 One title, longer.md", "backlog/a1 One title.md", "spec/é.typ",
	}
	withLate := []string{
		"README.md", "ab", "abcdef", "backlog/a1 One title, longer.md", "backlog/a1 One title.md", "late.md", "spec/é.typ",
	}
	cases := []struct {
		name, fixture string
		sha256        bool
		linked        bool
		want          []string
		wantErr       string
	}{
		{"version 2", "v2sha1", false, false, listed, ""},
		{"version 3, an entry with extended flags (git add -N)", "v3sha1", false, false, withLate, ""},
		{"version 4, paths prefix-compressed", "v4sha1", false, false, listed, ""},
		{"version 2, SHA-256", "v2sha256", true, false, listed, ""},
		{"version 2, SHA-256, in a linked worktree", "v2sha256", true, true, listed, ""},
		{"a split index", "split", false, false, nil, "extension link"},
		{"a sparse index", "sparse", false, false, nil, "extension sdir"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			root := gitLayout(t, tc.fixture, tc.sha256, tc.linked)

			// Act
			paths, err := trackedPaths(root)

			// Assert
			if got := errorText(err); !strings.Contains(got, tc.wantErr) || (got == "") != (tc.wantErr == "") {
				t.Errorf("error %q, want one containing %q", got, tc.wantErr)
			}
			if !slices.Equal(paths, tc.want) {
				t.Errorf("paths %q, want %q", paths, tc.want)
			}
		})
	}
}

// gitLayout writes a repository's git files around the index fixture into a fresh temporary
// directory and returns its root: a .git directory, or with linked a .git file naming the git
// directory of a linked worktree, whose commondir names the main one, as git worktree add writes
// them; and a config of the main git directory whose objectformat is sha256 with sha256.
func gitLayout(t *testing.T, fixture string, sha256, linked bool) string {
	t.Helper()
	index, err := os.ReadFile(filepath.Join("testdata", "gitindex", fixture))
	if err != nil {
		t.Fatal(err)
	}
	config := "[core]\n\trepositoryformatversion = 0\n"
	if sha256 {
		config = "[core]\n\trepositoryformatversion = 1\n[extensions]\n\tobjectformat = sha256\n"
	}
	files := map[string]string{"main/.git/config": config, "main/.git/index": string(index)}
	root := "main"
	if linked {
		files = map[string]string{
			"main/.git/config":                 config,
			"main/.git/worktrees/wt/commondir": "../..\n",
			"main/.git/worktrees/wt/index":     string(index),
			"wt/.git":                          "gitdir: ../main/.git/worktrees/wt\n",
		}
		root = "wt"
	}
	return filepath.Join(writeModule(t, files), root)
}

// errorText is err's text, empty for nil.
func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// rejectedFilePaths returns why the go command refuses each of paths that it refuses in a
// module zip.
func rejectedFilePaths(paths []string) []string {
	var rejected []string
	for _, path := range paths {
		if err := filePathError(path); err != nil {
			rejected = append(rejected, err.Error())
		}
	}
	return rejected
}

// filePathError says why the go command refuses path as the path of a file in a module zip, as
// module.CheckFilePath of golang.org/x/mod (module/module.go: CheckFilePath, checkPath and
// checkElem with the kind filePath, and fileNameOK) says it: nil when it accepts it. A leading
// dash and a Windows short name (a~1), which an import path may not hold, are allowed in a file
// path.
func filePathError(path string) error {
	if err := checkFilePath(path); err != nil {
		return fmt.Errorf("malformed file path %q: %w", path, err)
	}
	return nil
}

// checkFilePath says what is wrong with path as a file path, as checkPath does.
func checkFilePath(path string) error {
	switch {
	case !utf8.ValidString(path):
		return errors.New("invalid UTF-8")
	case path == "":
		return errors.New("empty string")
	case strings.Contains(path, "//"):
		return errors.New("double slash")
	case path[len(path)-1] == '/':
		return errors.New("trailing slash")
	}
	for elem := range strings.SplitSeq(path, "/") {
		if err := checkFileElem(elem); err != nil {
			return err
		}
	}
	return nil
}

// checkFileElem checks one element of a file path, as checkElem does for the kind filePath.
func checkFileElem(elem string) error {
	switch {
	case elem == "":
		return errors.New("empty path element")
	case strings.Count(elem, ".") == len(elem):
		return fmt.Errorf("invalid path element %q", elem)
	case elem[len(elem)-1] == '.':
		return errors.New("trailing dot in path element")
	}
	for _, r := range elem {
		if !fileNameRune(r) {
			return fmt.Errorf("invalid char %q", r)
		}
	}
	short, _, _ := strings.Cut(elem, ".")
	for _, bad := range windowsDeviceNames() {
		if strings.EqualFold(bad, short) {
			return fmt.Errorf("%q disallowed as path element component on Windows", short)
		}
	}
	return nil
}

// fileNameRune reports whether r may appear in an element of a file path, as fileNameOK does:
// ASCII letters and digits, the space and !#$%&()+,-.=@[]^_{}~, and every Unicode letter.
func fileNameRune(r rune) bool {
	if r < utf8.RuneSelf {
		return '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' ||
			strings.ContainsRune("!#$%&()+,-.=@[]^_{}~ ", r)
	}
	return unicode.IsLetter(r)
}

// windowsDeviceNames are the names Windows reserves for devices, badWindowsNames in x/mod.
func windowsDeviceNames() []string {
	return []string{
		"CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
	}
}

// trackedPaths returns the paths the git index of the repository whose working tree is root
// holds, as git ls-files lists them, read from the index file (git's
// Documentation/gitformat-index.adoc). root/.git is the git directory, or a file naming it, as in
// a linked worktree, whose commondir file names the main git directory, which holds the config.
func trackedPaths(root string) ([]string, error) {
	gitDir, err := gitDirOf(root)
	if err != nil {
		return nil, err
	}
	commonDir := gitDir
	if common, readErr := os.ReadFile(filepath.Join(gitDir, "commondir")); readErr == nil {
		commonDir = beside(gitDir, strings.TrimSpace(string(common)))
	}
	config, err := os.ReadFile(filepath.Join(commonDir, "config"))
	if err != nil {
		return nil, err
	}
	file := filepath.Join(gitDir, "index")
	index, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	paths, err := indexPaths(index, objectHashSize(string(config)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return paths, nil
}

// gitDirOf returns the git directory of the working tree root: root/.git, or the directory a
// .git file there names.
func gitDirOf(root string) (string, error) {
	dotGit := filepath.Join(root, ".git")
	info, err := os.Stat(dotGit)
	if err != nil || info.IsDir() {
		return dotGit, err
	}
	link, err := os.ReadFile(dotGit)
	if err != nil {
		return "", err
	}
	dir, ok := strings.CutPrefix(strings.TrimSpace(string(link)), "gitdir: ")
	if !ok {
		return "", fmt.Errorf("%s names no git directory", dotGit)
	}
	return beside(root, dir), nil
}

// beside resolves path, as git does a path it reads from a file in dir: relative to dir.
func beside(dir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

// objectHashSize is the size in bytes of an object's hash in a repository with config: 32 where
// extensions.objectformat is sha256, 20 for SHA-1 otherwise. No other section of git's config
// has a key objectformat, so the line is matched wherever it lies.
func objectHashSize(config string) int {
	for line := range strings.Lines(config) {
		if strings.ToLower(strings.Join(strings.Fields(line), "")) == "objectformat=sha256" {
			return 32
		}
	}
	return 20
}

// indexPaths returns the paths of the entries of a git index file, which uses hashes of
// hashSize bytes: a header (DIRC, the version, the number of entries), the entries, the
// extensions and a hash of it all.
func indexPaths(data []byte, hashSize int) ([]string, error) {
	if len(data) < 12+hashSize || string(data[:4]) != "DIRC" {
		return nil, errors.New("no git index: no DIRC header")
	}
	version := binary.BigEndian.Uint32(data[4:8])
	if version < 2 || version > 4 {
		return nil, fmt.Errorf("git index version %d, not 2, 3 or 4", version)
	}
	data = data[:len(data)-hashSize]
	paths := []string{}
	pos, prev := 12, ""
	for range binary.BigEndian.Uint32(data[8:12]) {
		path, next, err := indexEntry(data, pos, version, hashSize, prev)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
		pos, prev = next, path
	}
	return paths, indexExtensions(data[pos:])
}

// indexEntry reads the entry at pos and returns its path and where the next entry starts. An
// entry is 40 bytes of file data and mode, the object's hash, 16 bits of flags, 16 more where the
// flags have their extended bit set (version 3 on), and the path. In versions 2 and 3 the path
// ends in a NUL, padded with further NULs to a multiple of 8 bytes from the entry's start; in
// version 4 it is a varint, the bytes to drop from the end of the previous entry's path, then the
// rest of the path ending in one NUL.
func indexEntry(data []byte, pos int, version uint32, hashSize int, prev string) (string, int, error) {
	flags := pos + 40 + hashSize
	if flags+2 > len(data) {
		return "", 0, errors.New("git index truncated in an entry")
	}
	name := flags + 2
	if binary.BigEndian.Uint16(data[flags:])&0x4000 != 0 {
		name += 2
	}
	prefix := ""
	if version == 4 {
		drop, n := indexVarint(data[min(name, len(data)):])
		if n == 0 || drop > len(prev) {
			return "", 0, errors.New("git index holds a malformed path prefix")
		}
		prefix, name = prev[:len(prev)-drop], name+n
	}
	nul := bytes.IndexByte(data[min(name, len(data)):], 0)
	if nul < 0 {
		return "", 0, errors.New("git index truncated in a path")
	}
	path := prefix + string(data[name:name+nul])
	if version == 4 {
		return path, name + nul + 1, nil
	}
	return path, pos + (name-pos+nul+8)&^7, nil
}

// indexVarint reads the varint at the start of data, as git's decode_varint does, and returns it
// and the number of bytes it takes, 0 where data ends inside it.
func indexVarint(data []byte) (value, n int) {
	for n < len(data) {
		c := data[n]
		n++
		value += int(c & 127)
		if c&128 == 0 {
			return value, n
		}
		value = (value + 1) << 7
	}
	return 0, 0
}

// indexExtensions checks the extensions after the entries, each a signature of 4 bytes and a size
// of 4 before its data. A split index (link) keeps entries in another file and a sparse one
// (sdir) holds whole directories as entries, so neither lists every path, and both are refused;
// the others only cache what the entries say.
func indexExtensions(data []byte) error {
	for len(data) > 0 {
		if len(data) < 8 {
			return errors.New("git index truncated in an extension")
		}
		signature, size := string(data[:4]), binary.BigEndian.Uint32(data[4:8])
		if signature == "link" || signature == "sdir" {
			return fmt.Errorf("git index with the extension %s does not list every path; "+
				"git sparse-checkout disable or git update-index --no-split-index lists them", signature)
		}
		if uint64(size) > uint64(len(data)-8) {
			return errors.New("git index truncated in an extension")
		}
		data = data[8+int(size):]
	}
	return nil
}
