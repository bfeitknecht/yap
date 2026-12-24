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

# Check strict TypeScript types.
lint: _deps
    cd web && bun run typecheck

# Test the command demo.
test: _deps
    cd web && bun test

# Build the static site in web/dist.
build: _deps
    cd web && bun run build

# Preview the demo locally.
serve: _deps
    cd web && bun run serve
