#import "lib.typ": ac, acref, adr

== ADR-0004 · The standard library and the loaded modules are type-checked once per process <adr-0004>
#strong[Status:] accepted; amends #adr("0002"). Decided by the owner on 2026-11-15 (the cache
inside ssca) and on 2026-11-18 (the modules kept beside it).

#strong[Context.] Every Load read and type-checked the standard library from GOROOT anew: about
2 200 files per Load, whose opening is where the wall time goes, not the type-checking; a suite
that judges several modules makes dozens of Loads. Within one Load the standard library was kept
by import path, so a module that imported `net` and then `golang.org/x/net/dns/dnsmessage` got
GOROOT's vendored copy, which `go build` rejects. And every test that judged a module loaded it
again: one warm Load of a real module costs about 150 ms under `-race`. Where a cache lives was
the owner's call: a loader value each consumer holds, or one process-wide cache inside ssca. The
owner chose the cache inside ssca, invisible to the tests, keyed by the module's root and a
fingerprint of its files.

#strong[Decision.] `internal/load` keeps the standard library of each build configuration it is
asked for in one package-level var, `stdlibs`, shared by every Load of the process.
- A configuration is GOROOT, GOOS, GOARCH and the release, tool and build tags, with cgo always
  off. Each configuration's library holds only what was read from GOROOT: per package, by its
  directory below `GOROOT/src`, its type-checked package without function bodies, or the error
  that kept it from loading, with positions in a file set of its own. A package GOROOT vendors is
  named by that directory, `vendor/golang.org/x/...`, and is reached only from packages of GOROOT,
  as go resolves it: an import of the module resolves to `GOROOT/src/<path>` or fails.
- Each configuration's library also keeps the modules loaded against it, since their type
  information refers to its packages. A module is kept under its root's absolute path and a
  fingerprint of the files in the directories its walk lists, by path, size, mode and
  modification time, so that a Load whose walk finds the same files takes the kept module and
  parses and type-checks nothing, and a Load after a file was added, removed or rewritten loads
  it afresh.
- A Load of several build configurations takes each configuration's library and keeps the module
  beside each, so a module is loaded once per process and configuration, and the configurations
  of a Load are loaded at once; the loads of one module key under every configuration parse into
  one file set, kept beside the libraries under the key, so that one file set resolves the
  positions of every configuration's module and a violation two configurations find in one file
  is told as one (#adr("0008")).
- A kept module is a future too: Loads of one key that start at once load it once, and a load
  that failed is kept and fails every later Load of its key with the same problems. What a load
  keeps names files by their absolute paths; each Load names them relative to its own working
  directory, so a test that changed its directory shares the load.
- `go/build` reads GOROOT through an `fs.FS` whose directory listings leave out `_test.go` files,
  so it opens none of them. Each package is a future: the first Load that needs it checks it
  while the others wait for the result, and its imports are read ahead in parallel, with the files
  open at once bounded and every goroutine joined before its package's result is published.
- The var, the standard library with its modules, is the one exception to ssca's rule against
  package-level state, by the owner's choice, and the exception is written where the rule is
  applied, not in the rule: Load's `PackageVar` default (#adr("0011")) refuses `stdlibs` like any
  other var, and every Load of ssca opts out of it by name with
  `OptOut(PackageVar, "d9s.ch/golang-stack/ssca/internal/load.stdlibs", "spec ADR-0004")`. The
  modules kept beside each library live in this one var, so it is the one opt-out.
- The defaults are judged with a module once per process and configuration, inside its load, and
  kept with it whatever a Load opts out of: opt-outs are no part of its key, and each Load leaves
  out of the kept refusals what its own opt-outs name.

#strong[Consequences.] A Load after the first reads no file under GOROOT, and the standard
library is type-checked once per test process; the results are the same as with a fresh cache.
GOROOT must not change while a process runs, which holds for a test binary. The type information
of every standard-library package a process loaded stays in memory until it exits. A GOROOT whose
packages import each other in a cycle deadlocks the futures; `go build` rejects such a GOROOT, and
ssca does not guard against it.
- The exemption is written where a Load of ssca is, and the default carries no special case; the
  cost is that every Load of ssca names the opt-out, and one that forgets it is refused `stdlibs`.
  An opt-out whose var the module does not declare fails the Load as stale, so a renamed or
  removed cache surfaces its stale exemption instead of keeping it. The fixture module with
  ssca's path (`testdata/exempt`) proves that the default exempts nothing by name and package.
- `internal/load`'s own in-package tests give it a counting GOROOT file system: they are the one
  place ssca's tests reach past the public API.
- A module is loaded once per test process while its files are unchanged, every Load of it
  walking its directories and reading each file's size, mode and modification time, a few
  milliseconds for a module of a few hundred files. The fingerprint misses a rewrite that keeps a
  file's size, mode and modification time, within the file system's granularity: a known limit,
  since telling it would mean reading every file; ssca's tests write the modules they change to a
  fresh `t.TempDir()`. It does not cover a package of the module in a directory the walk skips
  that a walked one imports. Each fingerprint of a module stays in memory until the process exits.
- The modules hang off the standard library rather than off a var of their own, so that `stdlibs`
  stays the one exception and a module is kept per build configuration, as its type information
  is. Each configuration a Load declares type-checks its own standard library, once per process,
  about as long as the host's takes, and keeps its own load of the module; a Load that declares
  the same configurations in another order takes the same loads. The file set of a module key
  grows with every configuration it is loaded for.

#strong[Rejected.] A loader value each consumer holds. A cache in the tests that share a `Code`,
a test-file var holding the loaded Codes (a `sync.OnceValues`), which widened the rule against
test-file vars. An on-disk cache across test binaries, since `go/types` has no export format for
the standard library. As first built, the rule skipped the var by its name and package itself,
which no reader of a rule saw; only where the exception is written changed since.

#strong[Meets.] Failures are actionable and repeatable (#link(<requirements>)[Requirements]). Its
criteria are in #link(<crit-adr-0004>)[the acceptance criteria].
