package tui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/confirm"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
)

func execBatchProfileSaved(cmd tea.Cmd) []profileSavedMsg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if ps, ok := msg.(profileSavedMsg); ok {
		return []profileSavedMsg{ps}
	}
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return nil
	}
	var out []profileSavedMsg
	for _, sub := range batch {
		if sub == nil {
			continue
		}
		if ps, ok := sub().(profileSavedMsg); ok {
			out = append(out, ps)
		}
	}
	return out
}

func TestProfileSaveSwitchAndDelete(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	onDisk := config.Default()
	onDisk.Theme = "nord"
	onDisk.URL = "https://initial.example.com"
	if err := config.Save(cfgPath, onDisk); err != nil {
		t.Fatalf("config.Save: %v", err)
	}

	// Simulate transient CLI theme override that must not overwrite disk on save/switch/delete.
	inMem := onDisk
	inMem.Theme = "dracula"

	app := New(Options{
		Config:     inMem,
		ConfigPath: cfgPath,
		Demo:       true,
		NoProbe:    true,
	})
	next, _ := app.Update(app.loadSnapshotCmd()())
	app = next.(App)

	// 1. Save a YAML-backed profile via Command Palette form (no password field).
	_ = app.executeCommand("profile.save")
	if app.activeOverlay != overlayForm || app.onFormID != "profile.save" {
		t.Fatalf("expected profile.save form, got overlay=%v id=%q", app.activeOverlay, app.onFormID)
	}
	next, cmd := app.Update(form.SubmitMsg{
		ID: "profile.save",
		Values: map[string]string{
			"name":        "homelab",
			"url":         "https://auth.homelab.local",
			"admin_url":   "https://admin.homelab.local",
			"config_path": "/srv/authelia/configuration.yml",
			"username":    "alice",
		},
	})
	app = next.(App)
	for _, ps := range execBatchProfileSaved(cmd) {
		if ps.Err != nil {
			t.Fatalf("save profile failed: %v", ps.Err)
		}
	}

	// 2. Save a portal-only profile.
	_ = app.executeCommand("profile.save")
	next, cmd = app.Update(form.SubmitMsg{
		ID: "profile.save",
		Values: map[string]string{
			"name":     "portal",
			"url":      "https://auth.example.com",
			"username": "bob",
		},
	})
	app = next.(App)
	for _, ps := range execBatchProfileSaved(cmd) {
		if ps.Err != nil {
			t.Fatalf("save portal profile failed: %v", ps.Err)
		}
	}

	// Verify on-disk theme was not clobbered by transient "dracula" override.
	loaded, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if loaded.Theme != "nord" {
		t.Fatalf("transient theme leaked to disk: got %q, want nord", loaded.Theme)
	}
	if loaded.Profiles["homelab"].AdminURL != "https://admin.homelab.local" {
		t.Fatalf("unexpected homelab profile: %+v", loaded.Profiles["homelab"])
	}

	// 3. Switch to YAML-backed profile: increments sessionGen, retargets LiveBackend, stays in workspace.
	genBefore := app.sessionGen
	cmd = app.executeCommand("profile:homelab")
	for _, ps := range execBatchProfileSaved(cmd) {
		if ps.Err != nil {
			t.Fatalf("switch homelab failed: %v", ps.Err)
		}
	}
	if app.sessionGen != genBefore+1 {
		t.Fatalf("sessionGen = %d, want %d", app.sessionGen, genBefore+1)
	}
	if _, ok := app.backend.(*LiveBackend); !ok {
		t.Fatalf("expected LiveBackend after switching to YAML profile, got %T", app.backend)
	}
	if app.mode != modeWorkspace || app.opts.Demo {
		t.Fatalf("expected live workspace mode, got mode=%v demo=%v", app.mode, app.opts.Demo)
	}
	loaded, _ = config.Load(cfgPath)
	if loaded.ActiveProfile != "homelab" {
		t.Fatalf("ActiveProfile = %q, want homelab", loaded.ActiveProfile)
	}

	// 4. Switch to portal-only profile: increments sessionGen and returns to login view.
	genBefore = app.sessionGen
	cmd = app.executeCommand("profile:portal")
	for _, ps := range execBatchProfileSaved(cmd) {
		if ps.Err != nil {
			t.Fatalf("switch portal failed: %v", ps.Err)
		}
	}
	if app.sessionGen != genBefore+1 {
		t.Fatalf("sessionGen = %d, want %d", app.sessionGen, genBefore+1)
	}
	if app.mode != modeLogin {
		t.Fatalf("expected modeLogin for portal-only profile, got %v", app.mode)
	}

	// 5. Delete active profile ("portal") via confirm flow.
	app.mode = modeWorkspace
	_ = app.executeCommand("profile.delete")
	if app.activeOverlay != overlayConfirm || app.onConfirmID != "profile.delete" {
		t.Fatalf("expected profile.delete confirm, got overlay=%v id=%q", app.activeOverlay, app.onConfirmID)
	}
	next, cmd = app.Update(confirm.ResultMsg{ID: "profile.delete", Confirmed: true})
	app = next.(App)
	for _, ps := range execBatchProfileSaved(cmd) {
		if ps.Err != nil {
			t.Fatalf("delete profile failed: %v", ps.Err)
		}
	}
	if app.opts.Config.ActiveProfile != "" {
		t.Fatalf("expected ActiveProfile cleared in memory, got %q", app.opts.Config.ActiveProfile)
	}
	loaded, _ = config.Load(cfgPath)
	if _, exists := loaded.Profiles["portal"]; exists {
		t.Fatalf("expected portal profile deleted on disk")
	}
	if loaded.ActiveProfile != "" || loaded.Theme != "nord" {
		t.Fatalf("unexpected post-delete config: active=%q theme=%q", loaded.ActiveProfile, loaded.Theme)
	}
}
