# The commands for this repository.

# List the recipes
default:
    @just --list

# Everything CI runs: format check, lint, tests, build
check: (fmt "--check") lint test build

# Format every file (treefmt.toml). `just fmt --check` only reports.
fmt *flags:
    treefmt {{ if flags == "--check" { "--ci" } else { flags } }}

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

# Build the amd64 image and load it into Podman (smoke test before a release).
image:
    $(nix build --no-link --print-out-paths .#image) | podman load

# Tag vX.Y.Z from VERSION and push (CI on GitHub publishes the image). --check only validates.
release *flags:
    #!/usr/bin/env bash
    set -euo pipefail
    version="$(tr -d '[:space:]' < VERSION)"
    tag="v${version}"
    [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "release: VERSION '$version' is not X.Y.Z" >&2; exit 1; }
    ! git rev-parse -q --verify "refs/tags/$tag" >/dev/null || { echo "release: tag $tag exists; bump VERSION" >&2; exit 1; }
    [[ -z "$(git status --porcelain)" ]] || { echo "release: working tree is not clean; commit first" >&2; exit 1; }
    git fetch -q origin
    [[ "$(git rev-parse HEAD)" == "$(git rev-parse '@{u}')" ]] || { echo "release: HEAD differs from upstream; push or pull first" >&2; exit 1; }
    just check
    if [[ "{{ flags }}" == *--check* ]]; then echo "$tag is ready"; exit 0; fi
    git tag -a "$tag" -m "Release $version"
    git push origin "$tag"
    echo "release: pushed $tag; CI publishes ghcr.io/bfeitknecht/yap"
