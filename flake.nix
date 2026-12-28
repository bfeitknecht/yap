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
        pkgs.ruff
      ];
    in
    {
      devShells = systems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          outspoken = pkgs.stdenv.mkDerivation {
            name = "outspoken-speech-43e0d23";
            src = pkgs.fetchzip {
              url = "https://codeload.github.com/tgeczy/outspoken-speech/tar.gz/43e0d236a28df0cc8c5d097d4c9740b078177858";
              extension = "tar.gz";
              hash = "sha256-s8Peq+OcnuIaWhdE/aeZ52Cc8KhkIcVKx6uxKgURBkM=";
            };
            buildPhase = "sh build_linux.sh";
            doCheck = true;
            checkPhase = "build/linux/osp_selftest";
            installPhase = ''
              install -Dm755 build/linux/osp_host "$out/bin/osp_host"
            '';
          };
          piper = pkgs.piper-tts.override {
            withTrain = false;
            withHTTP = false;
            withAlignment = false;
          };
          model = "en_GB-vctk-medium.onnx";
          python = pkgs.python3.withPackages (ps: [
            (ps.toPythonModule piper)
            ps.ctranslate2
            ps.sentencepiece
            ps.py3langid
          ]);
          fetch = base: file: sha256: {
            name = baseNameOf file;
            path = pkgs.fetchurl {
              url = "https://huggingface.co/${base}/${file}";
              inherit sha256;
            };
          };
          packs = builtins.fromJSON (builtins.readFile ./voice-packs.json);
          ko = fetch "onnx-community/Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231";
          styles = builtins.fromJSON (builtins.readFile ./kokoro.json);
          kokoro = pkgs.linkFarm "yap-kokoro" (
            [
              (ko "onnx/model_quantized.onnx" "fbae9257e1e05ffc727e951ef9b9c98418e6d79f1c9b6b13bd59f5c9028a1478")
              (ko "tokenizer.json" "77a02c8e164413299b4b4c403b14f8e0e1c1b727db4d46a09d6327b861060a34")
            ]
            ++ pkgs.lib.mapAttrsToList (file: ko "voices/${file}") styles
          );
          source = "rhasspy/piper-voices/resolve/6f75de497640247e030d7607ac2a5fe335b6f8e9";
          voices = pkgs.linkFarm "yap-voices" (
            builtins.concatMap
              (
                lang:
                let
                  v = packs.${lang};
                in
                [
                  (fetch source v.path v.model)
                  (fetch source "${v.path}.json" v.config)
                ]
              )
              [
                "en"
                "de"
                "es"
                "fr"
              ]
          );
          mt = fetch "jncraton/m2m100_418M-ct2-int8/resolve/7c1b2620a4e58dacecbd8bf89cfd6da7eb9eb7b0";
          translation = pkgs.linkFarm "yap-m2m100" [
            (mt "model.bin" "d6703dd9f920ff896e45c3d97b490761bed5944937b90bbe6a7245f5652542d4")
            (mt "config.json" "4244772990e30069563e3ddfb4ad6dc95bdfd2ac3de667ea8858c9b0a8433fa8")
            (mt "shared_vocabulary.json" "7eb5d0ff184c6095c7c10f9911c0aea492250abd12854f9c3d787c64b1c6397e")
            (mt "sentencepiece.bpe.model" "d8f7c76ed2a5e0822be39f0a4f95a55eb19c78f4593ce609e2edbc2aea4d380a")
          ];
        in
        {
          default = pkgs.mkShellNoCC {
            CGO_ENABLED = "0";
            YAP_VCTK_MODEL = "${voices}/${model}";
            YAP_KOKORO = "${kokoro}";
            YAP_PYTHON = "${python}/bin/python3";
            YAP_TRANSLATION = "${translation}";
            YAP_VOICE_URL = "https://huggingface.co/${source}/";
            packages =
              tools pkgs
              ++ [
                pkgs.treefmt
                pkgs.bun
                pkgs.espeak-ng
                pkgs.ffmpeg-headless
              ]
              ++ pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [
                outspoken
                (pkgs.writeShellScriptBin "osp_extract" ''
                  exec ${pkgs.python3}/bin/python3 -I ${outspoken.src}/tools/extract_rom.py "$@"
                '')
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
