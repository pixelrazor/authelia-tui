package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAutheliaConfigPath(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "configuration.yml")
	if err := os.WriteFile(ymlPath, []byte("theme: dark\n"), 0o600); err != nil {
		t.Fatalf("write configuration.yml: %v", err)
	}
	if got := resolveAutheliaConfigPath(dir); got != ymlPath {
		t.Fatalf("resolveAutheliaConfigPath(%q) = %q, want %q", dir, got, ymlPath)
	}

	yamlDir := t.TempDir()
	yamlPath := filepath.Join(yamlDir, "configuration.yaml")
	if err := os.WriteFile(yamlPath, []byte("theme: light\n"), 0o600); err != nil {
		t.Fatalf("write configuration.yaml: %v", err)
	}
	if got := resolveAutheliaConfigPath(yamlDir); got != yamlPath {
		t.Fatalf("resolveAutheliaConfigPath(%q) = %q, want %q", yamlDir, got, yamlPath)
	}

	emptyDir := t.TempDir()
	if got := resolveAutheliaConfigPath(emptyDir); got != emptyDir {
		t.Fatalf("resolveAutheliaConfigPath(%q) = %q, want %q", emptyDir, got, emptyDir)
	}
	if got := resolveAutheliaConfigPath(ymlPath); got != ymlPath {
		t.Fatalf("resolveAutheliaConfigPath(%q) = %q, want %q", ymlPath, got, ymlPath)
	}
}

func TestResolveCLIPaths(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "configuration.yml")
	if err := os.WriteFile(ymlPath, []byte("theme: dark\n"), 0o600); err != nil {
		t.Fatalf("write configuration.yml: %v", err)
	}

	tuiPath, authPath := resolveCLIPaths(" /tmp/tui.json ", dir, "/ignored/old.yml")
	if tuiPath != "/tmp/tui.json" {
		t.Fatalf("tuiPath = %q, want /tmp/tui.json", tuiPath)
	}
	if authPath != ymlPath {
		t.Fatalf("authPath = %q, want %q", authPath, ymlPath)
	}

	tuiPath, authPath = resolveCLIPaths("", "", ymlPath)
	if tuiPath != "" || authPath != ymlPath {
		t.Fatalf("alias fallback got (%q, %q), want (%q, %q)", tuiPath, authPath, "", ymlPath)
	}
}
