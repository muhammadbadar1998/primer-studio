# AGENTS.md

Primer Studio is a deterministic Go + Ebitengine laboratory for evolutionary, game-theoretic,
economic, and epidemiological simulations. It renders a 2.5D isometric arena with live vector
analytics, generation history/scrubbing, A/B experiments, presets, and exports, and it ships as
a pure-Go desktop binary and a WASM web app.

- ALWAYS USE PARALLEL TOOLS WHEN APPLICABLE.
- The default branch in this repo is `main` and it is **merge-only**. Never push or commit
  directly to `main`; create a `type/slug` branch, push it, and open a **Draft PR**
  (`gh pr create --draft`). The only exception is an explicit user instruction for that
  specific change.
- Prefer automation: execute requested actions without confirmation unless blocked by missing
  information or safety/irreversibility.
- **Low-noise output**: do not narrate file reads or routine tool calls; output a concise plan
  before editing, blockers if any, and the final verification commands/output.
- **Single vertical slice**: finish one cohesive, tested slice before starting another.
- **Workflow**: read [`.kilo/WORKFLOW.md`](./.kilo/WORKFLOW.md) before planning any change.

## Architecture Facts

| Path | Purpose |
|---|---|
| `cmd/primer-studio/` | Ebitengine entry point: window setup, icon, TPS/vsync, `RunGame`. |
| `cmd/wasm-serve/` | Tiny stdlib static server with `application/wasm` MIME and no-cache headers. |
| `internal/engine/` | Deterministic clock, ChaCha8 RNG, spatial grid, world/agent model, params, telemetry, snapshots/history/branching, turbo runner. **No Ebitengine imports.** |
| `internal/modules/` | `Module` interface implementation + seven modules (natural selection, hawk-dove, altruism, repeated PD, RPS, market, epidemic) and the composable sandbox. **No Ebitengine imports.** |
| `internal/render/` | Theme/palette, isometric projection, board, blobs, shadows, badges, vector chart primitives. |
| `internal/ui/` | App loop, input routing, immediate-mode toolkit, sidebar, timeline, inspector, analytics drawer. |
| `internal/presets/` | Ten typed presets with A/B variants and scheduled changes. |
| `internal/storage/` | `Provider` interface, scenario schema/validation, telemetry CSV/JSON export; native and `js/wasm` implementations. |
| `internal/assets/` | `//go:embed` Noto Sans/Mono fonts with OFL notices. |
| `web/index.html` | WASM shell (loads `wasm_exec.js`, instantiates the module, focuses the canvas). |
| `scripts/verify.sh`, `scripts/verify-wasm.sh` | Formatting/vet/test/build gates and WASM artifact checks. |

`internal/engine` and `internal/modules` must have **zero** Ebitengine imports; verify with
`go list -deps ./internal/engine ./internal/modules`. `internal/render` and `internal/ui` may
import Ebitengine but must not mutate engine state except through engine APIs.

## Build and Dev

- **Go**: 1.25+ (the module declares `go 1.25.0`; the local toolchain is newer). **No CGo**:
  every build target sets `CGO_ENABLED=0`.
- **Build**: `go build ./...` or `make build` (`bin/primer-studio`).
- **Run**: `go run ./cmd/primer-studio` or `make run`.
- **Test**: `go test ./...`; race: `go test -race ./...`; single test:
  `go test ./internal/<pkg> -run TestName -v`.
- **Format**: `gofmt -w cmd internal` (CI checks `gofmt -l cmd internal`).
- **Verify**: `bash scripts/verify.sh` (gofmt + vet + tests + native build + wasm build).
- **WASM**: `make wasm` produces `web/primer-studio.wasm` and copies
  `$(go env GOROOT)/lib/wasm/wasm_exec.js`; `make serve` serves `127.0.0.1:8080`.
- **Hermetic tests**: engine/module/preset/storage tests use fixed seeds and `t.TempDir()`.
  Do not write under the repo outside `bin/`, `web/`, or temp dirs.

## Engine Invariants

- **Determinism**: all simulation randomness comes from the seeded `engine.RNG` (ChaCha8 from
  `math/rand/v2`). Never iterate maps in `Step`/`EndDay`; iterate slices/ID order. Tie-break
  nearest/partner queries by `(distance, ID)`. Two identical configs produce identical worlds.
- **Tick model**: `SimTick = 1/60 s`, `TicksPerDay` default 300. Speed multipliers only change
  the number of ticks executed; `Update()`/`Draw()` timing never affects outcomes.
- **Snapshots**: deep struct copies (never gob/JSON), including RNG bytes via
  `ChaCha8.MarshalBinary`; 500-snapshot / 10k-telemetry-row caps.
- **Branching**: `BranchAt(day)` clones that snapshot, truncates the future, preserves params
  from that day, and returns a paused engine.
- **Turbo/A-B**: the engine write lock serializes simulation; UI reads under `RLock`. Never
  call Ebitengine APIs off the main goroutine. Each side owns an independent RNG/history.
- **No stubs**: a module is done only when its math tests, presets, renderer visuals, inspector
  fields, charts, and formula panel exist.

## Quality Checks

| Area | Checks |
|---|---|
| All | `bash scripts/verify.sh` |
| Engine | `go test ./internal/engine` (RNG, grid, clock, params, snapshots, determinism) |
| Modules | `go test ./internal/modules` (per-module math) |
| Presets | `go test ./internal/presets -run TestAllPresets` |
| Storage | `go test ./internal/storage` |
| WASM | `bash scripts/verify-wasm.sh` (artifacts + MIME serve smoke) |
| Purity | `go list -deps ./internal/engine ./internal/modules` has no Ebitengine |

If a check cannot run (for example no X server for a graphical UAT), state exactly which check
was not run — never claim green without running it.

## Verification Protocol

Evidence is a command you ran and the output it produced — not "the tests pass".

| Tier | Applies to | Required |
|---|---|---|
| 0 | Every change | `gofmt -l cmd internal`, `go vet ./...`, `go test ./...`, `go build ./...` |
| 1 | Any new/changed test | Mutation proof: break the guard, watch the test fail, restore, watch it pass |
| 2 | Observable behavior: build/run/wasm/export/storage | Run it end-to-end in a scratch dir; check exit code and side effects |
| 3 | Documentation claims | Every documented command has been run once or is covered by a test |
| 4 | Before declaring done | Ledger cell holds observed output; no `TODO`; un-runnable checks named |

Mutation check (restore afterwards):

```bash
cp internal/<pkg>/<file>.go /tmp/kilo/<file>.go.bak
# reintroduce the exact bug the test claims to catch
go test ./internal/<pkg> -run <TestName>   # must FAIL
cp /tmp/kilo/<file>.go.bak internal/<pkg>/<file>.go
go test ./internal/<pkg> -run <TestName>   # must PASS
```
