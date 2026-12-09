# Plan — Primer Studio

Source of record: `.kilo/plans/1796592448600-primer-studio-plan.md`.
Branch: `feat/primer-studio` (initial build; created after the first commit).
Tier: **T3** for engine/simulation architecture and determinism; **T2** for implementation;
**T1** for docs and mechanical edits. Escalation trigger: a failing determinism, race, or
render-performance design that survives one T2 fix attempt.

## Status

- Phase 0 (harness bootstrap) in progress.
- Phases 1–17 not started.

## Phase 0 deliverables

| ID | Deliverable | State |
|---|---|---|
| 0.1 | Root `kilo.jsonc` points only at Primer paths and commands | done |
| 0.2 | `.kilo/WORKFLOW.md` recreates the process with Primer commands | done |
| 0.3 | Append-only plugin + package files present | done |
| 0.4 | Six `.kilo/work/*.md` documents created with reference schemas | done |
| 0.5 | `AGENTS.md`, `README.md`, `.editorconfig`, `.gitignore` | done |
| 0.6 | `go.mod` scaffolded and Ebitengine `v2.10.6` fetched | done |

## Baseline (observed)

- Target repo `/home/muadba/Documents/Code/simulations` started empty (no `.git`, no `go.mod`).
- Installed toolchain: `go1.26.8` (`/usr/lib/go-1.26/VERSION`); module declares `go 1.25.0`.
- Ebitengine `v2.10.6` downloaded with `go get`; dependencies `purego`, `gomobile`,
  `hideconsole`, `x/sys`, `x/sync`.
- No display is guaranteed in this environment; engine/module tests stay Ebitengine-free.

## Out of scope (this plan)

Audio, multiplayer/networking/cloud sync, mobile/console targets, CGo dialogs and OS file
pickers, persisting full snapshots to disk, importing external datasets, user-authored
formulas, and cross-architecture bit-identical guarantees.

## Done (archive)

- Planning session: target repo inspected, Ebitengine/Go decision and module scope resolved,
  plan approved at `.kilo/plans/1796592448600-primer-studio-plan.md`.

## Active (2026-12-06) — implementation

Condensed phase order (each phase ends green):

1. Harness bootstrap (this phase).
2. Scaffold: module, Makefile, fonts/assets, theme, empty Ebitengine shell.
3. Engine core: RNG, grid, world/agent, fixed clock, params, snapshots/history/branch + tests.
4. Module interface + shared helpers + natural selection + math tests.
5. Vertical slice: iso board, blobs, natural-selection HUD, sidebar params, population/trait/
   scatter/formula charts, transport controls, inspector, timeline restore.
6. Timeline/A-B/turbo, branch confirmation, scheduled changes.
7. Hawk-Dove with exact matrix ESS and V/C reference lines.
8. Altruism: predators, recognition modes, pedigree relatedness, green beards, Hamilton stats.
9. Repeated PD: strategies, pairing, rounds, noise, memory, reproduction.
10. RPS: well-mixed/spatial, payoff matrix, simplex chart, calibration.
11. Market: distributions, pairing, policies, adaptive prices, equilibrium/DWL.
12. Epidemic: SEIR, interventions, multi-community, R0/Rt.
13. Sandbox: layer composition, validation, charts/formulas.
14. Presets: ten presets, A/B variants, schedules, headless run tests.
15. Storage/export: configs, telemetry CSV/JSON, native and WASM providers, import validation.
16. WASM: make target, shell, server, MIME/focus/storage fixes.
17. Hardening: 300-agent benchmark, FPS debug HUD, snapshot memory audit, no-stub audit,
    full UAT, docs, final state appended to the six working documents.

- Every module phase is complete only when math tests, presets, renderer visuals, inspector
  fields, chart tab, formula lines, and parameters exist.

## Primer Studio — Rendering & Runtime Audit TODO (queued 2026-12-07 for the next plan session)

Queued by the user on 2026-12-07; we go into detail tomorrow. Before implementation it needs the
standard T2 plan treatment: deliverables with "done when" criteria, target files, verification
ledger, UAT commands/states, tier, and out-of-scope list.

