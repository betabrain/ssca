package load

import (
	"errors"
	"fmt"
	"go/build"
	"slices"
	"strings"
)

// Config is one build configuration a Load type-checks the module for: a target, GOOS and GOARCH,
// with its build tags, cgo always off. Its zero value is the host's configuration, the one
// go/build's default context describes.
type Config struct {
	goos, goarch string
	tags         []string // sorted, each once
}

// NewConfig returns the configuration of target, GOOS/GOARCH as the Go release lists it (go tool
// dist list), with tags. It fails on a target the release does not list, an empty one and one
// without an architecture included, on an empty tag, a tag that holds a character other than an
// ASCII letter, a digit, _ and ., as go reads a tag, and on a tag listed twice.
func NewConfig(target string, tags []string) (Config, error) {
	goos, goarch, found := strings.Cut(target, "/")
	if !found || !slices.Contains(targets(), target) {
		return Config{}, fmt.Errorf("%q is no target the Go release lists: want GOOS/GOARCH as go tool dist list lists them, such as linux/amd64", target)
	}
	sorted := slices.Sorted(slices.Values(tags))
	for i, tag := range sorted {
		switch {
		case tag == "":
			return Config{}, errors.New("an empty tag")
		case strings.ContainsFunc(tag, notTagRune):
			return Config{}, fmt.Errorf("invalid tag %q: a tag holds ASCII letters, digits, _ and . alone", tag)
		case i > 0 && sorted[i-1] == tag:
			return Config{}, fmt.Errorf("tag %q listed twice", tag)
		}
	}
	return Config{goos: goos, goarch: goarch, tags: sorted}, nil
}

// notTagRune reports whether r cannot be in a build tag.
func notTagRune(r rune) bool {
	return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '.'
}

// name names the configuration in a problem of a Load of several, as the go command's flags would:
// linux/amd64, or linux/amd64 -tags=a,b.
func (c Config) name() string {
	ctxt := c.context()
	name := ctxt.GOOS + "/" + ctxt.GOARCH
	if len(c.tags) > 0 {
		name += " -tags=" + strings.Join(c.tags, ",")
	}
	return name
}

// context is the build context of the configuration, cgo disabled. The host's target keeps the
// tool tags go/build gives the host; another target takes the experiments Go 1.27 enables by
// default for it (experiments) and none of its architecture's feature levels (amd64.v1,
// arm64.v8.0 and the like), which go/build gives only for the host.
func (c Config) context() build.Context {
	ctxt := build.Default
	ctxt.CgoEnabled = false
	ctxt.ReleaseTags = slices.Clone(ctxt.ReleaseTags)
	ctxt.ToolTags = slices.Clone(ctxt.ToolTags)
	if c.goos == "" {
		return ctxt
	}
	if c.goos != ctxt.GOOS || c.goarch != ctxt.GOARCH {
		ctxt.ToolTags = experiments(c.goos, c.goarch)
	}
	ctxt.GOOS, ctxt.GOARCH = c.goos, c.goarch
	ctxt.BuildTags = slices.Clone(c.tags)
	return ctxt
}

// experiments returns the goexperiment tags Go 1.27 sets for goos and goarch with GOEXPERIMENT
// unset, the baseline of its internal/buildcfg: the register ABI on the architectures that have
// it, DWARF 5 but on darwin, ios and aix, and four experiments everywhere. ssca runs no program,
// so the baseline is data, as targets is.
func experiments(goos, goarch string) []string {
	var tags []string
	switch goarch {
	case "amd64", "arm64", "loong64", "ppc64le", "ppc64", "riscv64", "s390x":
		tags = append(tags, "goexperiment.regabiwrappers", "goexperiment.regabiargs")
	}
	if goos != "darwin" && goos != "ios" && goos != "aix" {
		tags = append(tags, "goexperiment.dwarf5")
	}
	return append(tags, "goexperiment.randomizedheapbase64", "goexperiment.greenteagc", "goexperiment.jsonv2",
		"goexperiment.sizespecializedmalloc")
}

// targets returns every GOOS/GOARCH pair that go tool dist list lists for Go 1.27, the release of
// the dev shell: ssca runs no program, so the list is data.
func targets() []string {
	return []string{
		"aix/ppc64", "android/386", "android/amd64", "android/arm", "android/arm64", "darwin/amd64", "darwin/arm64",
		"dragonfly/amd64", "freebsd/386", "freebsd/amd64", "freebsd/arm", "freebsd/arm64", "illumos/amd64",
		"ios/amd64", "ios/arm64", "js/wasm", "linux/386", "linux/amd64", "linux/arm", "linux/arm64",
		"linux/loong64", "linux/mips", "linux/mips64", "linux/mips64le", "linux/mipsle", "linux/ppc64",
		"linux/ppc64le", "linux/riscv64", "linux/s390x", "netbsd/386", "netbsd/amd64", "netbsd/arm",
		"netbsd/arm64", "openbsd/386", "openbsd/amd64", "openbsd/arm", "openbsd/arm64", "openbsd/ppc64",
		"openbsd/riscv64", "plan9/386", "plan9/amd64", "plan9/arm", "solaris/amd64", "wasip1/wasm",
		"windows/386", "windows/amd64", "windows/arm64",
	}
}
