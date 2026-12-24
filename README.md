# yap

A local-first speech CLI inspired by macOS `say`.

```nu
direnv allow
just build
./bin/yap "hello world"
./bin/yap voices
./bin/yap -v droid -r 190 "roger roger"
open --raw note.txt | ./bin/yap -v hush
./bin/yap -f note.txt -o note.wav
./bin/yap -o - "hello" | save hello.wav
```

Use `go build -o bin/yap .` to build only the CLI. The binary uses external speech engines. The Nix shell supplies eSpeak NG and FFmpeg.

## Voices

macOS uses `say` by default. Use `-v Whisper` if you have that Apple voice.
Linux uses eSpeak NG. `yap voices` or `yap -v '?'` lists the choices.

`droid`, `hal`, `missile`, `klatt` and `hush` are eSpeak NG presets.
They use different pitch, rate and voice settings. The original Hawking engine is unavailable.

## Translation

```nu
./bin/yap --language de --dry-run "good morning"
./bin/yap -l ja -o greeting.wav "good morning"
```

Start LibreTranslate separately. Install the language models you need.
`-l` sends text to `http://127.0.0.1:5000/translate`. Set `YAP_TRANSLATE_URL`
to use another endpoint. `--dry-run` still sends the text for translation.
Use two-letter codes. A region such as `pt-BR` selects the speech accent.
Translated speech uses eSpeak NG. Both tools must support the language.

## Export

Choose WAV, AIFF, FLAC, MP3, Ogg Vorbis or Opus by file extension.
Use `--format` to override it. `-o -` writes WAV to stdout by default.
FFmpeg converts to 48 kHz mono. WAV and AIFF use 24-bit PCM.
Choose a new filename. `yap` refuses to overwrite files.

## Development

The [Bun demo](web/) shows proposed commands. Pick a voice, language and output.
Copy the command or try another line. The demo uses fixed translations. It produces no audio.

```nu
just
just serve
```

Use `just build` to generate the static site in `web/dist/`.
Run `just fmt` and `just check` before you commit.
