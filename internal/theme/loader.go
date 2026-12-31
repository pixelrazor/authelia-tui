package theme

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Registry holds built-in and optionally loaded custom [Theme] definitions.
type Registry struct {
	themes []Theme
	byName map[string]int
}

// NewRegistry returns a [Registry] seeded with [BuiltinThemes].
func NewRegistry() *Registry {
	r := &Registry{
		byName: make(map[string]int),
	}
	for _, th := range BuiltinThemes() {
		r.Register(th)
	}
	return r
}

// Register adds or replaces a [Theme] in r.
func (r *Registry) Register(th Theme) {
	key := strings.ToLower(strings.TrimSpace(th.Name))
	if key == "" {
		return
	}
	th.Name = key
	if th.DisplayName == "" {
		th.DisplayName = th.Name
	}
	if th.Appearance != AppearanceLight {
		th.Appearance = AppearanceDark
	}
	if idx, ok := r.byName[key]; ok {
		r.themes[idx] = th
		return
	}
	r.byName[key] = len(r.themes)
	r.themes = append(r.themes, th)
}

// List returns a copy of all registered [Theme] entries.
func (r *Registry) List() []Theme {
	return slices.Clone(r.themes)
}

// Get looks up a [Theme] by name (case-insensitive).
func (r *Registry) Get(name string) (Theme, bool) {
	idx, ok := r.byName[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Theme{}, false
	}
	return r.themes[idx], true
}

// Resolve maps name (including "auto" or empty) to a concrete [Theme] using
// isDark to choose between [DefaultDarkTheme] and [DefaultLightTheme].
func (r *Registry) Resolve(name string, isDark bool) Theme {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || key == "auto" {
		if isDark {
			key = DefaultDarkTheme
		} else {
			key = DefaultLightTheme
		}
	}
	if th, ok := r.Get(key); ok {
		return th
	}
	if isDark {
		if th, ok := r.Get(DefaultDarkTheme); ok {
			return th
		}
	} else {
		if th, ok := r.Get(DefaultLightTheme); ok {
			return th
		}
	}
	return BuiltinThemes()[0]
}

// Next cycles to the theme immediately following current in registration order.
func (r *Registry) Next(current string) Theme {
	if len(r.themes) == 0 {
		return BuiltinThemes()[0]
	}
	idx, ok := r.byName[strings.ToLower(strings.TrimSpace(current))]
	if !ok {
		return r.themes[0]
	}
	return r.themes[(idx+1)%len(r.themes)]
}

// LoadJSONFile parses a custom [Theme] JSON file, fills omitted tokens via
// [Palette.MergeDefaults] using the base theme matching its appearance, and
// returns the completed [Theme].
func LoadJSONFile(path string) (Theme, error) {
	// #nosec G304 -- custom theme path is explicitly supplied by the user.
	data, err := os.ReadFile(path)
	if err != nil {
		return Theme{}, fmt.Errorf("read theme file %q: %w", path, err)
	}
	var th Theme
	if err := json.Unmarshal(data, &th); err != nil {
		return Theme{}, fmt.Errorf("parse theme file %q: %w", path, err)
	}
	th.Name = strings.ToLower(strings.TrimSpace(th.Name))
	if th.Name == "" {
		return Theme{}, fmt.Errorf("theme file %q missing required name field", path)
	}
	base := BuiltinThemes()[0].Palette
	if th.Appearance == AppearanceLight {
		base = BuiltinThemes()[1].Palette
	} else {
		th.Appearance = AppearanceDark
	}
	th.Palette = th.Palette.MergeDefaults(base)
	if th.DisplayName == "" {
		th.DisplayName = th.Name
	}
	return th, nil
}
