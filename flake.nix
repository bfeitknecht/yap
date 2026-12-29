{
  # The tools for this repository: `nix develop`, or direnv (`.envrc`).
  description = "yap: offline speech (Go CLI, Bun demo)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      # One formatter per file type (treefmt.toml). `nix fmt`, `just fmt`, CI
      # and Zed's format on save all run this, so the output is the same.
      treefmt =
        pkgs:
        pkgs.writeShellApplication {
          name = "treefmt";
          runtimeInputs = [
            pkgs.nixfmt
            pkgs.prettier
            pkgs.taplo
            pkgs.just
            pkgs.go
            pkgs.ruff
          ];
          text = ''exec ${pkgs.lib.getExe pkgs.treefmt} "$@"'';
        };
      yap = pkgs: import ./nix/package.nix { inherit pkgs; };
    in
    {
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShellNoCC {
          packages = [
            (treefmt pkgs)
            pkgs.just
            pkgs.bun
            pkgs.go
            pkgs.kubectl
            pkgs.ruff
          ]
          ++ (yap pkgs).tools;
          env = (yap pkgs).env // {
            CGO_ENABLED = "0";
          };
        };
      });
      packages.x86_64-linux.image = (yap nixpkgs.legacyPackages.x86_64-linux).image;
      formatter = forAllSystems treefmt;
    };
}
