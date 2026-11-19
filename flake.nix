{
  description = "ssca: dev shell (Go)";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAll (pkgs: {
        default = pkgs.mkShellNoCC {
          packages = [
            # Go
            pkgs.go # go.mod's `go` line must not ask for a newer one
            pkgs.gopls # editor language server
            pkgs.golangci-lint
            # base
            pkgs.gnumake
            pkgs.git
            # spec: make spec renders spec/diagrams/*.d2 to the SVGs committed beside them with d2,
            # which needs no browser on any system listed above, and compiles spec/main.typ to a
            # PDF with typst. mermaid-cli was left out: nixpkgs builds it with a headless Chrome
            # only on Linux (spec ADR-0018).
            pkgs.d2
            pkgs.typst
          ];
          # The spec's font, Libertinus Serif, for d2: typst draws an SVG's text in its own font and
          # ignores the fonts the SVG embeds, so d2 lays out its labels in the font typst then sets
          # them in. make spec passes d2 the files of this directory.
          SSCA_SPEC_FONTS = "${pkgs.libertinus}/share/fonts/truetype";
        };
      });
    };
}
