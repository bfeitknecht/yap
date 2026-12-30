# Demo

The [Bun demo](../web/) embeds Ghostty Web. `just serve` builds the CLI and
opens a loopback server at `http://127.0.0.1:8080`. Open this address in a browser.
Press Enter to try the example. Select a footer example to run it immediately.
Use the arrow keys for history. Press Ctrl+C to cancel.
The page follows the dark or light mode of the system. Select `light` or `dark` at the top to change it.

The terminal runs `bin/yap` directly. It plays WAV audio in the browser.
Use `-o` with a filename to download clips or ZIP packs. Drop a text file
up to 4 KiB onto the terminal to use `-f -`. The browser cannot open host paths.
Use `yap --lines` for successive prompts. Send a blank line or press Ctrl+D to exit that mode.

## Deploy

The public demo at `https://yap.0xbf.ch` is a Knative service in the `whimsy` namespace.
Nix builds the amd64 image. It includes the bundled models, Japanese and Zürich German.

`just release --patch` (or `--minor`, `--major`) tags the next version. The spindle mirrors the tag to
`github.com/bfeitknecht/yap`, where GitHub Actions publishes the image. Never push to the mirror.

```nu
just release --patch
(kn service create yap -n whimsy --image ghcr.io/bfeitknecht/yap:v0.1.0 --port 8080
  --node-selector kubernetes.io/arch=amd64 --scale-max 1
  --request cpu=250m,memory=1Gi --limit cpu=2,memory=2Gi)
```

`YAP_ORIGIN` starts the public mode. It accepts requests from that origin only.
It limits commands to 500 characters, runs two commands at a time and allows
20 commands per client each minute. It never downloads voices.
