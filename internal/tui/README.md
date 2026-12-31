# `internal/tui` Architecture

## Event Routing Flow

Every keyboard and mouse event flows through `App.Update` in strict priority order:

```mermaid
flowchart TD
    Input["Input Event (Key / Mouse)"] --> Root["App.Update"]
    Root --> Modal{"Modal open?\n(contextmenu -> palette -> themepicker -> confirm -> form -> multiselect)"}
    Modal -- Yes --> ActiveModal["Modal Update(msg, zones)\n(kb + mouse + click-outside)"]
    Modal -- No --> Chrome{"Left-click / hover / drag\non chrome zone?"}
    Chrome -- Yes --> ChromeAction["header.theme / header.auth /\ntab.0..5 / footer.action.* / pane.divider"]
    Chrome -- No --> ActiveView["Active View Update(msg, zones)\n(login or directory)"]
    ActiveModal -. "typed intent msg" .-> Root
    ActiveView -. "typed intent msg" .-> Root
```

## Hit-Zone Z-Order Rules

`layout.Registry.Hit(x, y)` walks recorded rectangles in **reverse registration order**:

1. **Chrome first:** `header.theme`, `header.auth`, `tab.0`–`tab.5`, `footer.action.<id>`.
2. **Containers before children:** `pane.list`, `pane.divider`, and `pane.detail` register before `list.row.<idx>`.
3. **Overlays last:** `modal.confirm`, `modal.form`, `modal.multi`, `modal.palette`, `modal.themepicker`, and `modal.contextmenu` register before their child buttons/items (`confirm.ok`, `form.submit`, `multi.item.<idx>`, `palette.item.<idx>`, `themepicker.item.<idx>`, `contextmenu.item.<idx>`).
4. **Floating context menu compositing:** `contextmenu` renders over the live workspace via Lip Gloss v2 `NewCompositor` / `NewLayer`. Right-clicking outside an open menu closes and re-targets in a single click.

## Core Files & Components

| File / Package | Responsibility |
| --- | --- |
| `app.go` | Thin root `tea.Model` coordinator, `sessionGen` stale-response guard, divider drag, theme persistence |
| `backend.go` | Uniform `Backend` interface, mutex-guarded `DemoBackend`, and `LiveBackend` |
| `commands.go` | Single-source-of-truth `actionSpec` registry (footer chips, context menu, command palette, hotkeys) |
| `overlay.go` | Single-active-overlay coordinator (`overlayKind`), chained-modal safe callback capture, dirty-form discard confirm |
| `actions.go` | Clickable footer shortcut bar (`footer.action.<id>`) |
| `crud_*.go` | Focused per-domain async CRUD handlers (`auth` w/ 2FA, chained password reset, elevation & logout, `users` w/ password & reset, `groups`, `rules` w/ subject & method pickers, `oidc` w/ secret rotation & scope/grant pickers, `security` w/ self-service password, one-time TOTP/recovery modals, Duo device & sign-out-all, `config`) |
| `demo.go` | Realistic built-in Authelia sample dataset |
| `keys.go` | `bubbles/v2/help.KeyMap` bindings |
| `messages.go` | Typed `tea.Msg` contracts tagged with `sessionGen` |
| `layout/` | Rectangular hit-zone `Registry` |
| `components/*` | `confirm` (OSC 8 hyperlinks), `contextmenu`, `filter`, `form` (dirty guard), `logdrawer`, `multiselect`, `palette`, `themepicker`, `toast` |
| `views/*` | `directory` (split-pane list+detail), `login`, and domain adapters (`users`, `groups`, `rules`, `oidc`, `security`, `configview`) |
