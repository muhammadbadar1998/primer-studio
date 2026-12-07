# Kilo Workflow: Execution Loop, Model Selection, and Persistent State

Project-level behavior management for Primer Studio. This file governs **how** work is done;
`AGENTS.md` governs **what** the codebase is and which commands to run. When they conflict,
`AGENTS.md` wins on repository facts (layout, commands, conventions) and this file wins on
process.

> Process baseline adapted from the EconData workflow: tiering, append-only work documents,
> test-first implementation, mutation proof, verification ledgers, and Draft PR discipline.
> EconData-specific facts and commands (`.NET`, SQLite, Blazor, DuckDB, `check-db`) do **not**
> apply here. For Primer Studio the equivalents are Go/Ebitengine tests, `scripts/verify.sh`,
> `scripts/verify-wasm.sh`, `make bench`, and the F3 diagnostics overlay.
>
> Supplemental UI instruction: `.kilo/work/antislop.md` is loaded through `kilo.jsonc` and
> applies only to UI, copy, layout, and comment work — never to engine/module logic or
> verification. Follow its mode rules when that surface is touched.

## Chat & Visibility Discipline

- Execute silently: do not narrate individual file reads, search commands, or routine shell
  commands in chat.
- Surface only: (1) the Step 0 plan when approval is required, (2) blockers or open questions,
  and (3) the final verification ledger and Draft PR link.

## Tiered Model Orchestration

Match model capability to task complexity. Do not override the user's selected session/global
model unless configured in `kilo.jsonc` or escalating to T3 reasoning.

| Tier | Task types | Model guidance | Cost discipline |
|---|---|---|---|
| T1 — Mechanical | Scaffolding, boilerplate, docs, README/controls text, renaming, formatting, presets, test fixtures, mechanical edits across many files | Active session/global model (or `small_model` if configured in `kilo.jsonc`) | Fast-path: skip `.kilo/work/` ceremony and execute directly after classifying. |
| T2 — Standard | Feature implementation to an approved plan, tests, module/render/UI wiring, storage provider changes, small refactors, bug fixes with a known cause | Active session/global model (default) | Escalate to T3 on the second failed attempt at the same problem. |
| T3 — Deep | Hard reasoning: determinism design, snapshot/branch semantics, spatial/statistical math, race-free turbo execution, render-performance or EGL/frame-pacing design, root-causing failures with no reproduction | `kilo/deepseek/deepseek-v4.1-flash` (`variant: high`) or the active reasoning model | Use deliberately and briefly; hand results back to T2 for execution. |

Rules:

- **Classify before starting.** State the tier at the top of the plan (Step 0). If unsure,
  start T2; the first failed verification escalates one tier.
- **T3 is for decisions, T2/T1 is for typing.** Use T3 to produce a design, a diagnosis, or a
  diff sketch; execute the resulting edits on a cheaper tier. Do not leave long mechanical
  sequences on T3.
- **Never downgrade verification.** A T1 edit is still formatted, built, and tested.
- **Escalation is one-way within a task.** Go up on evidence (failed builds, failing tests,
  unresolved repro), not on vibes.
- **Record the tier** in the plan and in the commit/PR summary so the model split is auditable.

### Agent routing

Subagents inherit the active session model unless overridden in `kilo.jsonc` under `"agent"`
(`explore`, `code`, `debug`). Do not pass hardcoded third-party model strings on `Task` calls
unless escalating to T3.

| Agent | Suggested tier | Use for |
|---|---|---|
| `code` (default) | T2 | Normal implementation work. |
| `debug` | T3 | Failing tests, determinism/race failures, render-performance or EGL regressions. |
| `explore` | T1 | Read-only searches before planning. |

## Prompt Caching

Keep provider prompt caches warm so long sessions stay cheap and consistent.

- Put stable context first: this file, `AGENTS.md`, the plan. Do not paste large logs or file
  dumps ahead of them.
- Reference files and symbols by path instead of re-pasting their contents; re-read via tools
  only what changed.
