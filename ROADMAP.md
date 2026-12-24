# Roadmap

- [x] Build a standalone visual command demo in `web/`.
- [x] Check CallText 5010 availability. Keep the firmware out of the distribution.
- [x] List installed eSpeak NG variants and check local tools with `doctor`.
- [x] Build the Go CLI with text, stdin, file input, voice, rate and audio output.
- [x] Add Go checks to `just check`. Test all six encoders with silence.
- [x] Add `--language` with a loopback LibreTranslate endpoint by default.
- [ ] Check live translation, playback and speech export on Linux and macOS. Load a sample in Strudel.
- [ ] Embed a real Ghostty Web terminal in a plain `div`. Remove the floating window and emoticon. Keep the demo separate from the CLI.
- [ ] Add approved audio samples to the static demo. Check examples against the CLI.
- [ ] Measure startup and time to first audio with a fixed input before adding streaming.
