<p align="center">
  <img src="docs/assets/logo.svg" alt="authelia-tui logo" width="600">
</p>

<p align="center">
  <a href="https://github.com/pixelrazor/authelia-tui/actions/workflows/ci.yml"><img src="https://github.com/pixelrazor/authelia-tui/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/pixelrazor/authelia-tui/releases/latest"><img src="https://img.shields.io/github/v/release/pixelrazor/authelia-tui" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8.svg" alt="Go 1.26+">
</p>

`authelia-tui` is a fast, friendly, keyboard- and mouse-fluent terminal UI for managing **Authelia** built with **Go 1.26+**, **Bubble Tea v2**, **Bubbles v2**, **Lip Gloss v2**, and **Charm Log v2**.

<p align="center">
  <img src="docs/assets/demo.gif" alt="authelia-tui demo" width="900">
</p>

## Highlights

- **Full Authelia Admin & Self-Service Roadmap Scope:** Covers Users, Groups, ordered Access Control Rules (+ interactive Policy Checker), OIDC Clients, Security/MFA/Sessions/Bans, Config/Health Validation, and Self-Service User Dashboard (`Account`, `2FA & Devices`, `Sessions`).
- **First-Class Keyboard & Mouse UX (`micro`-inspired):** Single-click tabs/rows/chips/buttons, 400ms double-click to edit, right-click floating context menu (with one-click outside re-targeting), scroll-under-cursor without focusing first, draggable split-pane divider, zero-jitter hover highlights, and dirty-form discard protection.
- **Zero-Setup `--demo` Mode:** Explore every workflow immediately against a realistic, thread-safe in-memory dataset (`DemoBackend`) implementing the exact same `Backend` interface as `LiveBackend`.
- **6 Themes + Auto Light/Dark:** Catppuccin Mocha (dark default), Catppuccin Latte (light default), Tokyo Night, Nord, Gruvbox Dark, Dracula, plus custom JSON themes and a live-preview Theme Picker (`T`).
- **Power-User Essentials:** Searchable Command Palette (`ctrl+p` / `:`), live inline filter (`/`), multi-server profiles (including segregated `admin_url`), toggleable debug log drawer (`~`), and sequence-guarded auto-dismissing toasts.
- **Security Hygiene:** Never stores passwords, never exposes `--password`, never logs credentials/cookies/CSRF tokens, and defaults session storage to the OS keyring with a short 2s timeout (with a one-time prompt offering private `0600` cache file fallback on headless Linux/SSH).

## Installation

Download a prebuilt binary or package from [GitHub Releases](https://github.com/pixelrazor/authelia-tui/releases/latest) (`linux`, `darwin`, and `windows` for `amd64` and `arm64`, plus `.deb`, `.rpm`, and `.apk` packages).

### Prebuilt archive (Linux / macOS / Windows)

```bash
# Download the latest Linux amd64 archive and checksums via GitHub CLI
gh release download --repo pixelrazor/authelia-tui \
  --pattern '*_linux_amd64.tar.gz' \
  --pattern 'checksums.txt'

# Verify SHA-256 checksum
sha256sum -c --ignore-missing checksums.txt

# Extract and install into PATH
tar -xzf authelia-tui_*_linux_amd64.tar.gz authelia-tui
sudo install -m 0755 authelia-tui /usr/local/bin/authelia-tui
```

For macOS or Windows, download the matching `darwin_<arch>.tar.gz` or `windows_<arch>.zip` asset from the releases page and place `authelia-tui` on your `PATH`.

### Linux packages (`.deb` / `.rpm` / `.apk`)

Each release also includes native packages that install to `/usr/bin/authelia-tui`:

```bash
# Debian / Ubuntu
sudo dpkg -i authelia-tui_*_linux_amd64.deb

# Fedora / RHEL
sudo rpm -i authelia-tui_*_linux_amd64.rpm

# Alpine
sudo apk add --allow-untrusted authelia-tui_*_linux_amd64.apk
```

## Quickstart

```bash
# Explore immediately with zero server setup
authelia-tui --demo

# Connect to a live server or inspect local YAML config
authelia-tui --url https://auth.example.com --username alice
authelia-tui --config-file /etc/authelia/configuration.yml --users-file /etc/authelia/users_database.yml
```

## Keybindings & Mouse Controls

| Action | Key / Mouse |
| --- | --- |
| Switch tabs | `1`–`6` or click tab |
| Navigate / select | `↑`/`↓`, `j`/`k`, click row, `400ms` double-click edit |
| Scroll detail / list | Wheel over either pane (no focus click needed), `J`/`K` |
| Resize split pane | Drag the vertical divider |
| Context menu | Right-click row or list pane |
| Filter current list | `/` (esc twice or enter to keep) |
| New / Edit / Delete | `n` / `e` / `d` |
| Groups / Members sync | `g` (on Users or Groups tab) |
| Check Access Policy | `c` |
| Validate Config / Health | `v` / `H` |
| Set Password / Reset (Users) | `p` / `R` |
| Change Password / Duo / Enroll TOTP / Sign Out All (Self-Service) | `p` / `D` / `n` / `X` |
| Elevate Session (OTP) | `E` |
| Save / Switch / Delete Profiles | Command Palette (`ctrl+p` / `:`) |
| Command Palette | `ctrl+p` or `:` |
| Theme Picker / Cycle | `T` / `t` (or click theme badge) |
| Debug Log Drawer | `~` |
| Full Help / Quit | `?` / `q` |

The interactive showcase storyboard lives in [`docs/demo.tape`](docs/demo.tape) and auto-renders via GitHub Actions on pushes to `main`.

## Documentation

- [Architecture Overview](docs/architecture.md)
- [Bubble Tea v2 & Elm Guide](docs/bubbletea-and-elm.md)
- [Configuration & Token Storage](docs/configuration.md)
- [Theming & Custom JSON Palettes](docs/theming.md)
- [Roadmap & Web UI Parity](docs/roadmap.md)
- [TUI Package Architecture](internal/tui/README.md)
- [Developer Conventions (`AGENTS.md`)](AGENTS.md)

## Development

```bash
bash scripts/setup-env.sh   # Install Go >= 1.26, golangci-lint v2, gopls, modules
make test-race              # go test -race ./...
make vet                    # go vet ./...
make lint                   # golangci-lint run ./...
make build                  # Build bin/authelia-tui
```

## License

MIT — see [LICENSE](LICENSE).
