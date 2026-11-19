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
            # spec: make spec compiles spec/main.typ to a PDF. mermaid-cli (mmdc), which renders
            # spec/diagrams/*.mmd to the SVGs committed beside them, is not here: nixpkgs builds it
            # with a headless Chrome only on Linux, and on aarch64-darwin it looks for a Chrome that
            # puppeteer would download at run time. make spec calls mmdc only for a diagram whose
            # source is newer than its SVG, from PATH outside this shell.
            pkgs.typst
          ];
        };
      });
    };
}
