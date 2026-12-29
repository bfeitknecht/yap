# yap

A local-first speech CLI inspired by macOS `say`.

```nu
direnv allow
just build
./bin/yap "hello world"
./bin/yap -v '?'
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
hex transcribe recording.m4a | ./bin/yap -l de
hex dictation stop --print | ./bin/yap -v story
```

[Hex](https://github.com/anomalyco/hex/blob/dev/docs/cli.md) handles recording and recognition.
Start dictation in Hex before you use `stop --print`.
For live input, pipe one final transcript per line. `yap` speaks each line once.

## Voices

The Nix shell includes English, German, French and Spanish Piper models.
Use `yap -v '?'` to list presets, installed voices and available packs.
Speech and translation run offline. For an extra language, run `just voice ja`
while online. Then use `-v piper:ja` to speak Japanese text without translation.
Only the setup command downloads the extra model and configuration from
[Piper](https://huggingface.co/rhasspy/piper-voices/tree/6f75de497640247e030d7607ac2a5fe335b6f8e9).
The installer checks both SHA-256 hashes and saves the files in the user cache under `yap`.
Check the model card beside each voice for its terms.
The demo downloads a missing voice on first use and then runs the command.

For Swiss German, write dialect text. `-l ch` has no usable translator yet.

```nu
just voice ch
./bin/yap -v piper:ch "Grüezi mitenand, wie gaats?"
```

`ch` is Zürich. Other dialects are `ch-ag`, `ch-be`, `ch-bs`, `ch-gr`, `ch-lu`, `ch-sg` and `ch-vs`.
These [SwissDial voices](https://huggingface.co/d41k4n/piper-swissdial) use the ETH Zürich
[SwissDial](https://mtc.ethz.ch/research/natural-language-processing/swiss-voice.html) corpus.
The license is [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/): no commercial use.

The CLI and demo share a local worker over a private Unix socket.
It keeps the translator, Kokoro and the last two Piper models in memory after use.
It exits after 90 seconds without a request.

| Preset               | VCTK speaker | Target rate |
| -------------------- | ------------ | ----------- |
| `narrator` (default) | p226         | 178 wpm     |
| `story`              | p225         | 160 wpm     |
| `news`               | p232         | 170 wpm     |
| `guide`              | p228         | 155 wpm     |

Select any of the 109 speakers with its full name, such as `-v piper:p226`.
Piper treats `-r` as an approximate rate. It needs the model path in
`YAP_VCTK_MODEL` and the matching `.onnx.json` file beside it.

Without the model, macOS uses `say` and Linux uses eSpeak NG. `narrator` and
`story` use Daniel and Serena when installed, or British eSpeak NG otherwise.
You can also select an installed Apple voice directly, such as `-v Whisper`.
Apple supplies these voices through macOS. The project does not distribute them.

[Piper VCTK medium](https://huggingface.co/rhasspy/piper-voices/blob/6f75de497640247e030d7607ac2a5fe335b6f8e9/en/en_GB/vctk/medium/MODEL_CARD)
uses [VCTK 0.92](https://datashare.ed.ac.uk/handle/10283/3443) by Junichi Yamagishi,
Christophe Veaux and Kirsten MacDonald ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)).
The French voice uses [SIWIS](https://datashare.ed.ac.uk/handle/10283/2353) (CC BY 4.0).
The German and Spanish voices use the [Thorsten](https://github.com/thorstenMueller/Thorsten-Voice)
and [Davefx](https://github.com/OHF-Voice/voice-datasets) datasets (CC0).

`hal`, `missile`, `klatt`, `hush`, `intercom`, `probe` and `mainframe`
are eSpeak NG presets. Each sets a pitch, rate and voice variant.
Select a variant with its full `espeak:` name.

`-p` shifts pitch in semitones from −12 to 12. Pitch shifts require FFmpeg.
Pitch-shifted playback uses ALSA on Linux and `afplay` on macOS.

## Classic voices

```nu
./bin/yap -v brian "He just gave away his queen."
./bin/yap -v google "Your destination is on the left."
./bin/yap -v tiktok "I tried this three times."
./bin/yap -v fred --pack cues -o cues.zip "start" "again" "stop"
```

These English presets approximate the named voices with local models.
`yap -v '?'` shows the actual engine. On macOS, `yap` prefers installed
Whisper, Fred, Victoria, Daniel, Samantha and Siri voices.

| Reference                       | Presets                                                         |
| ------------------------------- | --------------------------------------------------------------- |
| Chess Simp                      | `brian` (also `chesssimp`)                                      |
| Google Translate and TikTok     | `google`, `jessie` (also `tiktok`), `influencer`                |
| MacinTalk and Nuance            | `fred`, `victoria`, `air`, `daniel`, `samantha`, `siri`         |
| DECtalk, CallText and Microsoft | `paul` (also `moonbase`), `hawking`, `sam`, `anna`              |
| Microsoft Agent and AT&T        | `bonzi`, `peedy`, `merlin`, `mike`, `crystal`                   |
| IVONA, ElevenLabs and CapCut    | `eric`, `joey`, `amy`, `adam`, `rachel`, `trickster`, `serious` |
| OpenAI                          | `alloy`, `echo`, `fable`, `onyx`, `nova`, `shimmer`             |
| Other speech services           | `jenny`, `aria`, `wavenet`, `gemini`, `cartesia`, `deepgram`    |

For the MacinTalk voices associated with “Satisfaction”, use `fred` and `victoria`.
`air` selects Apple Whisper at 118 wpm. [Pitchfork](https://pitchfork.com/reviews/albums/80-10000-hz-legend/)
describes a whispery MacinTalk voice. The exact Air voice is unconfirmed.
Without Apple voice data, `air` uses an eSpeak whisper. Check `yap -v '?'` for the active engine.

On Linux, the Nix shell includes [outSPOKEN](https://github.com/tgeczy/outspoken-speech).
Use your own Mac disk image with MacinTalk 3 for Whisper and Fred, or MacinTalk Pro for Victoria.
Set the data path before starting `just serve`.

```nu
$env.YAP_MACINTALK = (pwd | path join ".cache" "mac")
osp_extract system.img --out ($env.YAP_MACINTALK | path join macintalk outspoken)
osp_host --list $env.YAP_MACINTALK
./bin/yap -v air "There is a radio on the moon."
```

`hawking` uses eSpeak NG. Hawking used [CallText 5010](https://hawkingsvoice.com/).

Nix includes [Kokoro 82M v1.0](https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX)
(Apache 2.0, about 105 MB with English voices). The worker mixes voice styles
before synthesis. No provider account or API key is needed.

## Translation

```nu
./bin/yap --language de --dry-run "good morning"
./bin/yap -l fr -o greeting.wav "good morning"
```

The Nix shell includes [M2M100 int8](https://huggingface.co/jncraton/m2m100_418M-ct2-int8)
(about 496 MB). `-l` detects the source language and translates locally.
Short phrases can cause detection errors. Use `--dry-run` to check the translation
without installing a voice. Use a two-letter target code. `es-MX` and `en-US`
select regional voices. The default uses Piper where available, then eSpeak NG.
Translation and speech support different sets of languages.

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
opens a loopback server at `http://127.0.0.1:8080`. Open this address in a browser.
Press Enter to try the example. Select a footer example to run it immediately.
Use the arrow keys for history. Press Ctrl+C to cancel.

The terminal runs `bin/yap` directly. It plays WAV audio in the browser.
Use `-o` with a filename to download clips or ZIP packs. Drop a text file
up to 4 KiB onto the terminal to use `-f -`. The browser cannot open host paths.
Use `yap --lines` for successive prompts. Send a blank line or press Ctrl+D to exit that mode.

```nu
just
just serve
```

## Deployment

The public demo at `https://yap.0xbf.ch` is a Knative service in the `whimsy` namespace.
Nix builds the amd64 image. It includes the bundled models, Japanese and Zürich German.

`just release` tags the version in `VERSION`. The spindle mirrors the tag to
`github.com/bfeitknecht/yap`, where GitHub Actions publishes the image. Never push to the mirror.

```nu
just release
(kn service create yap -n whimsy --image ghcr.io/bfeitknecht/yap:v0.1.0 --port 8080
  --node-selector kubernetes.io/arch=amd64 --scale-max 1
  --request cpu=250m,memory=1Gi --limit cpu=2,memory=2Gi)
```

`YAP_ORIGIN` starts the public mode. It accepts requests from that origin only.
It limits commands to 500 characters, runs two commands at a time and allows
20 commands per client each minute. It never downloads voices.

`just build` writes static assets to `web/dist/`. The terminal needs the local Bun server to run commands.
Run `just fmt` and `just check` before you commit.
