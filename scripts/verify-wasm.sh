#!/usr/bin/env bash
# Check that the WASM artifacts exist, match the toolchain, and serve with the right MIME type.
set -euo pipefail
cd "$(dirname "$0")/.."

test -f web/index.html || { echo "missing web/index.html" >&2; exit 1; }
test -f web/primer-studio.wasm || { echo "missing web/primer-studio.wasm (run make wasm)" >&2; exit 1; }
test -f web/wasm_exec.js || { echo "missing web/wasm_exec.js (run make wasm)" >&2; exit 1; }
test -f web/progress-data.json || { echo "missing web/progress-data.json (run make wasm)" >&2; exit 1; }

go run ./cmd/wasm-serve -addr 127.0.0.1:8099 -dir web -once &
server_pid=$!
trap 'kill "$server_pid" 2>/dev/null || true' EXIT
sleep 2

python3 - <<'PY'
import json
import sys
import urllib.request

base = "http://127.0.0.1:8099"
with urllib.request.urlopen(base + "/primer-studio.wasm", timeout=5) as resp:
    ctype = resp.headers.get("Content-Type", "")
    body = resp.read(4)
if "application/wasm" not in ctype:
    print(f"bad content type: {ctype!r}", file=sys.stderr)
    sys.exit(1)
if body[:4] != b"\x00asm":
    print("wasm magic header missing", file=sys.stderr)
    sys.exit(1)

with urllib.request.urlopen(base + "/progress.html", timeout=5) as resp:
    page = resp.read().decode("utf-8", "replace")
if "Engineering progress" not in page or "progress.js" not in page:
    print("progress page did not load", file=sys.stderr)
    sys.exit(1)

with urllib.request.urlopen(base + "/progress-data.json", timeout=5) as resp:
    data = json.load(resp)
keys = [doc.get("key") for doc in data.get("docs", [])]
expected = ["plan", "progress", "issues", "optimizations", "simplifications", "abstractions"]
if keys != expected:
    print(f"progress docs = {keys!r}, want {expected!r}", file=sys.stderr)
    sys.exit(1)
if not data.get("milestones"):
    print("progress milestones are empty", file=sys.stderr)
    sys.exit(1)
print("wasm artifacts: ok")
PY
