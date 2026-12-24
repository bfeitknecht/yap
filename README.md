# yap

A local-first speech CLI inspired by macOS `say`. The CLI is in [planning](ROADMAP.md).

The [Bun demo](web/) shows proposed commands. Pick a voice, language and output.
Copy the command or try another line. The demo uses fixed translations. It produces no audio.

```nu
direnv allow
just
just serve
```

Use `just build` to generate the static site in `web/dist/`.
Run `just fmt` and `just check` before you commit.
