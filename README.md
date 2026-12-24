# yap

A local-first speech CLI inspired by macOS `say`.

```nu
direnv allow
just build
./bin/yap "hello world"
./bin/yap voices
./bin/yap voices --all
./bin/yap -v espeak:robosoft4 "system ready"
./bin/yap -v narrator -r 190 "So here's what happened."
open --raw note.txt | ./bin/yap -v hush
./bin/yap -f note.txt -o note.wav
./bin/yap -o - "hello" | save hello.wav
```

Use `go build -o bin/yap .` to build only the CLI. The Nix shell supplies the speech engines and FFmpeg.

## Pipes

`yap` normally waits for the end of input. Use `--lines` with a live transcript.
It translates and speaks each nonempty line in order. Each line must be under 1 MiB.
Use `--dry-run` to pipe the text to another command. File export needs one complete input.

```nu
open --raw transcript.txt | ./bin/yap --lines -v intercom
```

## Voices

The Nix shell includes Piper and a 77 MB English voice model on Linux and Apple Silicon.
The model runs locally. `yap voices` shows the active engine for each preset.

| Preset               | VCTK speaker | Target rate |
| -------------------- | ------------ | ----------- |
| `narrator` (default) | p226         | 178 wpm     |
| `story`              | p225         | 160 wpm     |
| `news`               | p232         | 170 wpm     |
| `guide`              | p228         | 155 wpm     |

Use `yap voices --all` to see all 109 speakers. Select one with `-v piper:p226`.
Piper treats `-r` as an approximate rate. It needs the model path in
`YAP_VCTK_MODEL` and the matching `.onnx.json` file beside it.

Without the model, macOS uses `say` and Linux uses eSpeak NG. `narrator` and
`story` use Daniel and Serena when installed, or British eSpeak NG otherwise.
You can also select an installed Apple voice directly, such as `-v Whisper`.

[Piper VCTK medium](https://huggingface.co/rhasspy/piper-voices/blob/6f75de497640247e030d7607ac2a5fe335b6f8e9/en/en_GB/vctk/medium/MODEL_CARD)
uses [VCTK 0.92](https://datashare.ed.ac.uk/handle/10283/3443) by Junichi Yamagishi,
Christophe Veaux and Kirsten MacDonald ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)).

`hal`, `missile`, `klatt`, `hush`, `intercom`, `probe` and `mainframe`
are eSpeak NG presets. Each sets a pitch, rate and voice variant.
Use `voices --all` to see the installed variants. Copy the full `espeak:` name.
Use `yap doctor` to check the executables on your path.

`-p` shifts pitch in semitones from −12 to 12. Pitch shifts require FFmpeg.
Pitch-shifted playback uses ALSA on Linux and `afplay` on macOS.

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
Piper supports English here. For other target languages, `default`, `narrator` and
`story` use eSpeak NG. Both the translator and the voice must support the language.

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
./bin/yap --pack cues -v narrator --trim -o cues.zip "stand by" "negative" "ready"
./bin/yap --pack calls -f calls.txt -o calls.zip
```

Each argument or nonempty input line becomes one numbered WAV.
Extract the ZIP. Serve the files together over HTTP with CORS enabled.
Load the URL of `strudel.json` with `samples()` in Strudel.

## Development

The [Bun demo](web/) embeds Ghostty Web. `just serve` builds the CLI and
opens a loopback server at `http://127.0.0.1:3000`. Open this address in a browser.
Press Enter to try the example. Type to replace it. Use the arrow keys for history.

The terminal runs `bin/yap` directly. It plays WAV audio in the browser.
Use `-o` with a filename to download clips or ZIP packs. Drop a text file
up to 4 KiB onto the terminal to use `-f -`. The browser cannot open host paths.
Use `yap --lines` for successive prompts. Press Ctrl+D to exit that mode.

```nu
just
just serve
```

`just build` writes static assets to `web/dist/`. The terminal needs the local Bun server to run commands.
Run `just fmt` and `just check` before you commit.
