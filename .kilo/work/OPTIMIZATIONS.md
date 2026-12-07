# Optimizations

## Open

- **300-agent 60 FPS target.** The renderer must keep 300+ animated blobs near 60 FPS with
  batched vector paths, reusable scratch buffers, capped text/badge draws, and no per-agent
  image allocation. Measure with the F3 debug HUD and engine/render benchmarks; no FPS claim
  without a manual/GPU observation.
- **Snapshot memory budget.** 500 snapshots × up to 1000 agents may exceed a reasonable budget.
  Benchmark `Snapshot` clone cost before locking the cap; if needed, lower the cap or compact
  per-agent snapshots. Record the measured number here.

## Deferred candidates

- Offscreen caching of static board geometry (only if manual profiling shows the board redraw
  dominating).
- Histogram/telemetry downsampling for very long histories (only if charts show frame cost).
- SIMD/batch vector fills for overlapping blobs (revisit after the 300-agent benchmark).

## Measured findings

- Pending: engine step (300 agents), grid build/query, snapshot clone, draw-list sort.

## 2026-12-06 UAT round

- `BenchmarkStepDay` (120-tick day, default params, Ryzen 5 8645HS): 0.82-1.72 ms/day
  (583-1214 days/s) across all eight modules; allocations 70-526 per day.
- `BenchmarkAdvanceFrame` (one 1/60 s tick): 4.7-98.5 µs/tick; 10k-210k ticks/s. Natural
  selection and sandbox are the heaviest modules.
- `BenchmarkAnalyticsDataPrep` (3k telemetry rows, 700-point downsample, six groups):
  ~0.16 ms/op, 154 KB/op, 14 allocs/op.
- `BenchmarkTelemetryCacheHit`: 0 B/op, 0 allocs/op after the per-side cache landed.
- Implemented:
  - Per-side telemetry cache keyed by `(beforeDay, rows, lastDay)`; UI history reads no longer
    copy up to 10k rows every frame.
  - Dense-scene path: >300 living agents render as simple circles with no shadows/eyes/
    accessories (selected agent keeps full detail).
  - Pending-input accumulation avoids re-reading input and fixes missed clicks at low FPS.
  - F3 HUD records FPS/TPS, update/step/draw ms, agents/events, snapshots/telemetry rows.
- Remaining render risks: vector fill cost for blobs at 300+ agents, chart polygon fills per
  frame, and text draw count. Measure on a GPU host before optimizing further.

## 2026-12-07 queued rendering & runtime audit

- [CANDIDATE] User queued a Rendering & Runtime Audit for the next plan session; full text and
  checkboxes live in `PLAN.md` (min-max bucket downsampling, offscreen chart caching while
  paused, per-frame allocation audit, draw-call batching via `ebitenginedebug`,
  `RecyclableSubImage`/`Recycle`, worst-case Sandbox `make bench`, 50k-tick memory growth,
  hardware-GPU F3 check, WASM browser parity).