- Keep the working documents (`PLAN.md`, `PROGRESS.md`, `ISSUES.md`, `OPTIMIZATIONS.md`,
  `SIMPLIFICATIONS.md`, `ABSTRACTIONS.md`) short and append to the bottom — never delete or
  rewrite prior entries. Churn at the top of the context invalidates the cache.
- Do not rewrite or reorder previously sent sections mid-session. Amendment, not rewrite.
- Start a fresh session per phase when the loop changes tier or when the prior conversation is
  only background; the working documents carry the state instead of the transcript.

## Plan Requirements (T2 / T3 Tasks)

Every T2 or T3 plan MUST include, before it is considered approved:

- **Deliverables** — numbered list, each with a "done when" criterion.
- **Target files** — table of `path` -> change.
- **Definition of Done** — checklist of verifiable outcomes (build/test/format/UAT).
- **UAT** — executable commands and the UI states to check. Prefer headless assertions; when
  behavior is graphical, state the exact window state (focused, analytics open/closed, split)
  and the F3 diagnostics values to inspect.
- **Tier** — T1/T2/T3 plus the escalation trigger.
- **Verification ledger** — table of `Deliverable | Command | Expected | Observed`. Rows may
  start as `TODO`; every row must hold observed output before the plan is complete.
- **Performance evidence** — for engine/render/perf work: `make bench` numbers, F3 draw/update
  milliseconds, CPU/RSS/heap before and after. Never infer FPS from an occluded or
  software-EGL window.
- **Out of scope** — what is deliberately not being built.
- **Open questions** — decisions needed, with a recommended default each.

## Persistent Working Documents (Multi-Step T2 / T3 Tasks)

Six append-only files are the compact source of truth for multi-step or multi-session work. All
live in `.kilo/work/` and are committed with the repo, as are phase plans in `.kilo/plans/`.
(Skip `.kilo/work/` updates on single-shot T1 mechanical edits.)

| File | Purpose | Updated |
|---|---|---|
| `.kilo/work/PLAN.md` | Active plan: requirements, architecture, tests, UAT criteria, tier | Step 0; amended by appending when scope is approved |
| `.kilo/work/PROGRESS.md` | Execution progress: phase, checklist, current step, next action | Phase boundaries and blockers |
| `.kilo/work/ISSUES.md` | Issue tracker: blockers, discovered bugs, follow-ups, broken links | Whenever an issue appears or closes |
| `.kilo/work/OPTIMIZATIONS.md` | Performance, allocations, memory/latency wins and candidates | Phase 3 (Shrink) or whenever a bottleneck is spotted |
| `.kilo/work/SIMPLIFICATIONS.md` | Dead code removed, flattened flows, unnecessary helpers to cut | Phase 3 (Shrink) or during refactoring |
| `.kilo/work/ABSTRACTIONS.md` | Reusable interfaces, shared contracts, boundaries extracted or proposed | Step 0 (Plan) and Phase 3 (Shrink) |

Rules:

- **Strictly append-only.** Never delete, truncate, or overwrite existing entries in any
  `.kilo/work/*.md` file. When closing, resolving, or superseding an item, append a new dated
  bullet referencing it (e.g., `- [YYYY-MM-DD] [DONE] ...`).
- **Enforced by the append-only plugin.** `.kilo/plugin/append-only-work.ts` auto-loads; it
  blocks `write` over an existing `.kilo/work/*.md` and destructive shell edits (`rm`, `mv`,
  `sed -i`, redirection) against that directory. Use `edit` with the existing text kept as
  `oldString`; record corrections as a new dated bullet.
- **Resume from the docs, not the repo.** New session: read `PROGRESS.md`, then `ISSUES.md`,
  then only the files named as the current step's targets.
- **Checkpoint before major edits.** Record the active phase and target files in `PROGRESS.md`.
- **Be terse.** Bullet points, file paths, decisions, commit SHAs. No narration, no diffs.
- **Archive on completion.** When a plan ships, append its completion summary to the bottom of
  `PLAN.md` under `## Done` and append a reset marker to `PROGRESS.md`.
- One active plan per worktree. Parallel work uses separate worktrees, each with its own
  `.kilo/work/`.

