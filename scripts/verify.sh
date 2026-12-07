#!/usr/bin/env bash
# Primer Studio verification gate: formatting, vet, tests, native build, WASM build.
set -euo pipefail
cd "$(dirname "$0")/.."

unformatted="$(gofmt -l cmd internal)"
if [[ -n "$unformatted" ]]; then
  echo "gofmt needed:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o web/primer-studio.wasm ./cmd/primer-studio
echo "verify: ok"
