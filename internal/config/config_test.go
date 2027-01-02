package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestSaveAndDeleteProfilePreservesOnDiskValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	onDisk := Default()
	onDisk.Theme = "nord"
	onDisk.URL = "https://initial.example.com"
	if err := Save(path, onDisk); err != nil {
		t.Fatalf("Save onDisk failed: %v", err)
	}

	// Transient CLI override must not leak into config.json on SaveProfile or DeleteProfile.
	transient := onDisk
	transient.Theme = "dracula"

	prof := Profile{
		URL:      "https://staging.example.com",
		AdminURL: "https://staging-admin.example.com",
		Username: "ops",
	}
	if err := SaveProfile(path, transient, "  staging  ", prof); err != nil {
		t.Fatalf("SaveProfile failed: %v", err)
	}
	if err := SaveProfile(path, transient, " ", prof); err == nil {
		t.Fatalf("expected error for empty profile name")
	}
	if err := SaveActiveProfile(path, transient, "staging"); err != nil {
		t.Fatalf("SaveActiveProfile failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.Theme != "nord" {
		t.Fatalf("Theme clobbered by transient override: got %q, want nord", got.Theme)
	}
	if got.ActiveProfile != "staging" {
		t.Fatalf("ActiveProfile = %q, want staging", got.ActiveProfile)
	}
	if got.Profiles["staging"].AdminURL != "https://staging-admin.example.com" {
		t.Fatalf("saved profile mismatch: %+v", got.Profiles["staging"])
	}

	if err := DeleteProfile(path, transient, "missing"); err == nil {
		t.Fatalf("expected error deleting missing profile")
	}
	if err := DeleteProfile(path, transient, "staging"); err != nil {
		t.Fatalf("DeleteProfile failed: %v", err)
	}
	got, err = Load(path)
	if err != nil {
		t.Fatalf("Load after delete failed: %v", err)
	}
	if got.ActiveProfile != "" {
		t.Fatalf("ActiveProfile should be cleared after deleting active profile, got %q", got.ActiveProfile)
	}
	if _, exists := got.Profiles["staging"]; exists {
		t.Fatalf("staging profile should have been removed")
	}
	if got.Theme != "nord" {
		t.Fatalf("Theme clobbered on DeleteProfile: got %q, want nord", got.Theme)
	}
}

func TestLoadYAMLHint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configuration.yml")
	if err := os.WriteFile(path, []byte("theme: dark\n"), 0o600); err != nil {
		t.Fatalf("write yaml file: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatalf("expected error loading YAML file as JSON config")
	}
	msg := err.Error()
	for _, want := range []string{"looks like a YAML file", "--config", "--tui-config"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error %q missing hint %q", msg, want)
		}
	}
}
