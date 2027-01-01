package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDefaultsAndMissingLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file failed: %v", err)
	}
	if cfg.Theme != DefaultTheme {
		t.Fatalf("Theme = %q, want %q", cfg.Theme, DefaultTheme)
	}
	if cfg.TokenStorage != DefaultTokenStorage {
		t.Fatalf("TokenStorage = %q, want %q", cfg.TokenStorage, DefaultTokenStorage)
	}
	if !cfg.MouseEnabled() {
		t.Fatalf("MouseEnabled = false, want true")
	}
}

func TestSaveLoadAndPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested")
	path := filepath.Join(dir, "config.json")
	cfg := Default()
	cfg.URL = "https://auth.example.com"
	cfg.AdminURL = "https://auth-admin.example.com"
	cfg.Username = "alice"
	cfg.Theme = "nord"
	cfg.SetMouse(false)

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("file mode = %o, want 600", got)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.URL != cfg.URL || loaded.AdminURL != cfg.AdminURL || loaded.Username != cfg.Username {
		t.Fatalf("loaded connection mismatch: %+v", loaded)
	}
	if loaded.Theme != "nord" || loaded.MouseEnabled() {
		t.Fatalf("loaded prefs mismatch: theme=%q mouse=%v", loaded.Theme, loaded.MouseEnabled())
	}
}

func TestFieldScopedUpdatePreservesOnDiskValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	onDisk := Default()
	onDisk.URL = "https://prod.example.com"
	onDisk.Theme = "dracula"
	onDisk.Profiles = map[string]Profile{
		"prod": {URL: "https://prod.example.com", Username: "admin"},
		"dev":  {URL: "https://dev.example.com", Username: "tester"},
	}
	onDisk.ActiveProfile = "prod"
	if err := Save(path, onDisk); err != nil {
		t.Fatalf("Save onDisk failed: %v", err)
	}

	// Simulate transient CLI flags in fallback that must not overwrite disk.
	transient := onDisk
	transient.URL = "https://override.local"
	transient.SetMouse(false)

	if err := SaveTheme(path, transient, "tokyo-night"); err != nil {
		t.Fatalf("SaveTheme failed: %v", err)
	}
	if err := SaveTokenStorage(path, transient, "file", true); err != nil {
		t.Fatalf("SaveTokenStorage failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.Theme != "tokyo-night" {
		t.Fatalf("Theme = %q, want tokyo-night", got.Theme)
	}
	if got.TokenStorage != "file" || !got.KeyringPrompted {
		t.Fatalf("TokenStorage = %q, KeyringPrompted = %v", got.TokenStorage, got.KeyringPrompted)
	}
	if got.URL != "https://prod.example.com" {
		t.Fatalf("URL was clobbered by transient flag: %q", got.URL)
	}
	if !got.MouseEnabled() {
		t.Fatalf("MouseEnabled was clobbered by transient flag")
	}
}

func TestProfilesAndEnvOverrides(t *testing.T) {
	cfg := Default()
	cfg.Profiles = map[string]Profile{
		"zeta":  {URL: "https://zeta.example.com", Username: "z"},
		"alpha": {URL: "https://alpha.example.com", AdminURL: "https://alpha-admin.example.com", Username: "a"},
	}
	names := cfg.ProfileNames()
	if !slices.Equal(names, []string{"alpha", "zeta"}) {
		t.Fatalf("ProfileNames = %v, want [alpha zeta]", names)
	}

	t.Setenv("AUTHELIA_TUI_PROFILE", "alpha")
	t.Setenv("AUTHELIA_TUI_URL", "https://override.example.com")
	t.Setenv("AUTHELIA_TUI_THEME", "gruvbox-dark")
	t.Setenv("AUTHELIA_TUI_MOUSE", "false")
	t.Setenv("AUTHELIA_TUI_TOKEN_STORAGE", "FILE")

	if err := cfg.ApplyEnv(); err != nil {
		t.Fatalf("ApplyEnv failed: %v", err)
	}
	if cfg.ActiveProfile != "alpha" {
		t.Fatalf("ActiveProfile = %q, want alpha", cfg.ActiveProfile)
	}
	if cfg.URL != "https://override.example.com" {
		t.Fatalf("URL = %q, want env override", cfg.URL)
	}
	if cfg.AdminURL != "https://alpha-admin.example.com" {
		t.Fatalf("AdminURL = %q, want profile AdminURL", cfg.AdminURL)
	}
	if cfg.Theme != "gruvbox-dark" || cfg.MouseEnabled() || cfg.TokenStorage != "file" {
		t.Fatalf("unexpected env values: theme=%q mouse=%v storage=%q", cfg.Theme, cfg.MouseEnabled(), cfg.TokenStorage)
	}
}

func TestSaveConnectionAndActiveProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.Profiles = map[string]Profile{
		"home": {URL: "https://home.local", Username: "alice"},
		"lab":  {URL: "https://lab.local", Username: "bob"},
	}
	cfg.ActiveProfile = "home"
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if err := SaveActiveProfile(path, cfg, "lab"); err != nil {
		t.Fatalf("SaveActiveProfile failed: %v", err)
	}
	if err := SaveConnection(path, cfg, "https://lab2.local", "https://lab2-admin.local", "carol"); err != nil {
		t.Fatalf("SaveConnection failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.ActiveProfile != "lab" || got.URL != "https://lab2.local" || got.Username != "carol" {
		t.Fatalf("unexpected config: %+v", got)
	}
	if got.Profiles["lab"].AdminURL != "https://lab2-admin.local" {
		t.Fatalf("active profile was not synced: %+v", got.Profiles["lab"])
	}
}

func TestInvalidEnvAndProfile(t *testing.T) {
	cfg := Default()
	t.Setenv("AUTHELIA_TUI_MOUSE", "notabool")
	if err := cfg.ApplyEnv(); err == nil {
		t.Fatalf("expected error for invalid AUTHELIA_TUI_MOUSE")
	}
	if err := cfg.SelectProfile("missing"); err == nil {
		t.Fatalf("expected error for missing profile")
	}
	if err := Save("", cfg); err == nil {
		t.Fatalf("expected error for empty Save path")
	}
}
