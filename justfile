# List commands.
default:
    @just --list

# Run the same checks as CI.
check: (fmt "--check") lint test build

# Format sources. Use --check to report differences.
[positional-arguments]
fmt *flags:
    @if [ "$#" -eq 1 ] && [ "$1" = "--check" ]; then treefmt --ci; else treefmt "$@"; fi

_deps:
    cd web && bun install --frozen-lockfile

# Run Go vet and check TypeScript types.
lint: _deps
    go vet ./...
    ruff check --no-cache worker.py install_voice.py
    cd web && bun run typecheck

# Test the CLI and demo.
test: _deps
    go test ./...
    cd web && bun test

# Build bin/yap and web/dist.
build: _deps
    go build -o bin/yap .
    cd web && bun run build

# Run yap from source.
[positional-arguments]
run *args:
    @go run . "$@"

# Install one Piper language pack before going offline.
[positional-arguments]
voice code:
    @"$YAP_PYTHON" -I install_voice.py "$1"

# Run Ghostty Web with the local CLI and live reload on http://127.0.0.1:8080.
[arg("port", long)]
serve port="8080": _deps
    go build -o bin/yap .
    cd web && bun run serve {{ quote(port) }}

# Build the amd64 demo image and push it to GHCR. Log in with skopeo first.
publish tag:
    $(nix build --no-link --print-out-paths .#image) | nix run --inputs-from . nixpkgs#skopeo -- copy docker-archive:/dev/stdin {{ quote("docker://ghcr.io/bfeitknecht/yap:" + tag) }}
