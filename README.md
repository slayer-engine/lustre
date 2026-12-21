# lustre

_Hero banner scene: [doc/media/assets/banner.yaml](doc/media/assets/banner.yaml) (render with `slayer draw`)._

Shared presentation, chrome, and schema-driven control layer for Slayer-engine
GoGPU front-ends (`ferruccio`, `ferruccio-clay`, and `slayer/ramen/viewport`).

## Dependency rule

`lustre` never imports `slayer`, `manufactory`, or any scene/renderer package.
Both `ferruccio` and `ramen` depend downward on `lustre`:

- Pure layout, hit-testing, scaling, and `assess.SpecDescriptor` control
  generation live at the root package (zero GPU dependencies).
- Optional GPU overlay (`Overlay` + `hud.wgsl` + SF Pro/Mono faces) will live
  in a subpackage (`lustre/overlay`) so callers can adopt the pure layer first.

## Ownership boundary

- **Lustre owns:** controls, hit-testing, hover diffing, DPI coordinate
  conversion, modal-drag `dt` smoothing, title throttling, overlay chrome, and
  (later) a generic scrollable diff/confirm pane.
- **Callers own:** scene construction, camera/scrubber gestures, rendering
  backends, GPU device ownership, keybindings, source editing, and save/commit
  semantics.
