package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinsAndAutoResolution(t *testing.T) {
	reg := NewRegistry()
	list := reg.List()
	if len(list) != 6 {
		t.Fatalf("len(List()) = %d, want 6", len(list))
	}
	if dark := reg.Resolve("auto", true); dark.Name != DefaultDarkTheme {
		t.Fatalf("Resolve(auto, true) = %q, want %q", dark.Name, DefaultDarkTheme)
	}
	if light := reg.Resolve("auto", false); light.Name != DefaultLightTheme {
		t.Fatalf("Resolve(auto, false) = %q, want %q", light.Name, DefaultLightTheme)
	}
	if next := reg.Next(list[0].Name); next.Name != list[1].Name {
		t.Fatalf("Next(%q) = %q, want %q", list[0].Name, next.Name, list[1].Name)
	}
	if wrapped := reg.Next(list[len(list)-1].Name); wrapped.Name != list[0].Name {
		t.Fatalf("Next(last) = %q, want wrap to %q", wrapped.Name, list[0].Name)
	}
	for _, th := range list {
		_ = BuildStyles(th)
	}
}

func TestMergeDefaultsAndLoadJSONFile(t *testing.T) {
	base := BuiltinThemes()[0].Palette
	partial := Palette{Accent: "#123456"}
	merged := partial.MergeDefaults(base)
	if merged.Accent != "#123456" || merged.Background != base.Background {
		t.Fatalf("unexpected MergeDefaults result: %+v", merged)
	}

	path := filepath.Join(t.TempDir(), "custom.json")
	content := `{"name":"ocean","display_name":"Ocean","appearance":"light","palette":{"accent":"#0066cc"}}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	loaded, err := LoadJSONFile(path)
	if err != nil {
		t.Fatalf("LoadJSONFile failed: %v", err)
	}
	if loaded.Name != "ocean" || loaded.Appearance != AppearanceLight || loaded.Palette.Accent != "#0066cc" {
		t.Fatalf("unexpected loaded theme: %+v", loaded)
	}
	if loaded.Palette.Background != BuiltinThemes()[1].Palette.Background {
		t.Fatalf("expected light default background fallback, got %q", loaded.Palette.Background)
	}
}
