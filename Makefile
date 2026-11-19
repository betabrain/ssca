# Gates and workflow helpers. Run inside the dev shell (`nix develop -c make green`, or direnv).
# The gates are those of the 10kpm repository, where ssca was built, for the one module at this
# repository's root.

.PHONY: tree go hooks green id paired spec

# make runs the gates as this file says, or not at all, as the 10kpm repository decided.
# It stops before running anything when its flags would let a failing gate pass: -i ignores a
# failing command, -k keeps going past one, -t, -n and -q run nothing, and -e lets the environment
# replace this file's variables. It stops when a variable is set on its command line or in
# MAKEFLAGS, or when MAKEFILES names a file read before this one, since either could replace the
# pins below. Every variable here is assigned with override besides, so that a later plain
# assignment changes nothing. No test of this repository runs make: in 10kpm, code/checks ran make
# green with stand-ins for go, gofmt and golangci-lint and held what it ran to the decided commands,
# flags and environment; here review holds this file to them.
ifneq ($(strip $(foreach f,i k t n q e,$(findstring $(f),$(filter-out --%,$(firstword -$(MAKEFLAGS)))))),)
$(error make takes none of -i, -k, -t, -n, -q and -e here, which would let a failing gate pass; MAKEFLAGS is "$(MAKEFLAGS)")
endif
ifneq ($(strip $(MAKEOVERRIDES) $(-*-command-variables-*-)),)
$(error make takes no variable on its command line or in MAKEFLAGS here, which would replace a pinned one: $(or $(strip $(MAKEOVERRIDES)),$(-*-command-variables-*-)))
endif
ifneq ($(strip $(MAKEFILES)),)
$(error make reads no MAKEFILES here, which would run before this file: $(MAKEFILES))
endif

# The gates' go environment, pinned so that neither the host nor the caller's environment changes what
# is built, tested or linted, as the 10kpm repository decided. go never
# downloads another toolchain: every gate runs on the dev shell's, with or without direnv. GOFLAGS is
# empty and GOENV off, so no flag comes from the environment or a go env file; GOWORK is off, so no
# go.work in a directory above joins another module to this one.
override export GOTOOLCHAIN := local
override export GOFLAGS :=
override export GOENV := off
override export GOWORK := off

# CGO_ENABLED by the host's OS, never by whether a C compiler happens to be on PATH: on darwin -race
# needs no cgo (since Go 1.20), on linux go test -race refuses CGO_ENABLED=0. GOOS and GOARCH are the
# host's, as uname names them, so that the caller's GOOS or GOARCH builds nothing for another
# platform. Any other OS or machine stops here.
override HOST_OS := $(shell uname -s | tr A-Z a-z)
override HOST_MACHINE := $(shell uname -m)
override CGO_ENABLED_darwin := 0
override CGO_ENABLED_linux := 1
override GOARCH_arm64 := arm64
override GOARCH_aarch64 := arm64
override GOARCH_x86_64 := amd64
override export CGO_ENABLED := $(CGO_ENABLED_$(HOST_OS))
override export GOOS := $(HOST_OS)
override export GOARCH := $(GOARCH_$(HOST_MACHINE))
ifeq ($(CGO_ENABLED),)
$(error no CGO_ENABLED for host OS "$(HOST_OS)"; define CGO_ENABLED_$(HOST_OS))
endif
ifeq ($(GOARCH),)
$(error no GOARCH for host machine "$(HOST_MACHINE)"; define GOARCH_$(HOST_MACHINE))
endif

# The gate's go test flags, 10kpm's. -count=1 so that the test cache never replays a pass: ssca's
# tests load the fixture modules under testdata/ and the module itself, and a gate's pass is a run,
# not a replay. -timeout limits each test binary, one package's tests together: 5m is about ten
# times the slowest package today (about 30 s under -race); go has no limit per test function.
override GO_TEST_FLAGS := -race -shuffle=on -count=1 -timeout=5m

# git as the tree check runs it: with no global or system configuration, so that only this
# repository's own ignore files decide what is ignored, on every machine alike.
override TREE_GIT := GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git

# Paths the tree check passes over: a directory at the root whose name starts with a dot, which
# holds the dev environment's own state (.git, direnv's .direnv, an editor's) and which go's ./...,
# golangci-lint and ssca skip, and a .DS_Store, the Finder's folder metadata, anywhere. A dot file
# at the root (.golangci.yml, .envrc) is checked.
override TREE_PASS := awk '!/^\.[^\/]+\// && !/(^|\/)\.DS_Store$$/'

