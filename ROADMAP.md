# Roadmap

- [x] Build a standalone visual command demo in `web/`.
- [x] Check CallText 5010 availability. Keep the firmware out of the distribution.
- [x] Show the same complete list with `yap voices` and `yap -v '?'`. Check local tools with `doctor`.
- [x] Add English narration presets for macOS and eSpeak NG.
- [x] Use local Piper VCTK voices for English narration and expose the speaker list.
- [x] Build the Go CLI with text, stdin, file input, voice, rate and audio output.
- [x] Add Go checks to `just check`. Test all six encoders with silence.
- [x] Add PCM settings, silence trimming and loudness normalization for samples.
- [x] Add pitch and ZIP export with a Strudel manifest.
- [x] Add `--language` with a loopback LibreTranslate endpoint by default.
- [ ] Check live translation, playback and speech export on Linux and macOS. Load a sample in Strudel.
- [x] Embed Ghostty Web directly in the page. Run the CLI through a local Bun server.
- [x] Keep focus stable when tapping Run. Show instructions as shell comments.
- [x] Add browser playback, waveform preview and sample downloads.
- [x] Process live transcripts one line at a time. On Linux, send `roger roger\n` and close stdin after 200 ms. First text output: `bin/yap --dry-run` 201 ms, `bin/yap --dry-run --lines` 3 ms.
- [ ] Measure time to first audio with the same input on a playback device.
