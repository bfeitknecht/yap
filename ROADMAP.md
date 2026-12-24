# Roadmap

- [x] Build a standalone visual command demo in `web/`.
- [ ] Check original engine availability and redistribution terms. Label presets and original voices separately.
- [ ] Build the Go CLI. Support text, stdin, `-f`, `-v`, `-r` and `-o`. Send errors to stderr. Reserve stdout for piped output.
- [ ] Test playback and WAV export on Linux and macOS. Add Go checks to `just check`.
- [ ] Add `--language` for translation. Require explicit configuration for remote requests.
- [ ] Test AIFF, FLAC and MP3 export. Check a sample in Strudel.
- [ ] Add approved audio samples to the static demo. Check examples against the CLI.
- [ ] Measure startup and time to first audio with a fixed input before adding streaming.
