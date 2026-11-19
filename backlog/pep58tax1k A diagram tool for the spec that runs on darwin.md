# A diagram tool for the spec that runs on darwin
- **State:** adopted
- **Tags:** question, spike
- **Raised:** 2026-11-19

## Problem
`make spec` renders the spec's diagrams (`spec/diagrams/*.mmd`) with mermaid-cli (`mmdc`), which
the dev shell does not hold: nixpkgs builds mermaid-cli with a headless Chrome only on Linux, and
on aarch64-darwin it looks for a Chrome that puppeteer would download at run time. On darwin a
changed diagram therefore renders only with an `mmdc` from the host, outside the pinned shell, so
the committed SVGs depend on whatever the host has. Whoever changes a diagram of the spec meets it.

## Notes
- Moved from the 10kpm repository's backlog on 2026-11-19, from its entry on splitting ssca into
  its own repository.
- Today (v0.0.2): two diagrams, `spec/diagrams/chain.mmd` and `load.mmd`, with
  `spec/diagrams/mermaid.json`; their SVGs are committed, the PDF is not. The `Makefile` calls
  `mmdc` only for a diagram whose source is newer than its SVG, and `flake.nix` says why
  mermaid-cli is left out.
- Facts, 2026-11-19:
  - d2 reads a language of its own, not mermaid's: a diagram moved to d2 is rewritten.
  - The nixpkgs that `flake.lock` pins has d2 0.9.0 for aarch64-darwin, x86_64-linux and
    aarch64-linux, the three systems `flake.nix` lists (read with `nix eval`).
  - fletcher is a Typst package: its diagrams are Typst code inside the spec, drawn by
    `typst compile` itself, with no SVG step and no program beside typst. typst fetches a
    `@preview` package from its registry on first use and caches it.

## Cases
- (to be settled)

- **Spike result (2026-11-19).** d2 0.9.0, Typst 0.15.1 and fletcher 0.5.8 all ran from the
  pinned nixpkgs on aarch64-darwin, and fletcher compiled offline from the nix store.
  - **d2:** its language is close to mermaid's, and the chain converted in minutes. For the
    sequence diagram it lacks autonumber, notes over two participants and alt/else frames. The
    elk layout comes close to mermaid's chain; the sequence layout ignores `--layout`. Labels
    collide with arrows in the PDF unless d2 is given the spec's font (Libertinus Serif). Its
    SVG follows dark mode with `--dark-theme`.
  - **fletcher:** the cleanest result, set in the spec's own font, but its layout is by hand.
    The sequence diagram took about 150 lines.
  - **Fonts:** Typst ignores fonts embedded in an SVG, so mermaid's diagrams in the PDF already
    fall back to the spec's font.

## Decisions
- 2026-11-19: d2's syntax against mermaid's is discussed before the diagram tool is chosen, and
  Typst's fletcher is tried as well — owner.
- 2026-11-19: d2 renders the spec's diagrams, from nixpkgs in ssca's dev shell; both diagrams are
  rewritten in d2 — owner. Rejected:
  - mermaid-cli, which needs a headless Chrome;
  - fletcher, whose layout is by hand.
- 2026-11-19: ready — shape confirmed.

## Open Points
- Which tool renders the spec's diagrams, inside the dev shell on every system `flake.nix` lists?
  *settled*: (d), d2 (decision above). The options:
  - (a) mermaid-cli, with a flake derivation that pins chrome-headless-shell by hash on darwin;
  - (b) mermaid-cli from nixpkgs on Linux only, the host's on darwin;
  - (c) as now, the host's `mmdc`, outside the shell;
  - (d) d2 from nixpkgs, the two diagrams rewritten in its language;
  - (e) Typst's fletcher, the diagrams written in Typst and compiled with the spec.
  - Does d2 read mermaid's syntax? *settled*, a fact: no (Notes).
  - Can fletcher draw the two diagrams legibly, compiled by `make spec` in the dev shell, and
    offline once its package is fetched or vendored? *settled* by the spike (Notes).
  - What the `Makefile`, `flake.nix` and the committed SVGs become. *follows* the choice: with (e)
    the SVGs and the `mmdc` rule go; with (a), (b) or (d) the rule keeps its shape with its tool.
    With d2:
    - the rule becomes a d2 rule;
    - d2 and the Libertinus fonts join the flake;
    - the SVGs stay committed;
    - `mermaid.json` and the `.mmd` sources go.
    *follows*.

## Outcome
- Adopted on 2026-11-19 into spec ADR-0018 (`spec/adr-0018-spec-and-test-ids.typ`): its Decision
  names d2 sources in `spec/diagrams/*.d2`, rendered by the dev shell's d2 in Libertinus Serif; its
  Consequences name the sequence diagram's workarounds; its Rejected names mermaid-cli and
  fletcher. The build and the two diagrams follow in their own commits: d2 and the Libertinus
  fonts in `flake.nix`, a d2 rule in the `Makefile`'s `make spec`, `chain.d2` and `load.d2` in
  place of the mermaid sources and `mermaid.json`.
