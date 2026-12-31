# Bubble Tea v2 & The Elm Architecture

`authelia-tui` uses **Bubble Tea v2** (`charm.land/bubbletea/v2`), which structures terminal apps around The Elm Architecture (TEA):

1. **Model** — Immutable-style state (`tui.App`) holding the current snapshot, active tab, filter, overlays, and theme.
2. **Update(msg)** — Pure state transition function receiving typed `tea.Msg` values (`tea.KeyPressMsg`, `tea.MouseClickMsg`, `SnapshotLoadedMsg`, etc.) and returning `(newModel, tea.Cmd)`. No HTTP, disk, or keyring I/O runs inside `Update`.
3. **View()** — Pure renderer returning a declarative `tea.View` (`v.AltScreen = true`, `v.MouseMode = tea.MouseModeAllMotion`).

## Key Bubble Tea v2 Patterns Used Here

- **Declarative `tea.View`:** Screen mode, window title, and mouse mode are returned from `View()` rather than passed as imperative program options.
- **`tea.KeyPressMsg`:** Key matching uses v2 `tea.KeyPressMsg` instead of v1 `tea.KeyMsg`.
- **Automatic light/dark detection:** `Init()` emits `tea.RequestBackgroundColor`; `Update()` handles `tea.BackgroundColorMsg` via `msg.IsDark()` to pick Catppuccin Mocha or Latte automatically when `"theme": "auto"`.
- **Hit-zone pointer (`*layout.Registry`):** `App` owns a pointer registry cleared at the start of `View()`. Sub-views receive `originY` so recorded rectangles match real terminal coordinates even when a filter bar or tab bar shifts the layout down.
- **Zero-PTY unit testing:** Tests render via `View()` and dispatch synthetic `tea.KeyPressMsg` and `tea.Mouse*Msg` messages directly into `Update()`.
