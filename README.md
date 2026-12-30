# yap

A local-first speech CLI inspired by macOS `say`. Speech and translation run offline.
Try the demo at [yap.0xbf.ch](https://yap.0xbf.ch).

```nu
just build
./bin/yap "hello world"
./bin/yap -v '?'                                  # list the voices
./bin/yap -v narrator -r 190 "So here's what happened."
./bin/yap -l de "good morning"                    # translate, then speak
open --raw note.txt | ./bin/yap -v hush
./bin/yap -f note.txt -o note.wav
```

The Nix shell supplies the speech engines, the models and FFmpeg.

## Develop

```nu
just serve             # the demo with live reload on http://127.0.0.1:8080
just check             # everything CI runs: format, lint, tests, build
just voice ja          # install one more language
just build --image     # build the image
just release --patch   # tag the next version (or --minor, --major), CI publishes the image
```

## Layout

```text
*.go               the CLI
worker.py          the local model worker
voice-packs.json   pinned Piper voices, kokoro.json the Kokoro styles
web/               the Bun demo
voices/            cloned voices for Pocket TTS
nix/package.nix    models, voices and the container image
```

## Documentation

- [Use](docs/usage.md): pipes, translation, export, sample packs
- [Voices](docs/voices.md): presets, languages, sources, licenses
- [Demo](docs/demo.md): browser terminal, public mode, deployment
- [Open work](ROADMAP.md)

## License

[MIT](LICENSE).
