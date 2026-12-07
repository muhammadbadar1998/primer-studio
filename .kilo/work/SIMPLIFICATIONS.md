# Simplifications

## Landed

- None yet.

## Remaining

- Keep one module registry and one shared helper file; do not duplicate agent spawning,
  mutation, survival/reproduction conversion, or movement between modules.
- Keep one snapshot clone path (struct copies) shared by history, branching, and A/B.
- Keep one `StorageProvider` boundary; do not special-case native/WASM file paths in UI code.
