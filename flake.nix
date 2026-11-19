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
          ];
        };
      });
    };
}
