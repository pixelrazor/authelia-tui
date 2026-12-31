# Roadmap & Authelia Web UI Parity

The goal of `authelia-tui` is **full parity with both the current Authelia Web UI and Authelia's official Admin & User Dashboard Roadmaps** — plus fast keyboard- and mouse-driven workflows and effortless theming.

Changes are delivered in small, focused PRs so every step stays easy to review.

## Phased PR Roadmap

- [x] **PR #1 — Foundation, Docs, CI & Full `--demo` Workspace**
  - Go 1.26 module with Bubble Tea v2, Bubbles v2, Lip Gloss v2, Charm Log v2, `go-keyring`, and `go.yaml.in/yaml/v4`
  - `internal/config` (atomic `0600` JSON, field-scoped updates, multi-profile + segregated `admin_url`, `AUTHELIA_TUI_*` overrides)
  - `internal/logging` (CLI stderr + `0600` file sink + `RingBuffer`)
  - `internal/session` (OS keyring with 2s timeout, opt-in `0600` cache file, memory-only)
  - `internal/authelia` (typed domain structs, validators, deterministic policy evaluator, read-only YAML loader, hardened HTTP client)
  - `internal/auth` (shared connect helpers, keyring probe, error formatting)
  - `internal/theme` (16 semantic tokens, 6 presets, `auto` light/dark, custom JSON loader, Lip Gloss v2 styles)
  - `internal/tui` (`app.go`, uniform `Backend` + mutex-guarded `DemoBackend` + `LiveBackend`, `actionSpec` registry, `overlay.go` with dirty-form discard guard, `layout/` hit-zones, all 9 reusable kb+mouse components, `directory` + `login` + 6 domain adapters, zero-PTY tests)
  - Full documentation suite, SVG logo, `.goreleaser.yaml`, GitHub Actions (`ci.yml`, `release.yml`, `demo-gif.yml`), and `docs/demo.tape`
- [x] **PR #2 — Users & Groups CRUD (`users_database.yml` + Admin API + Password Hashing)**
  - Atomic YAML write-back for `users_database.yml`, Argon2id/bcrypt password hashing (never storing/logging plaintext passwords), password reset trigger, force sign-out user sessions, bidirectional group sync
- [x] **PR #3 — Access Control Rules CRUD & Policy Checker**
  - Ordered rule create/edit/delete/reorder with atomic `configuration.yml` write-back, subject/method pickers, and `authelia access-control check-policy` CLI integration
- [x] **PR #4 — OIDC Clients CRUD & Secret Generator**
  - Client create/edit/delete, scopes/grants/redirect URIs, PKCE & consent policy controls, and one-time hashed client secret generation
- [x] **PR #5 — Live Portal Connection, Auth/2FA, Elevation & Health Probes**
  - Live HTTP login + CSRF/cookie session persistence, 2FA (TOTP / Recovery Code / Duo), forced password change, two-step email password reset, user & admin elevation modals, segregated `admin_url` support, `/api/health` + `/api/health/verbose`
- [x] **PR #6 — Self-Service User Dashboard & Security / MFA / Sessions / Bans**
  - Non-admin 3-tab Self-Service mode (`Account`, `2FA & Devices`, `Sessions`), password change, TOTP enroll/delete, WebAuthn list/rename/revoke, Recovery Codes regenerate with one-time display, Duo device selection, External Identity links, regulation bans & `authelia storage` CLI adapter
- [x] **PR #7 — Power-User Polish & Automated Demo GIF Verification**
  - Multi-profile save/switch/delete UX via Command Palette (atomic field-scoped updates, `sessionGen` retargeting), polished `docs/demo.tape` storyboard, and synced docs

## Authelia Web UI & Official Roadmap Parity Tracker

### Admin Dashboard & CLI Roadmap
| Feature | Demo Mode | Live Mode |
| --- | :---: | :---: |
| Segregated admin listener (`admin_url` / separate port or host) | ✅ | ✅ |
| Users CRUD + disable/enable + user-field metadata | ✅ | ✅ |
| Groups CRUD + bidirectional membership sync | ✅ | ✅ |
| Set user password / send password reset / force logout | ✅ | ✅ |
| Access Control Rules CRUD + reorder + Check Policy | ✅ | ✅ |
| OIDC 1.0 Clients CRUD + PKCE / consent / secret hashing | ✅ | ✅ |
| All-user Session Management (list & revoke) | ✅ | ✅ |
| Regulation Bans (user & IP list/add/revoke) | ✅ | ✅ |
| Config validation, health/provider probes & schema info | ✅ | ✅ |
| Admin Elevated Session gate (OTP/2FA/reauth) | ✅ | ✅ |

### User Dashboard / Self-Service Roadmap & Web Portal
| Feature | Demo Mode | Live Mode |
| --- | :---: | :---: |
| First-factor login + 2FA (TOTP, Recovery Code, Duo) | ✅ | ✅ |
| Two-step email password reset & forced password change | ✅ | ✅ (reset) |
| Self-service Account (preferred 2FA, language/locale override, password, Duo device) | ✅ | ✅ |
| TOTP view / register / delete | ✅ | ✅ |
| WebAuthn / Passkeys list / inspect / rename / revoke | ✅ | ✅ |
| Recovery Codes status / low warning / regenerate | ✅ | ✅ |
| External Identity Links view / unlink | ✅ | ✅ |
| Self-service active Sessions list & sign out | ✅ | ✅ |
