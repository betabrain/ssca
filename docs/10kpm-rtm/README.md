# The 10kpm records ssca was built under

ssca was built inside the 10kpm repository, whose `rtm/` directory held its requirements,
decisions and criteria as JSON and paired them with tests by eight-character ids. When ssca became a
repository of its own, its records were rewritten as the spec in [`spec/`](../../spec/main.typ),
with fresh ten-character ids (spec ADR-0018), and on 2026-11-19 they were removed from 10kpm's
`rtm/`. This directory keeps a copy of them as history.

**`spec/` supersedes them.** Nothing here is binding, no gate reads it, and nothing here is kept up
to date: a criterion or decision changed since lives only in `spec/`.

## What it holds

The files lie at their paths under 10kpm's `rtm/`, copied unchanged:

- `requirements/<id>.json`: ssca's requirements, each with its criteria and the ids of the tests
  that verified them, retired criteria included;
- `decisions/<id>.json`: ssca's decisions, each with its criteria;
- `evidence/<id>.json`: the records of the three review rounds of ssca, with their findings;
- `areas.json`: 10kpm's areas file as it stood, which names its other parts too.

Their texts name 10kpm's paths (`code/ssca`, `rules/go.md`), its backlog entries and its module
path `10kpm/ssca`, all as they were there.

## The maps

- [`idmap.tsv`](idmap.tsv), one row per criterion: `old_criterion`, its id in 10kpm's records;
  `new_id`, its id in `spec/acceptance.typ` and in the names of the tests that verify it
  (`Test_<new_id>_Name`); `old_tests`, the ids, comma-separated, that 10kpm's names of those tests
  carried. Every criterion of these records that was in force has a row; a retired one, marked
  `"state": "retired"` with its reason, has none, since it did not reach the spec. The spec holds a
  few criteria more, written since in this repository, which have none either.
- [`decisions.tsv`](decisions.tsv), one row per decision: `old_decision`, its id in 10kpm's
  records; `adr`, the spec's decision records it became, comma-separated. One decision, ssca's Go
  API, was split into ADR-0006 to ADR-0016.

To follow an old id, look it up in the first column of a map and read the spec under the new one.

## The one place old ids remain

ADR-0018 gives every criterion a fresh id and keeps none of the eight-character ones. This
directory is the one exception: the old ids remain here, and only here, so that a reference to
one, in 10kpm's history or elsewhere, can still be followed. `make paired` reads `spec/*.typ` and
the `_test.go` files alone, so nothing here pairs with a test.
