# yap

A local-first speech CLI inspired by macOS `say`.

```nu
direnv allow
just build
./bin/yap "hello world"
./bin/yap voices
./bin/yap voices --all
./bin/yap -v espeak:robosoft4 "system ready"
./bin/yap -v droid -r 190 "roger roger"
open --raw note.txt | ./bin/yap -v hush
./bin/yap -f note.txt -o note.wav
./bin/yap -o - "hello" | save hello.wav
```

Use `go build -o bin/yap .` to build only the CLI. The binary uses external speech engines. The Nix shell supplies eSpeak NG and FFmpeg.

## Pipes

`yap` normally waits for the end of input. Use `--lines` with a live transcript.
It translates and speaks each nonempty line in order. Each line must be under 1 MiB.
Use `--dry-run` to pipe the text to another command. File export needs one complete input.

```nu
open --raw transcript.txt | ./bin/yap --lines -v intercom
```

## Voices

macOS uses `say` by default. Use `-v Whisper` if you have that Apple voice.
Linux uses eSpeak NG. `yap voices` or `yap -v '?'` lists the choices.

`droid`, `hal`, `missile`, `klatt`, `hush`, `intercom`, `probe` and `mainframe`
are eSpeak NG presets. Each sets a pitch, rate and voice variant.
Use `voices --all` to see the installed variants. Copy the full `espeak:` name.
Use `yap doctor` to check the executables on your path.

Use `--effect radio`, `robot`, `echo` or `lofi` for playback or export.
`-p` shifts pitch in semitones from −12 to 12. Effects require FFmpeg.
Processed playback uses ALSA on Linux and `afplay` on macOS.

Hawking used the [CallText 5010 emulator](https://hawkingsvoice.com/).
I could not verify redistribution rights for its firmware. `klatt` uses eSpeak NG.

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

```nu
./bin/yap -v probe --sample-rate 44100 --bit-depth 16 --trim --normalize -o probe.wav "ready"
```

WAV and AIFF support 16 or 24 bits and 8000 to 192000 Hz. `--trim` cuts
silence at both ends and keeps internal pauses. `--normalize` targets
−16 LUFS. Use a local filesystem with hard links for file export.

## Strudel sample packs

```nu
./bin/yap --pack droids -v droid --effect robot --trim -o droids.zip "roger roger" "negative" "ready"
./bin/yap --pack calls -f calls.txt -o calls.zip
```

Each argument or nonempty input line becomes one numbered WAV.
Extract the ZIP. Serve the files together over HTTP with CORS enabled.
Load the URL of `strudel.json` with `samples()` in Strudel.

## Development

The [Bun demo](web/) shows proposed commands. Pick a voice, language and output.
Copy the command or try another line. The demo uses fixed translations. It produces no audio.

```nu
just
just serve
```

Use `just build` to generate the static site in `web/dist/`.
Run `just fmt` and `just check` before you commit.
