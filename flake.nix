{
  # The tools for this repository: `nix develop`, or direnv (`.envrc`).
  description = "yap: offline speech (Go CLI, Bun demo)";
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
      project =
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
          hub = "https://huggingface.co/";
          # Catalog paths are full URLs for voices outside the main repository.
          voice =
            path:
            if pkgs.lib.hasPrefix hub path then
              fetch (dirOf (pkgs.lib.removePrefix hub path)) (baseNameOf path)
            else
              fetch source path;
          voices =
            langs:
            pkgs.linkFarm "yap-voices" (
              builtins.concatMap (
                lang:
                let
                  v = packs.${lang};
                in
                [
                  (voice v.path v.model)
                  (voice "${v.path}.json" v.config)
                ]
              ) langs
            );
          core = [
            "en"
            "de"
            "es"
            "fr"
          ];
          mt = fetch "jncraton/m2m100_418M-ct2-int8/resolve/7c1b2620a4e58dacecbd8bf89cfd6da7eb9eb7b0";
          translation = pkgs.linkFarm "yap-m2m100" [
            (mt "model.bin" "d6703dd9f920ff896e45c3d97b490761bed5944937b90bbe6a7245f5652542d4")
            (mt "config.json" "4244772990e30069563e3ddfb4ad6dc95bdfd2ac3de667ea8858c9b0a8433fa8")
            (mt "shared_vocabulary.json" "7eb5d0ff184c6095c7c10f9911c0aea492250abd12854f9c3d787c64b1c6397e")
            (mt "sentencepiece.bpe.model" "d8f7c76ed2a5e0822be39f0a4f95a55eb19c78f4593ce609e2edbc2aea4d380a")
          ];
          env = langs: {
            YAP_VCTK_MODEL = "${voices langs}/${model}";
            YAP_KOKORO = "${kokoro}";
            YAP_PYTHON = "${python}/bin/python3";
            YAP_TRANSLATION = "${translation}";
          };
          # MBROLA voices take 676 MB and yap never uses them.
          espeak = pkgs.espeak-ng.override { mbrolaSupport = false; };
          cli = pkgs.buildGoModule {
            name = "yap";
            src = pkgs.lib.fileset.toSource {
              root = ./.;
              fileset = pkgs.lib.fileset.unions [
                (pkgs.lib.fileset.fileFilter (f: f.hasExt "go") ./.)
                ./VERSION
                ./go.mod
                ./go.sum
                ./voice-packs.json
                ./worker.py
              ];
            };
            vendorHash = "sha256-eooc2ssq8LoAgYUlLu+05xn8SqJIXHpq6M8M6Xk9w5c=";
            env.CGO_ENABLED = "0";
            # The tests need models. Run them with just check.
            doCheck = false;
          };
          modules = pkgs.stdenvNoCC.mkDerivation {
            name = "yap-web-modules";
            src = pkgs.lib.fileset.toSource {
              root = ./web;
              fileset = pkgs.lib.fileset.unions [
                ./web/package.json
                ./web/bun.lock
              ];
            };
            nativeBuildInputs = [ pkgs.bun ];
            buildPhase = "HOME=$TMPDIR bun install --production --frozen-lockfile";
            installPhase = "mv node_modules $out";
            dontFixup = true;
            outputHashMode = "recursive";
            outputHash = "sha256-onfqWMLU6c1nC3CODBppfbqQ0fzs4WhJxEOj1aihPrE=";
          };
          site = pkgs.runCommand "yap-site" { } ''
            mkdir -p $out/bin $out/web
            ln -s ${cli}/bin/yap $out/bin/yap
            cp ${./voice-packs.json} $out/voice-packs.json
            cp ${./web}/*.{ts,html,css,json} $out/web/
            cp -r ${modules} $out/web/node_modules
          '';
        in
        {
          image = pkgs.dockerTools.streamLayeredImage {
            name = "yap";
            tag = "latest";
            extraCommands = "mkdir -m 1777 tmp";
            config = {
              User = "65532:65532";
              WorkingDir = "${site}/web";
              Entrypoint = [
                (pkgs.lib.getExe pkgs.tini)
                "--"
                (pkgs.lib.getExe pkgs.bun)
                "serve.ts"
              ];
              ExposedPorts."8080/tcp" = { };
              Env = pkgs.lib.mapAttrsToList (k: v: "${k}=${v}") (
                env (
                  core
                  ++ [
                    "ja"
                    "ch"
                  ]
                )
                // {
                  HOME = "/tmp";
                  XDG_CACHE_HOME = "/tmp";
                  PATH = pkgs.lib.makeBinPath [
                    espeak
                    pkgs.ffmpeg-headless
                  ];
                  YAP_ORIGIN = "https://yap.0xbf.ch";
                }
              );
            };
          };
          shell = pkgs.mkShellNoCC (
            env core
            // {
              CGO_ENABLED = "0";
              YAP_VOICE_URL = "https://huggingface.co/${source}/";
              packages =
                tools pkgs
                ++ [
                  pkgs.treefmt
                  pkgs.bun
                  espeak
                  pkgs.ffmpeg-headless
                ]
                ++ pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [
                  outspoken
                  (pkgs.writeShellScriptBin "osp_extract" ''
                    exec ${pkgs.python3}/bin/python3 -I ${outspoken.src}/tools/extract_rom.py "$@"
                  '')
                ];
            }
          );
        };
    in
    {
      devShells = systems (system: {
        default = (project system).shell;
      });
      packages.x86_64-linux.image = (project "x86_64-linux").image;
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