# The spec's sources, its rendered diagrams and the PDF make spec compiles from them.
override SPEC_D2 := $(wildcard spec/diagrams/*.d2)
override SPEC_SVG := $(SPEC_D2:.d2=.svg)
override SPEC_TYP := $(wildcard spec/*.typ)
override SPEC_PDF := spec/ssca-spec.pdf

# The one ignored file the tree check passes over: the spec's PDF, which make spec writes and
# .gitignore leaves out. It is build output of the committed spec/ sources, and no gate reads it.
override TREE_PASS_IGNORED := awk '$$0 != "$(SPEC_PDF)"'

# ─── Gates ─────────────────────────────────────────────────────────────────────

# The tree the gates read and the tree git commits are one, as the 10kpm repository decided: the
# gates check the working tree and git commits the index, so make green fails
# while a file is untracked or ignored. Stage a new file (git add) before running it.
tree:
	@untracked="$$($(TREE_GIT) ls-files --others --exclude-standard --directory)" || exit 1; \
		untracked="$$(printf '%s\n' "$$untracked" | $(TREE_PASS))"; \
		test -z "$$untracked" || { echo "$$untracked"; echo "tree: untracked files; stage new files (git add) before make green" >&2; exit 1; }
	@ignored="$$($(TREE_GIT) ls-files --others --ignored --exclude-standard --directory)" || exit 1; \
		ignored="$$(printf '%s\n' "$$ignored" | $(TREE_PASS) | $(TREE_PASS_IGNORED))"; \
		test -z "$$ignored" || { echo "$$ignored"; echo "tree: ignored files the gates would read but git would not commit" >&2; exit 1; }

# paired holds the tests to the spec's criteria (spec ADR-0018). A criterion is #ac("<id>") in
# spec/*.typ; a test is a func Test... or Fuzz... of a _test.go file outside testdata and the
# directories whose name starts with a dot, TestMain aside, and names the one criterion it verifies
# right after its prefix: Test_<id>_Name, Fuzz_<id>_Name. It lists every unpaired item, never
# stopping at the first: a criterion no test names, a test without exactly one valid id in that
# place, a test naming an id the spec does not define, and a criterion defined twice, and a spec
# that defines none; then it prints the counts, and fails if it listed anything.
override ID_RE := [a-hjkmnp-tv-z][0-9a-hjkmnp-tv-z]{9}
paired:
	@{ grep -HnoE '#ac\("$(ID_RE)"' $(SPEC_TYP) /dev/null | sed -E 's/^([^:]*:[0-9]+):#ac\("(.*)"$$/spec \2 \1/'; \
		find . \( -name testdata -o -name '.?*' \) -prune -o -type f -name '*_test.go' -print | sort | \
		xargs grep -HnoE '^func (Test|Fuzz)[A-Za-z0-9_]*\(' | sed -E 's/^([^:]*:[0-9]+):func ([A-Za-z0-9_]*)\($$/test \2 \1/'; } | \
	awk -v id='$(ID_RE)' ' \
		$$1 == "spec" { if ($$2 in at) { print "paired: criterion " $$2 " is defined twice, at " at[$$2] " and " $$3; twice++ } \
			else { at[$$2] = $$3; specs[++nspec] = $$2 } next } \
		$$1 == "test" && $$2 == "TestMain" { next } \
		$$1 == "test" { tests++; n = split($$2, seg, "_"); ids = 0; \
			for (i = 1; i <= n; i++) if (seg[i] ~ ("^" id "$$")) ids++; \
			if (ids != 1 || $$2 !~ ("^(Test|Fuzz)_" id "_[A-Z]")) { \
				print "paired: test " $$2 " (" $$3 ") does not carry exactly one id, as Test_<id>_Name"; invalid++; next } \
			if (!(seg[2] in used)) distinct++; used[seg[2]]++; \
			if (!(seg[2] in at)) { print "paired: test " $$2 " (" $$3 ") names " seg[2] ", which spec/ does not define"; undefined++ } } \
		END { if (nspec == 0) { print "paired: spec/ defines no criterion"; untested++ } \
			for (i = 1; i <= nspec; i++) if (!(specs[i] in used)) { \
				print "paired: criterion " specs[i] " (" at[specs[i]] ") has no test"; untested++ } \
			printf "paired: %d criteria, %d tests (%d distinct ids in tests); %d criteria without a test, %d tests without a valid id, %d tests naming an undefined id, %d criteria defined twice\n", \
				nspec, tests, distinct, untested, invalid, undefined, twice; \
			exit (untested + invalid + undefined + twice > 0) }'

# Run after changing Go source: gofmt, vet, golangci-lint, the cgo-free build and the tests, the tests
# with GO_TEST_FLAGS. gofmt fails the gate when it lists a file and when it fails itself, as it does
# on a file it cannot parse.
go:
	@unformatted="$$(gofmt -l .)" || { echo "go: gofmt failed" >&2; exit 1; }; \
		test -z "$$unformatted" || { echo "$$unformatted"; echo "go: not gofmt-clean" >&2; exit 1; }
	@go vet ./... && golangci-lint run ./... && CGO_ENABLED=0 go build ./... && go test $(GO_TEST_FLAGS) ./...

# ─── Workflow helpers ──────────────────────────────────────────────────────────

# hooks once per clone: git takes no hook directory from the repository by itself, so this points
# core.hooksPath at .githooks, whose pre-commit checks that the staged Go files are gofmt-clean.
hooks:
	@git config core.hooksPath .githooks

# HOOKS_PATHS are the values of core.hooksPath that point at this repository's .githooks: the
# relative form make hooks writes, and the absolute forms, of this checkout and of the main one that
# holds the git directory, that creating a git worktree writes in its place.
override HOOKS_PATHS = .githooks $(shell git rev-parse --show-toplevel 2>/dev/null)/.githooks \
	$(dir $(shell git rev-parse --path-format=absolute --git-common-dir 2>/dev/null)).githooks

# id prints a fresh id for a criterion of the spec, during spec and design work: ten characters, the
# first from abcdefghjkmnpqrstvwxyz, the other nine from 0123456789abcdefghjkmnpqrstvwxyz. A
# criterion is #ac("<id>")[...] in spec/acceptance.typ, and every test that verifies it is named
# Test_<id>_Name (AGENTS.md).
id:
	@first=$$(LC_ALL=C tr -dc 'abcdefghjkmnpqrstvwxyz' </dev/urandom | head -c 1); \
		rest=$$(LC_ALL=C tr -dc '0123456789abcdefghjkmnpqrstvwxyz' </dev/urandom | head -c 9); \
		echo "$$first$$rest"

# spec renders each diagram whose d2 source is newer than its SVG, with the dev shell's d2, and
# compiles spec/main.typ to the PDF with typst's own fonts alone, so that the PDF does not depend on
# the fonts a machine has. The SVGs are committed; the PDF is not (spec ADR-0018).
spec: $(SPEC_PDF)

$(SPEC_PDF): $(SPEC_TYP) $(SPEC_SVG)
	typst compile --ignore-system-fonts spec/main.typ $@

# d2 runs with no environment but PATH and HOME, so that the caller's D2_* variables, which d2 reads
# in place of its flags, change nothing. elk lays out the rule chain closest to its reading order (a
# sequence diagram ignores the layout engine). Theme 1 is for light mode and theme 200 for a viewer
# in dark mode, as GitHub shows the README's diagram. The fonts are the spec's, Libertinus Serif,
# from the directory the dev shell names in SSCA_SPEC_FONTS (flake.nix): typst sets an SVG's text in
# its own font, and the labels fit only when d2 measured them in the same one.
override SPEC_D2_FLAGS := --layout=elk --theme=1 --dark-theme=200 --pad=8

spec/diagrams/%.svg: spec/diagrams/%.d2
	@test -d "$$SSCA_SPEC_FONTS" || { echo "spec: SSCA_SPEC_FONTS names no directory; run make spec in the dev shell (nix develop)" >&2; exit 1; }
	env -i PATH="$$PATH" HOME="$$HOME" d2 $(SPEC_D2_FLAGS) \
		--font-regular="$$SSCA_SPEC_FONTS/LibertinusSerif-Regular.ttf" \
		--font-italic="$$SSCA_SPEC_FONTS/LibertinusSerif-Italic.ttf" \
		--font-bold="$$SSCA_SPEC_FONTS/LibertinusSerif-Bold.ttf" \
		--font-semibold="$$SSCA_SPEC_FONTS/LibertinusSerif-Semibold.ttf" \
		$< $@

# green after changing implementation. Every gate must pass, the pairing of tests and criteria
# among them, and the hooks must be set up.
green:
	@hooks="$$(git config core.hooksPath)"; for p in $(HOOKS_PATHS); do test "$$hooks" = "$$p" && exit 0; done; \
		echo "green: core.hooksPath is $${hooks:-unset}, not .githooks; run make hooks" >&2; exit 1
	@$(MAKE) --no-print-directory tree paired go
	@echo "green: every gate passes"