### 1. Chart & Telemetry Rendering (`internal/render`)
- [ ] **Verify min-max bucket downsampling:** Check the downsampling logic benchmarked by
  `BenchmarkAnalyticsDataPrep` to ensure it keeps both the **min and max value per horizontal
  pixel bucket** (`2 * chartWidth` points) rather than naive Nth-point stride sampling, so sharp
  population spikes or market crashes never disappear on long runs.
- [ ] **Add offscreen chart caching when idle/paused:** Render static chart backgrounds and
  unchanged series onto an offscreen `*ebiten.Image` and only redraw when telemetry row count,
  visible series toggles, or panel dimensions change—dropping chart CPU/GPU cost to zero while
  paused (`Space`).
- [ ] **Eliminate per-frame allocations in `Draw()`:** Audit `internal/render` and `internal/ui`
  to confirm `ebiten.DrawImageOptions`, `text.DrawOptions`, and vertex/index buffers are
  pre-allocated and reused rather than allocated inside `Draw()`.

### 2. GPU Draw-Call Batching (`internal/render`, `internal/ui`)
- [ ] **Inspect GPU draw call count with `ebitenginedebug`:** Run
  `go run -tags=ebitenginedebug ./cmd/primer-studio` and check stdout to verify isometric tiles,
  agents, and UI elements group into minimal batched `draw-triangles` commands (matching blend
  modes, filters, and texture atlas sources) rather than breaking batches every entity.
- [ ] **Recycle dynamic sub-images:** If any tiles, icons, or UI panels slice sub-images per
  frame, switch to Ebitengine 2.10's `(*ebiten.Image).RecyclableSubImage` + `Recycle()` to
  eliminate sub-image allocations.
- [ ] **Verify no mid-frame render-source mutation:** Ensure no offscreen `*ebiten.Image` has its
  pixels modified after being used as a draw source in the same frame, which forces expensive
  Ebitengine restore-history tracking.

### 3. Simulation & Scrubbing Scale (`internal/engine`, `internal/modules`)
- [ ] **Stress-test worst-case Sandbox presets:** Run `make bench` with maximum agent counts and
  all Sandbox layers active (traits + social + predation + SIR) to verify `BenchmarkStepDay`
  stays comfortably within the 16.67 ms (60 FPS) frame budget at high speed multipliers.
- [ ] **Check long-run memory growth:** Verify how telemetry rows and timeline snapshots scale
  past 50,000+ ticks (e.g., ring buffer, tiered snapshot thinning, or bounded history) so memory
  remains flat during extended runs.

### 4. Runtime & WASM Verification (`cmd/primer-studio`, `web/`)
- [ ] **Confirm hardware GPU acceleration on desktop:** Launch `make run` (not `make run-soft`),
  open the `F3` overlay, and verify the host uses hardware OpenGL/Vulkan at 60+ FPS rather than
  falling back to CPU `llvmpipe`.
- [ ] **Verify WASM parity in browser:** Run `make wasm && make serve`, load
  `http://127.0.0.1:8080`, and confirm WebGL frame pacing, `F3` timings, and chart scrubbing hold
  60 FPS with no console errors.

Constraint: section 4 touches the user's display/browser and stays blocked until the user
explicitly authorizes a graphical run.

## Engineering progress page (2026-12-09)

Tier: T2. Scope: publish the six append-only working documents as a read-only page at
`web/progress.html`, modeled on the ALS tracker layout the user supplied.

Deliverables:
1. `internal/progress` renders the document subset (headings, lists, task items, tables, code,
   links) and extracts milestones from `PROGRESS.md`. Done when `go test ./internal/progress`
   passes and task counts ignore fenced code.
2. `cmd/progress-gen` writes `web/progress-data.json` with canonical tab order, raw GitHub
   links, and last-updated times. Done when the generator exits 0 and the JSON has six docs.
3. `web/progress.html` shows the milestone card and six doc tabs with counts, updated time,
   raw links, loading/empty/error states, and keyboard tabs. Done when the page loads over HTTP.
4. `make progress` feeds `make wasm` and `make serve`; `scripts/verify.sh` regenerates the JSON.
   Done when `bash scripts/verify.sh` and `bash scripts/verify-wasm.sh` pass.
5. Docs updated: README link and the milestone source in `PROGRESS.md`.

Verification ledger: see the 2026-12-09 entry in `PROGRESS.md`.

Out of scope: editing documents from the browser, authentication, live GitHub API reads, and
in-app Ebitengine navigation to the page.