## Primer Performance & Graphical UAT

- **Engine benchmarks:** `make bench` (bounded with `GOMAXPROCS=2`, `GOMEMLIMIT=1GiB`) reports
  per-module day/frame costs. Record the command output; do not rely on cached results.
- **Render diagnostics:** press `F3` for FPS/TPS, update/step/draw milliseconds, per-panel draw
  time, agent/event counts, snapshots/telemetry rows, CPU, RSS, heap, goroutines, and host
  load/memory. Use this instead of guessing about performance.
- **Launch:** `make run` or `./bin/primer-studio`; Linux forces the X11 EGL platform so a
  session-wide `EGL_PLATFORM=wayland` does not crash Ebitengine. `make run-soft` is the
  llvmpipe fallback and is not representative of GPU frame rate.
- **FPS claims:** only from a focused, visible window. Occluded windows can be throttled to
  ~1 FPS by the compositor; draw milliseconds and TPS are the reliable app-side metrics.
- **Graphical UAT:** use the documented shortcuts (`Space`, `D`, `R`, `F`, `C`, `I`, `F3`) and
  the F3 diagnostics. State whether analytics, split, and inspector are open, and whether the
  window is focused. If no usable display/GPU exists, mark graphical UAT un-runnable.
- **Screenshots/profiles:** keep them under `/tmp` or another scratch path; do not commit
  binaries or large images. Temporary pprof/heap hooks must be env-gated and removed or kept
  localhost-only; never expose an unauthenticated debug server by default.

## The Six-Phase Loop

T2 and T3 changes run all six phases in order (T1 mechanical edits run Phases 1 -> 2 -> 4 -> 5).

### 0. Plan

- Classify tier (T1/T2/T3) and name the escalation trigger.
- For T1 edits, state a 3-bullet summary and proceed directly to Phase 1.
- For T2/T3 work, write requirements, architecture, test strategy, and UAT criteria into
  `.kilo/work/PLAN.md`.
- Keep scope minimal; state what is explicitly out of scope.
- Check the invariants in `AGENTS.md` the change can violate (engine purity, determinism,
  append-only docs, no CGo, stable tick order).
- **Pause for explicit approval on T2/T3 plans.** Do not write production code before the user
  approves the plan.

### 1. Test first

- Write unit/integration tests **and** UAT assertions before implementation. Express UAT as
  executable checks where possible (`go test`, `scripts/verify.sh`, `scripts/verify-wasm.sh`,
  `make bench`, headless render math) and as a written UI checklist otherwise.
- Tests must be hermetic: use `t.TempDir()`, fixed seeds, and no network. Engine and module
  tests must not import Ebitengine so they run headless.
- Tests must exercise the real engine/module implementation; do not mock deterministic math,
  history semantics, or storage round trips.
- Confirm the new tests fail for the right reason, and record that in `PROGRESS.md`.

### 2. Implement

- Write the minimum production code needed to make the tests pass.
- Keep `internal/engine` and `internal/modules` free of Ebitengine imports.
- All randomness flows through the engine RNG; no map iteration in `Step`/`EndDay`; tie-break
  neighbour and partner queries by `(metric, ID)`.
- UI reads engine state under the engine read lock and mutates it only through engine APIs.
  Never call Ebitengine APIs off the main goroutine.
- Follow `AGENTS.md` style: small files, explicit types, no comments unless they explain a
  non-obvious constant or formula, no global mutable state.

### 3. Shrink

- Re-read the full diff and reduce complexity: delete dead code, collapse helpers, drop
  speculative options, remove duplicated math.
- Append non-trivial simplifications, performance wins, or reusable boundaries to
  `.kilo/work/{SIMPLIFICATIONS,OPTIMIZATIONS,ABSTRACTIONS}.md`.
- Re-run tests after shrinking; behavior must not change.

### 4. Verify

- Run the smallest relevant checks from the `AGENTS.md` quality table:
  `gofmt -l cmd internal`, `go vet ./...`, `go test ./...` (targeted packages first),
  `go test -race ./...`, `go build ./...`, `bash scripts/verify.sh`, and
  `bash scripts/verify-wasm.sh` when web/WASM behavior changed.
