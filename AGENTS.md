# AGENTS.md

Conventions, architecture rules, and workflows for `authelia-tui`.

## Go Conventions

- **Godoc symbol links**: Link referenced types, functions, constants, and methods with Go doc link syntax (`[Backend]`, `[DemoBackend]`, `[Palette.MergeDefaults]`, `[tea.View]`).
- **Mutex discipline**: Always call `defer mu.Unlock()` or `defer mu.RUnlock()` immediately after locking. Extract small helpers for short critical sections.
- **Context & errors**: Pass `context.Context` first on I/O methods. Wrap errors with `%w` and lowercase messages (`ST1005`). Never silently ignore errors (assign intentional ignores to `_`).
- **Small, cohesive packages**: One focused file per domain CRUD handler; keep PRs small and easy to review.

## Bubble Tea v2 Conventions

- Return declarative `tea.View` values from `View()` (`v.AltScreen = true`, `v.WindowTitle = "authelia-tui"`, `v.MouseMode = tea.MouseModeAllMotion` when enabled).
- Match key events against `tea.KeyPressMsg` (never v1 `tea.KeyMsg`).
- Detect light/dark terminal background via `tea.RequestBackgroundColor` in `Init()` and handle `tea.BackgroundColorMsg` (`msg.IsDark()`).
- Configure `bubbles/v2/help.Model` width via `SetWidth(...)`, never direct field assignment.
- Keep `internal/tui/app.go` thin; put reusable widgets in `internal/tui/components/` and screens/adapters in `internal/tui/views/`.
- **Uniform `Backend`:** CRUD handlers must contain zero `if isDemo()` branches. Guard async responses with `sessionGen`.
- **Single-active-overlay (`overlay.go`):** Capture and clear callbacks/IDs *before* invoking a completion callback so chained modals preserve follow-up callbacks.
- **Reverse z-order hit-testing (`layout.Registry`):** Always register containers (`pane.*`, `modal.*`) before child items (`list.row.*`, `confirm.ok`, `contextmenu.item.*`). Pass `originY` to sub-views below top chrome.
- **Zero-PTY tests:** Test both keyboard and mouse paths (including click-outside dismiss, dirty-form discard guard, divider drag, hover stability, and overlay replacement) by rendering via `View(..., zones)` and dispatching synthetic `tea.KeyPressMsg` / `tea.Mouse*Msg` values.

## Security Hygiene

- Never persist passwords to disk or config files.
- Never expose a `--password` CLI flag.
- Never log credentials, cookies, CSRF tokens, API keys, JWTs, or session/refresh tokens, even at `debug` level.
- Default token/session storage to the OS keyring with a short timeout (`2s`). Opt-in plaintext `0600` file persistence lives under `os.UserCacheDir()/authelia-tui/`, separate from `config.json`.

## Commands

```bash
bash scripts/setup-env.sh
make test-race
make vet
make lint
make build
make fmt
make clean
```

## Documentation Map

- `README.md` — landing page and quickstart
- `internal/tui/README.md` — event routing flowchart, hit-zone IDs, component catalog
- `docs/architecture.md` — package map, hybrid Authelia interfaces, backend/overlay/logging/theming
- `docs/bubbletea-and-elm.md` — Elm Architecture & Bubble Tea v2 guide
- `docs/configuration.md` — `config.json`, multi-profile + `admin_url`, env vars, `#token-storage`
- `docs/theming.md` — 16 semantic tokens, 6 built-in presets, custom JSON themes
- `docs/roadmap.md` — phased PR roadmap & full Authelia Web UI parity tracker
