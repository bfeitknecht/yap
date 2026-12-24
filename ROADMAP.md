# Roadmap

- [x] Build a standalone visual command demo in `web/`.
- [x] Check CallText 5010 availability. Keep the firmware out of the distribution.
- [x] List installed eSpeak NG variants and check local tools with `doctor`.
- [x] Build the Go CLI with text, stdin, file input, voice, rate and audio output.
- [x] Add Go checks to `just check`. Test all six encoders with silence.
- [x] Add PCM settings, silence trimming and loudness normalization for samples.
- [x] Add pitch, four effects and ZIP export with a Strudel manifest.
- [x] Add `--language` with a loopback LibreTranslate endpoint by default.
- [ ] Check live translation, playback and speech export on Linux and macOS. Load a sample in Strudel.
- [ ] Embed a real Ghostty Web terminal in a plain `div`. Remove the floating window and emoticon. Keep the demo separate from the CLI.
- [ ] Add approved audio samples to the static demo. Check examples against the CLI.
- [x] Process live transcripts one line at a time. On Linux, send `roger roger\n` and close stdin after 200 ms. First text output: `bin/yap --dry-run` 201 ms, `bin/yap --dry-run --lines` 3 ms.
- [ ] Measure time to first audio with the same input on a playback device.
