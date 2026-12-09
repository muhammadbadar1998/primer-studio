# Primer Studio

Primer Studio is a deterministic simulation laboratory for watching evolution, cooperation,
competition, markets, and epidemics unfold on a 2.5D isometric board. It is written in Go with
Ebitengine, ships as a pure-Go desktop binary and a WebAssembly web app, and keeps every run
reproducible from a seed.

## What is inside

Seven simulation modules share one engine, one renderer, and one analytics pipeline:

| Module | Question it explores |
|---|---|
| Natural Selection | How speed, size, and sense trade off for food and survival |
| Hawk-Dove | When aggression pays and where the mixed equilibrium sits |
| Altruism / Kin / Green Beards | When alarm calls, tags, and relatedness sustain cooperation |
| Repeated Prisoner's Dilemma | Whether reciprocity and forgiveness beat defection |
| Rock-Paper-Scissors | How spatial structure changes cyclic dominance |
| Supply & Demand Market | How prices converge and how ceilings, floors, taxes, and shocks distort trade |
| Epidemic | How transmission, interventions, and communities shape an outbreak |
| Sandbox | Trait evolution plus one social layer, predation, and an optional SIR overlay |

## Build and run

Go 1.25+ is required (Ebitengine 2.10 requires it). No CGo.

```bash
make build          # bin/primer-studio
make run            # go run ./cmd/primer-studio
make run-soft       # software-EGL fallback (llvmpipe) for hosts where EGL crashes
make test           # go test ./...
make progress       # web/progress-data.json from .kilo/work/*.md
make wasm           # web/primer-studio.wasm + web/wasm_exec.js + progress data
make serve          # http://127.0.0.1:8080
bash scripts/verify.sh
```

For the web target, `make wasm` must be followed by `make serve`; browsers cannot fetch the
module from `file://`.

## Engineering progress

`make progress` publishes the six append-only `.kilo/work` documents as
`web/progress-data.json`. With `make serve`, open
[http://127.0.0.1:8080/progress.html](http://127.0.0.1:8080/progress.html) for the milestone
card and the PLAN, PROGRESS, ISSUES, OPTIMIZATIONS, SIMPLIFICATIONS, and ABSTRACTIONS tabs.
`make wasm` regenerates the data automatically. The page is read-only; each tab links to its
raw file on GitHub. On the web build, the sidebar footer has a Progress button that opens the
page, and the collapsed rail has a P button.

## Continuous integration

`.github/workflows/test.yml` runs `bash scripts/verify.sh`, then `make wasm` and
`bash scripts/verify-wasm.sh` on pull requests. The Pages deploy workflow calls the same test
workflow and waits for it before publishing.

## Controls

- Space: play/pause
- `.` : step one tick
- `D` : step one day
- `R` : reset
- `F` : fit camera
- `C` : toggle charts
- `I` : toggle inspector
- `F3`: debug HUD
- Drag empty stage: pan; wheel: zoom; click a blob: select

## Performance

Press `F3` in the app for the diagnostics overlay: FPS/TPS, update/step/draw milliseconds,
tick and day, living agents, transient events, snapshot count, and telemetry rows.

Run the headless benchmarks with:

```bash
make bench
```

`BenchmarkStepDay`/`BenchmarkAdvanceFrame` measure each module with a 120-tick day.
`BenchmarkAnalyticsDataPrep` measures the per-frame downsample and grouped-series work, and
`BenchmarkTelemetryCacheHit` confirms repeated history reads allocate zero bytes. One-shot
results on a Ryzen 5 8645HS were roughly 0.8-1.7 ms per simulated day (about 580-1200 days/s)
and 0.16 ms for analytics data prep on 3k telemetry rows.

Rendering performance depends on the EGL/OpenGL host. A software `llvmpipe` fallback is much
slower than a real GPU and is not representative of the desktop experience.

## Determinism

All randomness is seeded ChaCha8 and lives in the engine. The same seed, module, and parameters
produce the same run on the same binary/target. Frame timing never affects outcomes; speed
multipliers only change how many fixed ticks are executed.

## Presets

Ten built-in presets cover trait trade-offs, Hawk-Dove equilibria, green-beard collapse,
Hamilton's rule, Tit-for-Tat, spatial versus well-mixed RPS, a market ceiling shock, and
endemic epidemic waves. Supporting presets may be added after the initial ten pass UAT.

## Layout

```
cmd/primer-studio   desktop entry point
cmd/wasm-serve      static server for the WASM target
internal/engine     deterministic core (no Ebitengine)
internal/modules    simulation modules (no Ebitengine)
internal/render     isometric rendering and chart primitives
internal/ui         immediate-mode application shell
internal/presets    typed presets and schedules
internal/storage    config providers and telemetry exports
internal/assets     embedded Noto fonts (OFL)
web/index.html      WASM shell
```

Engine and module code never import Ebitengine, so `go test ./...` runs headless.

## Assets

The embedded Noto Sans and Noto Sans Mono fonts are distributed under the SIL Open Font
License; see `internal/assets/fonts/OFL-NotoSans.txt` and `OFL-NotoSansMono.txt`.
