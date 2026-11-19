// Shared helpers for the ssca spec.

// ac states an acceptance criterion and labels it with its id (`make id`). Every test that
// verifies the criterion carries the same id right after its prefix: Test_<id>_Name or
// Fuzz_<id>_Name. `make paired` checks the pairing.
#let ac(id, body) = [#block(
  inset: (left: 8pt, y: 4pt),
  stroke: (left: 2pt + rgb("#4a7bd0")),
  [#text(size: 0.8em, fill: rgb("#4a7bd0"), font: "DejaVu Sans Mono", raw(id)) #h(0.5em) #body],
) #label("ac-" + id)]

// acref refers to a criterion by its id, linked to where the criterion is stated.
#let acref(id) = link(label("ac-" + id), raw(id))

// adr refers to a decision record by its number, linked to the record.
#let adr(n) = link(label("adr-" + n))[ADR-#n]
