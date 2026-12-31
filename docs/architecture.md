# Architecture

`authelia-tui` follows a strictly decoupled layered architecture where UI views perform zero I/O and all Authelia operations run asynchronously behind a single `Backend` interface.

## Package Map

```text
cmd/authelia-tui/          # Thin CLI entrypoint (flags, logging, config, tea.NewProgram)
internal/
  config/                  # JSON config, AUTHELIA_TUI_* overrides, profiles, atomic field-scoped writes
  logging/                 # charm.land/log/v2 setup (stderr CLI / 0600 file sink + RingBuffer)
  session/                 # OS keyring (2s timeout), opt-in 0600 cache file, in-memory store
  auth/                    # Connect helpers, keyring probe, user-friendly error formatting
  authelia/                # Domain structs, validators, policy evaluator, YAML reader, HTTP client
  theme/                   # 16-token Palette, 6 presets, auto light/dark, JSON loader, Lip Gloss v2 Styles
  tui/                     # Root tea.Model, Backend, actionSpec registry, overlay coordinator, views & widgets
```

## Hybrid Authelia Interface Model

Authelia exposes multiple complementary control surfaces rather than a single API:

1. **YAML Config Files** (`configuration.yml`, `users_database.yml`) — atomic `0600` [`UsersFileStore`](../internal/authelia/usersfile.go) and comment-preserving `yaml.Node` [`ConfigFileStore`](../internal/authelia/configwrite.go).
2. **`authelia` CLI** — injectable [`CLIRunner`](../internal/authelia/cli.go) and [`cli_storage.go`](../internal/authelia/cli_storage.go) for `config validate`, `access-control check-policy`, `storage user totp/webauthn`, `storage bans`, and `storage schema-info` (gracefully falls back when `authelia` is absent).
3. **HTTP Portal API** — stdlib `net/http` client with cookie jar, `authelia_csrf` extraction / `X-CSRF-Token` forwarding, bounded `io.LimitReader` reads, 1FA/2FA (TOTP, recovery code, Duo), two-step password reset, user/admin elevation gates, self-service account/MFA/WebAuthn/recovery/external-link/session endpoints, and opaque session export/restore.
4. **Admin HTTP API (`v4.40+`)** — optional segregated `admin_url` listener supporting `/api/admin/*` user, group, and elevated session endpoints.

## Uniform `Backend` & `sessionGen` Guard

Both `DemoBackend` (mutex-guarded in-memory store) and `LiveBackend` implement `tui.Backend`. CRUD handlers execute asynchronously via `tea.Cmd` and contain zero `if isDemo()` branches. Every async result message carries a `sessionGen uint64` counter so stale responses from a prior connection or logout are safely discarded.

## Overlay Lifecycle & Dirty-Form Safety

`overlay.go` coordinates mutually exclusive modals via `overlayKind`. Before invoking any completion callback (`onConfirm`, `onFormSubmit`, `onMultiSubmit`), `App` captures and clears the callback/ID fields so chained modals (such as multi-step wizards) preserve follow-up callbacks. When dismissing a modified form, `form.DirtyCancelMsg` opens a discard confirmation over the form without destroying user edits if the user selects **Keep editing**.

## Security & Privacy

- No passwords persisted to disk or accepted via `--password`.
- No credentials, session cookies, CSRF tokens, or JWTs written to logs (even at `debug` level).
- Session persistence defaults to the OS keyring with a 2-second timeout. Headless Linux/SSH users are prompted once (remembered even if declined) for opt-in `0600` file storage under `os.UserCacheDir()/authelia-tui/`.
