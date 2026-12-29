# yap

Read the relevant task in [ROADMAP.md](ROADMAP.md). Keep the change small.
The knot is `origin`. Push only to `git@knot.0xbf.ch:0xbf.ch/yap`.
GitHub is a mirror that builds the image. Run `just release` and `just admin` only on request.

## Boundaries

- Keep the Go CLI at the root. Keep the Bun demo in `web/`.
- Keep `web/dist` static. Never run shell commands from browser input.
- Update demo examples when the CLI syntax changes. Check voice sources before distribution.
- Keep tools in the flake. Use strict TypeScript. Commit `web/bun.lock`.

## Finish

- Run `just fmt`, then `just check`. CI runs the same checks.
- Use `just serve` to inspect UI changes. Check narrow screens and keyboard use.
- Record the command and before and after values for performance changes.
- Update the roadmap and report checks you could not run.
