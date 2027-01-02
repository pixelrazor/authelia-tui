// Package config manages persistent JSON settings, environment variable
// overrides, multi-server profiles, and atomic field-scoped updates for
// authelia-tui.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	// DefaultTheme selects automatic light/dark palette detection.
	DefaultTheme = "auto"
	// DefaultTokenStorage stores session cookies in the OS keyring by default.
	DefaultTokenStorage = "keyring"

	appDirName = "authelia-tui"
)

// Profile holds connection details for a named Authelia deployment or local
// configuration directory.
type Profile struct {
	URL         string `json:"url,omitempty"`
	AdminURL    string `json:"admin_url,omitempty"`
	ConfigPath  string `json:"config_path,omitempty"`
	UsersFile   string `json:"users_file,omitempty"`
	AutheliaBin string `json:"authelia_bin,omitempty"`
	Username    string `json:"username,omitempty"`
}

// Config represents persisted user preferences and connection settings.
// Passwords and session secrets are never stored in [Config].
type Config struct {
	URL             string             `json:"url,omitempty"`
	AdminURL        string             `json:"admin_url,omitempty"`
	ConfigPath      string             `json:"config_path,omitempty"`
	UsersFile       string             `json:"users_file,omitempty"`
	AutheliaBin     string             `json:"authelia_bin,omitempty"`
	Username        string             `json:"username,omitempty"`
	Theme           string             `json:"theme,omitempty"`
	CustomThemePath string             `json:"custom_theme_path,omitempty"`
	TokenStorage    string             `json:"token_storage,omitempty"`
	KeyringPrompted bool               `json:"keyring_prompted,omitempty"`
	Mouse           *bool              `json:"mouse,omitempty"`
	ActiveProfile   string             `json:"active_profile,omitempty"`
	Profiles        map[string]Profile `json:"profiles,omitempty"`
}

// Default returns a [Config] populated with safe defaults.
func Default() Config {
	mouse := true
	return Config{
		Theme:        DefaultTheme,
		TokenStorage: DefaultTokenStorage,
		Mouse:        &mouse,
	}
}

// DefaultPath returns the OS-appropriate config file path for authelia-tui.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user config dir: %w", err)
	}
	return filepath.Join(dir, appDirName, "config.json"), nil
}

// DefaultCacheDir returns the OS-appropriate cache directory used for opt-in
// session persistence separate from dotfiles.
func DefaultCacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate user cache dir: %w", err)
	}
	return filepath.Join(dir, appDirName), nil
}

// MouseEnabled reports whether mouse support is enabled (defaults to true).
func (c Config) MouseEnabled() bool {
	if c.Mouse == nil {
		return true
	}
	return *c.Mouse
}

// SetMouse updates the mouse preference flag.
func (c *Config) SetMouse(enabled bool) {
	v := enabled
	c.Mouse = &v
}

// ProfileNames returns sorted names of configured [Profile] entries.
func (c Config) ProfileNames() []string {
	if len(c.Profiles) == 0 {
		return nil
	}
	names := slices.Collect(maps.Keys(c.Profiles))
	slices.Sort(names)
	return names
}

// SelectProfile activates the named [Profile] and copies its connection fields
// onto the top-level [Config].
func (c *Config) SelectProfile(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name must not be empty")
	}
	prof, ok := c.Profiles[name]
	if !ok {
		return fmt.Errorf("unknown profile %q", name)
	}
	c.ActiveProfile = name
	c.URL = prof.URL
	c.AdminURL = prof.AdminURL
	c.ConfigPath = prof.ConfigPath
	c.UsersFile = prof.UsersFile
	c.AutheliaBin = prof.AutheliaBin
	c.Username = prof.Username
	return nil
}

// Load reads JSON configuration from path, returning [Default] when the file
// does not exist.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	// #nosec G304 -- config path comes from default user dir or explicit flag.
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".yml" || ext == ".yaml" {
			return Config{}, fmt.Errorf("parse config %q: %w (looks like a YAML file; pass Authelia's configuration.yml with --config and authelia-tui's JSON settings with --tui-config)", path, err)
		}
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	if cfg.Theme == "" {
		cfg.Theme = DefaultTheme
	}
	if cfg.TokenStorage == "" {
		cfg.TokenStorage = DefaultTokenStorage
	}
	if cfg.Mouse == nil {
		cfg.SetMouse(true)
	}
	if cfg.ActiveProfile != "" && cfg.Profiles != nil {
		if prof, ok := cfg.Profiles[cfg.ActiveProfile]; ok {
			applyProfileIfEmpty(&cfg, prof)
		}
	}
	return cfg, nil
}

func applyProfileIfEmpty(cfg *Config, prof Profile) {
	if cfg.URL == "" {
		cfg.URL = prof.URL
	}
	if cfg.AdminURL == "" {
		cfg.AdminURL = prof.AdminURL
	}
	if cfg.ConfigPath == "" {
		cfg.ConfigPath = prof.ConfigPath
	}
	if cfg.UsersFile == "" {
		cfg.UsersFile = prof.UsersFile
	}
	if cfg.AutheliaBin == "" {
		cfg.AutheliaBin = prof.AutheliaBin
	}
	if cfg.Username == "" {
		cfg.Username = prof.Username
	}
}