- Apply the `AGENTS.md` **Verification Protocol** tiers, including a mutation check for new
  tests that assert an absence.
- For render/performance work, run `make bench` and compare F3 update/step/draw milliseconds,
  TPS, CPU, RSS, and heap before/after. Only claim FPS from a focused, visible window; an
  occluded window or software EGL is not representative.
- For graphical UAT, record the exact window state and use F3 diagnostics. If no usable
  display/GPU exists, mark the UAT un-runnable instead of claiming it passed.
- Fix the root cause of every failure. Never weaken tests, skip checks, or hide warnings.
- Iterate until green; record exact commands and results in the plan ledger and `PROGRESS.md`.
  If a check cannot run here (no display/GPU), say so and mark it un-runnable.

### 5. Commit & Draft PR

- Conventional commit and PR title: `type(scope): summary` (types: `feat`, `fix`, `docs`,
  `chore`, `refactor`, `test`; scopes `engine`, `modules`, `render`, `ui`, `presets`,
  `storage`, `docs`).
- Update README/controls/performance documentation for user-facing changes. If a CI pipeline
  exists, confirm its required checks before calling the PR ready.
- `main` is merge-only. Work on a `type/slug` branch, push origin, and open a **Draft PR** via
  `gh pr create --draft`. Never commit or push directly to `main`; the only exception is an
  explicit user instruction for that specific change.
- If the worktree has no `.git`, record the blocker in `ISSUES.md` and do not initialize Git
  without explicit user approval; still append the final summary to `PROGRESS.md`.
- The PR body must include the verification ledger rows (commands + observed output), the
  test/benchmark result, performance evidence, the tier used, and any un-runnable checks.
- Append the final summary in `.kilo/work/PROGRESS.md` (and the other docs if applicable):
  what changed, UAT results, tier used, commit SHA, and Draft PR URL.
- Report back.

## Structured Logging

Every boundary, state change, and handled error emits one structured log event. Debugging must not
depend on reading source or replaying a session. "Everything" means every boundary and every
failure, not every entity or frame.

**Format**
- Go: `log/slog` with `slog.NewJSONHandler` for the app and long-running runs. A text handler is
  allowed for local tests. One JSON object per line, RFC3339 UTC timestamps.
- Stable keys, never string-concatenated fields. Levels: DEBUG, INFO, WARN, ERROR.
- The logger is built once in `cmd/`, passed explicitly, and never mutated after startup. No
  logger call or package-global logger read inside the engine step or render loop.

**Required fields**
- `ts`, `level`, `msg`.
- `component`: `main`, `engine`, `modules`, `render`, `ui`, `storage`.
- `event`: stable snake_case name (`engine_start`, `module_load`, `render_sample`, `storage_write`).
- Correlation: `run_id` and `seed` per run; `module` per module.
- Context: `tick`, `step`, `ms`, `fps`, `tps`, `frames`, `bytes`.
- `err` on WARN and ERROR. Never put the error text inside `msg`.

**Coverage**
- Startup and shutdown: version, window mode, renderer, module list, seed.
- Module load and unload, with module id and duration.
- Engine and render sampling: one event per sampling interval, not per tick or frame.
- Storage: open, close, write, and read with duration and bytes.
- UI actions: preset apply, reset, pause, resume, parameter changes.
- Every handled error: log once at the handling site at ERROR or WARN, then return it.

**Constraints**
- Never log secrets, tokens, credentials, or raw user data.
- No logger calls inside the engine step, per-entity loops, or per-frame render path. Log at
  sampling boundaries. Logging must not change simulation results or frame timing.
- Sample or aggregate high-frequency events instead of flooding the stream.
- Loggers are injected, not global. Tests use a buffer-backed handler and never write to stderr.

**Verification**
- Tests assert `event` plus required fields for engine, module, render, storage, UI, and error paths.
- The verification ledger records at least one structured startup and one sampling line.
- A new module, render path, or storage action is not done until it emits its events and a test
  asserts them.
