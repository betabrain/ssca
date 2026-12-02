#import "lib.typ": ac, acref, adr

== ADR-0022 · ssca is fetched through a public mirror, so every path it tracks fits a module zip <adr-0022>
#strong[Status:] accepted. Decided by the owner on 2026-12-02.

#strong[Context.] ssca's module path is `d9s.ch/golang-stack/ssca`, and its canonical repository
is on d9s.ch, which the go command cannot fetch from outside. A module that adopts ssca, built
elsewhere, therefore depends on it through a public mirror, `github.com/betabrain/ssca`, by a
`replace` of ssca's module path with the mirror's at the same version. The go command then builds
a module zip of the mirror's tag, and it refuses a zip that holds a file whose path
`module.CheckFilePath` of `golang.org/x/mod` rejects. Two backlog entries, named after their titles
with an apostrophe in them, made every such fetch fail
(`create zip: backlog/c1xwnnqme5 An extension point for a project's own conditions.md: malformed file path ...: invalid char '\''`).
Nothing in the repository noticed: no gate builds a zip, and the failure shows only after a tag is
pushed, which is never rewritten.

#strong[Decision.]
- The module path stays `d9s.ch/golang-stack/ssca`, and d9s.ch stays the canonical repository.
  The mirror carries `main` and every release tag, pushed to both. A module that adopts ssca
  requires it by its own path and replaces that by the mirror at the same version, or by a local
  checkout; the README says how.
- Every path git tracks in the repository is a file path `module.CheckFilePath` accepts: a
  fixture module's files and those of a directory at the root whose name starts with a dot
  included, though a zip leaves a nested module's files out. One rule for every tracked path does
  not depend on which files a zip happens to omit, and keeps a file moved out of a fixture module
  from failing a fetch later.
- A test holds the repository to it (#acref("wsrtrr6kj9")). It reads the tracked paths from git's
  index file, since ssca runs no program (#adr("0002")), and checks each with a copy of
  `CheckFilePath` (`module/module.go`: `checkPath` and `checkElem` with the kind `filePath`, and
  `fileNameOK`), as the loader copies the import path rules (#adr("0002")), its answers held to
  those of `golang.org/x/mod` itself. It reads index versions 2, 3 and 4, with SHA-1 or SHA-256
  hashes, from a `.git` directory or the git directory a `.git` file names, as in a linked
  worktree; a split or sparse index, which does not list every path, is reported as unread rather
  than read in part.
- A backlog entry's title is part of its file name, so it is written without the characters
  `CheckFilePath` rejects (`"`, `'`, `*`, `<`, `>`, `?`, #raw("`"), `|`, `:`, `\`, a control
  character, a symbol beyond ASCII); the two entries are renamed.

#strong[Consequences.] A module that requires ssca through the mirror can fetch it, and a file
named with a character a zip rejects fails `make green` before it is committed, rather than every
fetch of the tag that ships it. A file that is not yet tracked is not checked, but `make green`
fails on it anyway until it is staged. The zip's other refusals are not held by the test: two
paths equal under case folding, `go.mod` spelled in another case, and files over the size
limits; none has occurred.

#strong[Rejected.]
- Requiring `golang.org/x/mod` in the test: a third-party module, where ssca needs only the
  standard library (#acref("x4n25dncgq")).
- Asking `git ls-files`: ssca runs no program (#acref("qf96vxk3hd")).
- Walking the working tree instead of reading the index: it would pass over the tracked files of
  the directories at the root whose name starts with a dot (`.githooks`, `.notes`) or read what
  lies there untracked, other worktrees and the dev shell's cache among it.
- Moving the module path to the mirror's: every module that adopts ssca and ssca's own tests name
  `d9s.ch/golang-stack/ssca`, and d9s.ch stays canonical.
- Leaving the check to a downstream fetch: it fails only after the tag is pushed.

#strong[Meets.] ssca is fetchable as a module (#link(<requirements>)[Requirements]). Its criteria
are in #link(<crit-adr-0022>)[the acceptance criteria].
