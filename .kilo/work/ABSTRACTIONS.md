# Abstractions

## Extracted (keep these boundaries)

- `engine.Module` — one interface for all seven modules and the sandbox: params, lifecycle,
  telemetry, charts, formulas, agent description/visual, overlays.
- `engine.RNG` — sole randomness source; snapshots capture `ChaCha8` bytes.
- `engine.Grid` — spatial hash with deterministic tie-breaks, reused for agents and resources.
- `engine.Engine` — sole mutation path for the world; UI reads through `View`.
- `storage.Provider` — one config/export boundary with native and WASM implementations.
- `render.Theme` + role palette — one color role map shared by blobs, charts, and badges.

## Proposed

- `ParamSpec` — declares key, label, group, kind, range, default, enum options, format, apply
  mode, and visibility; modules and UI share it.
- `ChartSpec` — declares chart kind and series dimensions so modules choose tabs without
  drawing code.
- `ScheduledChange` — one typed delayed parameter application validated against apply modes
  and shared by presets, scenario import, and the timeline.
- `presets.Preset` — one typed configuration entry with A/B variants and schedules.
- `storage.Scenario` — one schema-versioned config used by save, load, and import validation.
