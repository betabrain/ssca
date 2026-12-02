#import "lib.typ": ac, acref, adr

== ADR-0018 · The spec is the source of truth, and tests carry their criterion's id <adr-0018>
#strong[Status:] accepted. Decided by the owner on 2026-11-19; the diagram tool, d2 in place of
mermaid, decided on the same day (backlog pep58tax1k).

#strong[Context.] ssca was built inside another repository, whose own traceability model held its
requirements, decisions and criteria as data and paired them with tests by test ids of eight
characters that only that repository's tools checked. As a repository of its own, ssca needs its
requirements, decisions and the pairing with its tests in the repository, checked by its own
gates.

#strong[Decision.]
- The spec lives in `spec/`, written in Typst: `main.typ` includes the parts, `lib.typ` holds the
  `ac` helper, `acceptance.typ` the criteria, each `#ac("<id>")[text]`, grouped under a heading
  per requirement or decision; the decisions are records `adr-NNNN-<slug>.typ`. Diagrams are d2
  sources in `spec/diagrams/*.d2`, rendered to SVG by the dev shell's d2 and committed. d2 sets
  their labels in the spec's font, Libertinus Serif, from the dev shell, since typst draws an SVG's
  text in its own font and ignores the fonts the SVG embeds. `make spec` renders the diagrams and
  compiles `spec/ssca-spec.pdf`, which git ignores.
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
is three commits, in order: the spec, the failing tests, the implementation. A diagram renders
inside the dev shell on every system it supports, with no browser; d2 has no step numbers, no note
over two participants and no alt, else or loop frames in a sequence diagram, so the numbers are
written into the labels, such a note sits on one participant, and the frames are labelled groups.
The old repository's records of ssca, removed from it on 2026-11-19, were first kept as history in
this repository, with the maps from their criterion and decision ids to the spec's: the one place
where the eight-character ids remained. The spec supersedes them, and no gate read them. Since
v0.0.7 they are no longer part of ssca: they stayed in the old repository, which is private, and
this repository is public.

#strong[Rejected.] Keeping the eight-character ids, which the old repository's tools checked. The
suffix form `TestName_<id>`. A `make paired` that only warns. For the diagrams: mermaid-cli, which
needs a headless Chrome that nixpkgs builds only on Linux; Typst's fletcher package, whose layout is
drawn by hand.