// ApplyEnv overlays AUTHELIA_TUI_* environment variables onto c.
// Profile selection runs before individual field overrides so explicit env vars
// always win.
func (c *Config) ApplyEnv() error {
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_PROFILE")); v != "" {
		if err := c.SelectProfile(v); err != nil {
			return err
		}
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_URL")); v != "" {
		c.URL = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_ADMIN_URL")); v != "" {
		c.AdminURL = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_CONFIG_PATH")); v != "" {
		c.ConfigPath = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_USERS_FILE")); v != "" {
		c.UsersFile = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_BIN")); v != "" {
		c.AutheliaBin = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_USERNAME")); v != "" {
		c.Username = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_THEME")); v != "" {
		c.Theme = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_CUSTOM_THEME")); v != "" {
		c.CustomThemePath = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_TOKEN_STORAGE")); v != "" {
		c.TokenStorage = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("AUTHELIA_TUI_MOUSE")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("parse AUTHELIA_TUI_MOUSE %q: %w", v, err)
		}
		c.SetMouse(b)
	}
	return nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".authelia-tui-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config file in %q: %w", dir, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp config %q: %w", tmpPath, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp config %q: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp config %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace config %q: %w", path, err)
	}
	cleanup = false
	return nil
}

// Save writes cfg atomically as indented JSON to path with 0700 parent
// directory and 0600 file permissions.
func Save(path string, cfg Config) error {
	if path == "" {
		return errors.New("config path must not be empty")
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data, 0o600)
}

// Update reloads path when present so transient CLI/env overrides in fallback
// are never persisted, applies mutate, and atomically writes the result back.
func Update(path string, fallback Config, mutate func(*Config) error) error {
	if path == "" {
		return errors.New("config path must not be empty")
	}
	toSave := fallback
	if _, err := os.Stat(path); err == nil {
		if onDisk, loadErr := Load(path); loadErr == nil {
			toSave = onDisk
		}
	}
	if err := mutate(&toSave); err != nil {
		return err
	}
	return Save(path, toSave)
}

// SaveTheme persists themeName via [Update] without clobbering transient flags.
func SaveTheme(path string, fallback Config, themeName string) error {
	return Update(path, fallback, func(cfg *Config) error {
		cfg.Theme = themeName
		return nil
	})
}

// SaveConnection persists connection fields via [Update], keeping the active
// [Profile] synchronized when one is selected.
func SaveConnection(path string, fallback Config, url, adminURL, username string) error {
	return Update(path, fallback, func(cfg *Config) error {
		cfg.URL = url
		cfg.AdminURL = adminURL
		cfg.Username = username
		if cfg.ActiveProfile != "" && cfg.Profiles != nil {
			if existing, ok := cfg.Profiles[cfg.ActiveProfile]; ok {
				existing.URL = url
				existing.AdminURL = adminURL
				existing.Username = username
				cfg.Profiles[cfg.ActiveProfile] = existing
			}
		}
		return nil
	})
}

// SaveActiveProfile persists name as the active [Profile] via [Update].
func SaveActiveProfile(path string, fallback Config, name string) error {
	return Update(path, fallback, func(cfg *Config) error {
		return cfg.SelectProfile(name)
	})
}

// SaveTokenStorage persists tokenStorage and keyringPrompted via [Update].
func SaveTokenStorage(path string, fallback Config, tokenStorage string, keyringPrompted bool) error {
	return Update(path, fallback, func(cfg *Config) error {
		cfg.TokenStorage = tokenStorage
		cfg.KeyringPrompted = keyringPrompted
		return nil
	})
}

// SaveProfile adds or updates a named [Profile] via [Update] without
// persisting transient CLI or environment overrides.
func SaveProfile(path string, fallback Config, name string, prof Profile) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name must not be empty")
	}
	return Update(path, fallback, func(cfg *Config) error {
		if cfg.Profiles == nil {
			cfg.Profiles = make(map[string]Profile)
		}
		cfg.Profiles[name] = prof
		return nil
	})
}

// DeleteProfile removes a named [Profile] via [Update], clearing
// [Config.ActiveProfile] if it references the deleted profile.
func DeleteProfile(path string, fallback Config, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name must not be empty")
	}
	return Update(path, fallback, func(cfg *Config) error {
		if cfg.Profiles == nil {
			return fmt.Errorf("unknown profile %q", name)
		}
		if _, ok := cfg.Profiles[name]; !ok {
			return fmt.Errorf("unknown profile %q", name)
		}
		delete(cfg.Profiles, name)
		if cfg.ActiveProfile == name {
			cfg.ActiveProfile = ""
		}
		return nil
	})
}
