# Issues

## Open

- **Git history is not initialized.** The target directory has no `.git`; the harness does not
  allow `git init`. File work proceeds; branch/commit/Draft PR steps remain pending until the
  repository is initialized or the user authorizes it.
- **Graphical UAT may be un-runnable here.** Ebitengine needs a display/OpenGL host. Engine,
  module, preset, and storage checks stay headless; UI/browser checks will be reported as
  un-runnable rather than green if no display is available.
- [2026-12-06] **User UAT: buttons often unresponsive, UI glitchy.**
  - Cause hypothesis: `Update` overwrote the input snapshot before `Draw` processed it, so
    `JustDown`/`JustUp` pairs were lost whenever Update ran more than once per Draw (likely at
    low FPS). Fix: accumulate input events in `App.pending` until the next Draw consumes them.
  - Also observed: `drawSidebar` panicked when a sidebar spacer item had a nil `draw` func;
    guard added. Needs a regression test.
- [2026-12-06] **User UAT: UI too small; board hard to read.**
  - Actions: increase default window to 1920x1200, fit the board tighter (0.86 -> 0.94 margin),
    enlarge agent blob radii/minimum, and raise key font sizes where they fit.
- [2026-12-06] **User UAT: simulation feels slow/glitchy despite Go.**
  - Non-app factor: this sandbox only runs Ebitengine with software EGL (`llvmpipe`), so frame
    rate is not representative. Still optimize:
    - Cache telemetry snapshots per side/day instead of copying up to 10k rows every frame.
    - Simplify agent drawing at high counts / tiny radii; avoid per-agent vector paths for
      every eye/accessory when the screen budget is exceeded.
    - Confirm no per-frame map iteration or unbounded allocations in Draw.
- [2026-12-06] **Window discovery delayed UAT.** The app runs headless only with
  `EGL_PLATFORM=x11 GALLIUM_DRIVER=llvmpipe LIBGL_ALWAYS_SOFTWARE=1`; X11 window discovery for
  screenshot capture still needs to be completed. Record exact display/seat if it remains
  unavailable.
- [2026-12-06] [FIX IMPLEMENTED, AWAITING USER RE-TEST] Input is now accumulated in
  `App.pending` across Update ticks and consumed once per Draw. This addresses lost
  JustDown/JustUp pairs at low frame rates behind the "buttons don't respond" report.
- [2026-12-06] [FIX IMPLEMENTED, AWAITING USER RE-TEST] Startup crash from a nil sidebar item
  draw function is guarded; regression test `TestSidebarItemsHaveDrawFunctions` covers it.
- [2026-12-06] [FIX IMPLEMENTED] Visibility: window defaults to 1760x1040, board fit margin is
  0.94, blob radii are larger (minimum 4 px), and toolkit button/tab/value text is 12 px.
  Dense scenes (>300 agents) switch to simplified blobs.
- [2026-12-06] [FIX IMPLEMENTED] Performance: per-side telemetry cache (0 B/call on cache hit),
  dense-agent simplification, and a 5-line F3 diagnostics HUD with update/step/draw timings.
  One-shot benchmark numbers are recorded in `OPTIMIZATIONS.md` and `README.md`.
- [2026-12-06] **Host stability during UAT.** Two long benchmark invocations coincided with the
  user's VS Code crashing; benchmarks are now bounded (`GOMAXPROCS=2`, `GOMEMLIMIT=1GiB`,
  lightweight setup) and `make bench` is the supported entry point. Do not launch interactive
  UAT on the user's display without asking.

## Notes

- **Ebitengine/Go version decision.** Pin Ebitengine `v2.10.6`, which requires Go 1.25+. The
  module declares `go 1.25.0`; the local toolchain is 1.26.8. Do not downgrade to Ebitengine
  2.9 to honour "Go 1.24" literally, because 2.9 reintroduces CGo on Linux/macOS.
- **Hawk-Dove ESS mismatch.** With payoffs 1.5 (hawk vs dove) / 0.5 (dove vs hawk) /
  (V−C)/2 (hawk vs hawk), the exact matrix ESS is not `min(1,V/C)`. The module plots the exact
  matrix ESS as the primary line and `min(1,V/C)` as a separately labelled dashed reference.
- **Text origin.** `text/v2` positions the rendering region top-left; layout helpers use
  top-left coordinates throughout, unlike `text/v1` baseline math.
- **Vector API.** Use `vector.FillPath`/`StrokePath` and the `FillCircle`/`StrokeLine` helpers;
  the old `DrawFilledCircle`/`DrawFilledRect` are deprecated.

## Resolved

- None yet.

## Cross-references

- Engine purity and determinism rules: `AGENTS.md`.
- Phase order and acceptance: `.kilo/work/PLAN.md`.

## Process blockers

- [2026-12-07] `.kilo/work/antislop.md` fetched from the upstream anti-slop repo and referenced in
  `kilo.jsonc` instructions plus `.kilo/WORKFLOW.md`. It is **not committed** because this
  worktree has no `.git` (`git rev-parse` fails). Awaiting explicit approval to initialize a Git
  repository; do not initialize silently.
- [2026-12-07] [DONE] User approved Git initialization. Repository initialized on `main`, initial
  snapshot committed as `9b7d507` (`chore(repo): initial Primer Studio snapshot`).
  `.kilo/work/antislop.md` is tracked (`git ls-files` confirms); worktree clean. No remote is
  configured, so nothing has been pushed.
- [2026-12-07] [DONE] Supersedes the "Git history is not initialized" open item and the "no
  remote" note above: remote `origin` is now configured
  (`https://github.com/muhammadbadar1998/primer-studio.git`). Branch/commit/Draft PR flow is
  active; verification round passed green (see `PROGRESS.md`).
- [2026-12-07] [OPEN] DeepSeek-V4.1 DSML parser bug (ai-dynamo/dynamo #19076) corrupts tool calls
  when a string value contains literal DSML markup. Workaround: BYOK routing (works) and the
  model-side escaping rule saved to project memory. Upstream parser fix still pending.
