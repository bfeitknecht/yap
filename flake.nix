{
  description = "yap development tools";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  outputs =
    { nixpkgs, ... }:
    let
      systems = nixpkgs.lib.genAttrs [
        "aarch64-darwin"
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
          piper = pkgs.piper-tts.override {
            withTrain = false;
            withJapanese = false;
            withHTTP = false;
            withAlignment = false;
          };
          model = "en_GB-vctk-medium.onnx";
          fetch = name: sha256: {
            inherit name;
            path = pkgs.fetchurl {
              url = "https://huggingface.co/rhasspy/piper-voices/resolve/6f75de497640247e030d7607ac2a5fe335b6f8e9/en/en_GB/vctk/medium/${name}";
              inherit sha256;
            };
          };
          voices = pkgs.linkFarm "yap-vctk" [
            (fetch model "fc3d92d266b1a6c03af2a38215e0eee430ca7fb360f641d7c3dcb17c7670c0f3")
            (fetch "${model}.json" "8cc5a7678bf893c35cb6fde5d0812fb7e2b63e1eef54db250afd525277471f2d")
          ];
        in
        {
          default = pkgs.mkShellNoCC {
            CGO_ENABLED = "0";
            YAP_VCTK_MODEL = "${voices}/${model}";
            packages = tools pkgs ++ [
              pkgs.treefmt
              pkgs.bun
              pkgs.espeak-ng
              pkgs.ffmpeg-headless
              piper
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
