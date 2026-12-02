// ssca spec: `make spec` renders the diagrams and compiles this to spec/ssca-spec.pdf.
#set document(title: "ssca spec")
#set page(paper: "a4", margin: 2cm, numbering: "1")
#set text(size: 10pt)
#set heading(numbering: "1.1")
#set smartquote(enabled: false)
#show heading.where(level: 1): it => { pagebreak(weak: true); it }
#show raw: set text(size: 0.9em)
#show table: set text(size: 0.85em)
#show table.cell: set align(left)
#show figure.where(kind: table): set block(breakable: true)

#align(center)[#text(size: 2em, weight: "bold")[ssca spec]]
#align(center)[Structure and Source Code Analysis: a Go testing library for the shape of Go code]
#outline(depth: 2)

#include "overview.typ"
#include "concepts.typ"
#include "acceptance.typ"
#include "glossary.typ"

= Decisions <decisions>
Each record says what was decided, why, and what follows; the criteria a decision carries are in
#link(<acceptance>)[the acceptance criteria], in the section named after it.

#include "adr-0001-one-public-package.typ"
#include "adr-0002-source-and-standard-library.typ"
#include "adr-0003-opaque-required-modules.typ"
#include "adr-0004-one-cache-per-process.typ"
#include "adr-0005-reports.typ"
#include "adr-0006-rule-chain.typ"
#include "adr-0007-load-without-a-test.typ"
#include "adr-0008-build-configurations.typ"
#include "adr-0009-selections.typ"
#include "adr-0010-exported-surface.typ"
#include "adr-0011-defaults-and-opt-outs.typ"
#include "adr-0012-refuse-circumvention.typ"
#include "adr-0013-test-shape.typ"
#include "adr-0014-generator-scripts.typ"
#include "adr-0015-archunit-rules.typ"
#include "adr-0016-areas-and-surfaces.typ"
#include "adr-0017-proven-on-fixtures-and-itself.typ"
#include "adr-0018-spec-and-test-ids.typ"
#include "adr-0019-api-over-an-engine.typ"
#include "adr-0020-unsafe-opt-out.typ"
#include "adr-0021-marker-conventions.typ"
#include "adr-0022-public-mirror.typ"
