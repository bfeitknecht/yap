# The models, the voices and the container image. flake.nix takes the shell parts from here.
{ pkgs }:
let
  # A pure build sees no Git tag. `just build --image` and CI set VERSION and use --impure.
  version = pkgs.lib.removePrefix "v" (builtins.getEnv "VERSION");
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
    ps.num2words
  ]);
  fetch = base: file: sha256: {
    name = baseNameOf file;
    path = pkgs.fetchurl {
      url = "https://huggingface.co/${base}/${file}";
      inherit sha256;
    };
  };
  packs = builtins.fromJSON (builtins.readFile ../voice-packs.json);
  ko = fetch "onnx-community/Kokoro-82M-v1.0-ONNX/resolve/1939ad2a8e416c0acfeecc08a694d14ef25f2231";
  styles = builtins.fromJSON (builtins.readFile ../kokoro.json);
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
  # Kyutai Pocket TTS speaks the cloned voices in voices/. The binary needs no PyTorch.
  pocketVersion = "4.0.1";
  pocketBuild =
    {
      aarch64-darwin = {
        target = "aarch64-apple-darwin";
        sha256 = "49136e651701f95d086f34de2c92e3708df884bd5c9607f3f56bfef786c77ba2";
      };
      aarch64-linux = {
        target = "aarch64-unknown-linux-gnu";
        sha256 = "ca370c546733156a4eefddab9755f0e10579f899cd43eafd966335b786f5445a";
      };
      x86_64-linux = {
        target = "x86_64-unknown-linux-gnu";
        sha256 = "f89e1d3c85d5290796eb732407f3ef563243504f01473caf2c8640e5402ba79f";
      };
    }
    .${pkgs.stdenv.hostPlatform.system};
  pocketModel = "https://huggingface.co/kyutai/pocket-tts-without-voice-cloning/resolve";
  pocket = pkgs.stdenv.mkDerivation {
    name = "yap-pocket-tts-${pocketVersion}";
    src = pkgs.fetchurl {
      url = "https://github.com/kyutai-labs/pocket-tts/releases/download/v4.0.2/pocket-tts-${pocketVersion}-${pocketBuild.target}.tar.gz";
      inherit (pocketBuild) sha256;
    };
    config = pkgs.fetchurl {
      url = "https://raw.githubusercontent.com/kyutai-labs/pocket-tts/v${pocketVersion}/pocket_tts/config/german.yaml";
      sha256 = "6e871faf965703751273b6b7878867dd40dd5796991f868742607741bcb78df9";
    };
    weights = pkgs.fetchurl {
      url = "${pocketModel}/1e08e6a23401048648a9fdcfde2f89348215c2a7/languages/german/model.safetensors";
      sha256 = "9fe42605604832349e3f495177bde56b77ae8fee73b2ed4b63236092ccde7621";
    };
    tokenizer = pkgs.fetchurl {
      url = "${pocketModel}/4e1e0a3e611c51c0b4ed8174fc10f32a54644303/languages/german/tokenizer.json";
      sha256 = "2d77849811e3d1b6ae80e5b11b203f57e1847901104d8a0573b34f46f8dddb53";
    };
    nativeBuildInputs = pkgs.lib.optional pkgs.stdenv.hostPlatform.isLinux pkgs.autoPatchelfHook;
    buildInputs = pkgs.lib.optional pkgs.stdenv.hostPlatform.isLinux pkgs.stdenv.cc.cc.lib;
    dontStrip = true;
    installPhase = ''
      install -Dm755 pocket-tts $out/pocket-tts
      cp ${../voices/sbb.safetensors} $out/sbb.safetensors
      sed -e "s|^\(weights_path[a-z_]*\): .*|\1: $weights|" \
        -e "s|tokenizer_path: .*|tokenizer_path: $tokenizer|" $config > $out/german.yaml
    '';
  };
  env = langs: {
    YAP_VCTK_MODEL = "${voices langs}/${model}";
    YAP_KOKORO = "${kokoro}";
    YAP_POCKET = "${pocket}";
    YAP_PYTHON = "${python}/bin/python3";
    YAP_TRANSLATION = "${translation}";
  };
  # MBROLA voices take 676 MB and yap never uses them.
  espeak = pkgs.espeak-ng.override { mbrolaSupport = false; };
  cli = pkgs.buildGoModule {
    name = "yap";
    src = pkgs.lib.fileset.toSource {
      root = ../.;
      fileset = pkgs.lib.fileset.unions [
        (pkgs.lib.fileset.fileFilter (f: f.hasExt "go") ../.)
        ../go.mod
        ../go.sum
        ../voice-packs.json
        ../worker.py
      ];
    };
    vendorHash = "sha256-eooc2ssq8LoAgYUlLu+05xn8SqJIXHpq6M8M6Xk9w5c=";
    env.CGO_ENABLED = "0";
    ldflags = [ "-X main.version=${if version == "" then "dev" else version}" ];
    # The tests need models. Run them with just check.
    doCheck = false;
  };
  modules = pkgs.stdenvNoCC.mkDerivation {
    name = "yap-web-modules";
    src = pkgs.lib.fileset.toSource {
      root = ../web;
      fileset = pkgs.lib.fileset.unions [
        ../web/package.json
        ../web/bun.lock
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
    cp ${../voice-packs.json} $out/voice-packs.json
    cp ${../web}/*.{ts,html,css,json} $out/web/
    cp -r ${modules} $out/web/node_modules
  '';
in
{
  # What the CLI needs to run in the shell.
  env = env core // {
    YAP_VOICE_URL = "https://huggingface.co/${source}/";
  };
  tools = [
    espeak
    pkgs.ffmpeg-headless
  ]
  ++ pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [
    outspoken
    (pkgs.writeShellScriptBin "osp_extract" ''
      exec ${pkgs.python3}/bin/python3 -I ${outspoken.src}/tools/extract_rom.py "$@"
    '')
  ];
  inherit modules;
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
}
