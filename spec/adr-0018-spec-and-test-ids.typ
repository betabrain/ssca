#import "lib.typ": ac, acref, adr

== ADR-0018 · The spec is the source of truth, and tests carry their criterion's id <adr-0018>
#strong[Status:] accepted. Decided by the owner on 2026-11-19.

#strong[Context.] ssca was built inside another repository, whose own traceability model held its
requirements, decisions and criteria as data and paired them with tests by test ids of eight
characters that only that repository's tools checked. As a repository of its own, ssca needs its
requirements, decisions and the pairing with its tests in the repository, checked by its own
gates.

#strong[Decision.]
- The spec lives in `spec/`, written in Typst: `main.typ` includes the parts, `lib.typ` holds the
  `ac` helper, `acceptance.typ` the criteria, each `#ac("<id>")[text]`, grouped under a heading
  per requirement or decision; the decisions are records `adr-NNNN-<slug>.typ`. Diagrams are
  mermaid sources in `spec/diagrams/*.mmd`, rendered to SVG and committed. `make spec` renders the
  diagrams and compiles `spec/ssca-spec.pdf`, which git ignores.
- Every criterion has a freshly minted id of ten characters: the first from
  `abcdefghjkmnpqrstvwxyz`, the other nine from `0123456789abcdefghjkmnpqrstvwxyz`. `make id`
  mints one, during spec and design work.
- A test is named `Test_<id>_Name` or `Fuzz_<id>_Name`, after the one criterion it verifies.
  Several tests may share an id; each test carries exactly one.
- `make paired` checks the pairing. It lists every unpaired item, a criterion with no test, a test
  without exactly one valid id in that place, and a test naming an id the spec does not define,
  prints the counts, and then fails if it listed any. `make green` runs it. It reads the test
  functions of the `_test.go` files outside `testdata`, `TestMain` aside.
- The spec is written first and the code follows it, never the other way round: a criterion is
  not derived from what the code or a test does.

#strong[Consequences.] A test names its criterion directly, and a reader goes from a failing test
to the behaviour it verifies by its id. Renaming a test after its criterion changes its name only.
A test whose criterion is missing, or a criterion no test verifies, fails `make green`. Story work
is three commits, in order: the spec, the failing tests, the implementation.

#strong[Rejected.] Keeping the eight-character ids, which the old repository's tools checked. The
suffix form `TestName_<id>`. A `make paired` that only warns.
