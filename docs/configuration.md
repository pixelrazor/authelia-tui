# Configuration

`authelia-tui` stores preferences in `os.UserConfigDir()/authelia-tui/config.json` (with `0700` directory and `0600` file permissions). All writes use atomic temp-file + `os.Rename`, and updates like saving a theme or active profile are field-scoped so transient CLI flags are never persisted.

Use `--config <path>` (or `--config-file <path>`) to point at Authelia's `configuration.yml` (or a directory containing it), and `--tui-config <path>` to override `authelia-tui`'s own JSON settings file.

## Example `config.json`

```json
{
  "url": "https://auth.example.com",
  "admin_url": "https://auth-admin.example.com",
  "config_path": "/etc/authelia/configuration.yml",
  "users_file": "/etc/authelia/users_database.yml",
  "authelia_bin": "authelia",
  "username": "alice",
  "theme": "auto",
  "token_storage": "keyring",
  "mouse": true,
  "active_profile": "prod",
  "profiles": {
    "prod": {
      "url": "https://auth.example.com",
      "admin_url": "https://auth-admin.example.com",
      "username": "alice"
    },
    "lab": {
      "config_path": "/srv/homelab/authelia/configuration.yml",
      "users_file": "/srv/homelab/authelia/users_database.yml"
    }
  }
}
```

## Environment Variables

| Variable | Description |
| --- | --- |
| `AUTHELIA_TUI_PROFILE` | Select active named profile |
| `AUTHELIA_TUI_URL` | Authelia portal URL |
| `AUTHELIA_TUI_ADMIN_URL` | Optional segregated admin listener URL (`v4.40+`) |
| `AUTHELIA_TUI_CONFIG_PATH` | Path to `configuration.yml` |
| `AUTHELIA_TUI_USERS_FILE` | Path to `users_database.yml` |
| `AUTHELIA_TUI_BIN` | Path to `authelia` CLI binary |
| `AUTHELIA_TUI_USERNAME` | Default username |
| `AUTHELIA_TUI_THEME` | Theme preset name or `auto` |
| `AUTHELIA_TUI_CUSTOM_THEME` | Path to custom JSON theme file |
| `AUTHELIA_TUI_TOKEN_STORAGE` | `keyring`, `file`, or `none` |
| `AUTHELIA_TUI_MOUSE` | `true` or `false` |
| `AUTHELIA_TUI_LOG` | Optional file path for TUI logs (`0600`) |
| `AUTHELIA_TUI_LOG_LEVEL` | `debug`, `info`, `warn`, or `error` |

## Token Storage

- **Default (`keyring`):** Opaque Authelia session cookies and CSRF tokens are stored in the OS keyring (`zalando/go-keyring`) with a 2-second timeout so headless Linux/SSH environments never hang.
- **Opt-in file (`file`):** Stored separately from `config.json` at `os.UserCacheDir()/authelia-tui/sessions.json` (`0700` dir / `0600` file, atomic write) so dotfiles remain safe to sync. When the OS keyring is unavailable, `authelia-tui` prompts **once** (remembering your choice even if declined).
- **Memory-only (`none`):** Sessions live only in memory for the current process.
- **Passwords are never stored** under any policy, and there is intentionally **no `--password` CLI flag**.
- **Session lifecycle:** Successful live login or 2FA completion saves the opaque session cookie and CSRF token (plus `Remember session` preference) via the active store; signing out clears the server session and local store entry.

## Managing Profiles

From the Command Palette (`ctrl+p` or `:`), you can:

- **Save Server Profile...** — create or update a named profile (`url`, optional `admin_url`, `config_path`, `users_file`, `username` — never passwords) via atomic field-scoped writes.
- **Switch Profile: `<name>`** — persist `active_profile`, increment `sessionGen` to discard stale in-flight responses, and retarget to the selected server or local YAML files.
- **Delete Server Profile...** — remove a saved profile from `config.json` (clearing `active_profile` if deleted) without touching saved session cookies or transient CLI overrides.
