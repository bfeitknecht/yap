# Use yap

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
