{
  description = "yap development tools";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  outputs =
    { nixpkgs, ... }:
    let
      systems = nixpkgs.lib.genAttrs [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      tools = pkgs: [
        pkgs.go
        pkgs.nixfmt
        pkgs.just
        pkgs.prettier
      ];
    in
    {
      devShells = systems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShellNoCC {
            CGO_ENABLED = "0";
            packages = tools pkgs ++ [
              pkgs.treefmt
              pkgs.bun
              pkgs.espeak-ng
              pkgs.ffmpeg-headless
            ];
          };
        }
      );
      formatter = systems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        pkgs.writeShellApplication {
          name = "treefmt";
          runtimeInputs = tools pkgs;
          text = ''exec ${pkgs.lib.getExe pkgs.treefmt} "$@"'';
        }
      );
    };
}
