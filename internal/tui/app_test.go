package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/logging"
	"github.com/pixelrazor/authelia-tui/internal/session"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/confirm"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/contextmenu"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/themepicker"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func findZone(zones *layout.Registry, target string) (int, int, bool) {
	for y := range 32 {
		for x := range 110 {
			if id, ok := zones.Hit(x, y); ok && id == target {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func TestAppKeyboardMouseDividerThemeAndKeyring(t *testing.T) {
	cfg := config.Default()
	cfg.Profiles = map[string]config.Profile{
		"homelab": {URL: "https://auth.home.local", Username: "alice"},
	}
	app := New(Options{
		Config:  cfg,
		Demo:    true,
		NoProbe: true,
	})

	// Initial window size & load snapshot.
	next, _ := app.Update(tea.WindowSizeMsg{Width: 110, Height: 32})
	app = next.(App)
	next, _ = app.Update(app.loadSnapshotCmd()())
	app = next.(App)

	view := app.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeAllMotion {
		t.Fatalf("expected AltScreen and MouseModeAllMotion, got alt=%v mouse=%v", view.AltScreen, view.MouseMode)
	}
	if !strings.Contains(view.Content, "alice") {
		t.Fatalf("expected demo user alice rendered in workspace")
	}

	// Click tab 3 (Rules).
	tx, ty, ok := findZone(app.zones, "tab.2")
	if !ok {
		t.Fatalf("tab.2 zone not found")
	}
	next, _ = app.Update(tea.MouseClickMsg{X: tx, Y: ty, Button: tea.MouseLeft})
	app = next.(App)
	if app.activeTab != TabRules {
		t.Fatalf("expected TabRules after clicking tab.2, got %v", app.activeTab)
	}

	// Divider drag and release clamps ratio safely.
	dx, dy, ok := findZone(app.zones, "pane.divider")
	if !ok {
		t.Fatalf("pane.divider zone not found")
	}
	next, _ = app.Update(tea.MouseClickMsg{X: dx, Y: dy, Button: tea.MouseLeft})
	app = next.(App)
	next, _ = app.Update(tea.MouseMotionMsg{X: 90, Y: dy})
	app = next.(App)
	if app.splitRatio > 0.65 {
		t.Fatalf("divider ratio exceeded upper clamp: %f", app.splitRatio)
	}
	next, _ = app.Update(tea.MouseReleaseMsg{X: 90, Y: dy, Button: tea.MouseLeft})
	app = next.(App)
	if app.draggingDiv {
		t.Fatalf("expected draggingDiv false after release")
	}

	// Right-click context menu & outside right-click retarget.
	rx, ry, ok := findZone(app.zones, "list.row.0")
	if !ok {
		t.Fatalf("list.row.0 zone not found")
	}
	next, cmd := app.Update(tea.MouseClickMsg{X: rx, Y: ry, Button: tea.MouseRight})
	app = next.(App)
	if cmd != nil {
		next, _ = app.Update(cmd())
		app = next.(App)
	}
	if app.activeOverlay != overlayContextMenu {
		t.Fatalf("expected context menu open")
	}
	_ = app.View()
	rx2, ry2, ok := findZone(app.zones, "list.row.1")
	if ok {
		next, cmd = app.Update(tea.MouseClickMsg{X: rx2, Y: ry2, Button: tea.MouseRight})
		app = next.(App)
		if dis, isDis := cmd().(contextmenu.DismissMsg); isDis && dis.RetargetRightClick {
			next, cmd = app.Update(dis)
			app = next.(App)
			if cmd != nil {
				next, _ = app.Update(cmd())
				app = next.(App)
			}
			if app.activeOverlay != overlayContextMenu {
				t.Fatalf("expected context menu retargeted on outside right-click")
			}
		}
	}
	app.closeAllOverlays()

	// Theme picker live preview & cancel restores previous theme.
	orig := app.themeName
	app.openThemePicker()
	next, _ = app.Update(themepicker.PreviewMsg{Theme: app.opts.Registry.List()[1]})
	app = next.(App)
	if app.themeName == orig {
		t.Fatalf("expected preview to change active theme")
	}
	next, _ = app.Update(themepicker.CancelledMsg{})
	app = next.(App)
	if app.themeName != orig {
		t.Fatalf("expected cancel to restore %q, got %q", orig, app.themeName)
	}

	// Dirty form cancel shows discard confirmation without closing form immediately.
	next, _ = app.Update(tea.KeyPressMsg{Code: '1', Text: "1"})
	app = next.(App)
	_ = app.openCreateUserForm()
	next, _ = app.Update(form.DirtyCancelMsg{ID: formUserCreateID})
	app = next.(App)
	if app.activeOverlay != overlayConfirm || app.onConfirmID != "form.discard" {
		t.Fatalf("expected dirty-form discard confirm modal")
	}
	next, _ = app.Update(confirm.ResultMsg{ID: "form.discard", Confirmed: false})
	app = next.(App)
	if app.activeOverlay != overlayForm || !app.form.IsOpen() {
		t.Fatalf("expected declining discard to return to dirty form")
	}
	app.closeAllOverlays()

	// Keyring unavailable triggers one-time prompt with OSC 8 link.
	next, _ = app.Update(KeyringProbeResultMsg{Store: session.NewMemoryStore(), KeyringOK: false, Hint: "unavailable"})
	app = next.(App)
	if app.activeOverlay != overlayConfirm || app.onConfirmID != "keyring.fallback" {
		t.Fatalf("expected one-time keyring fallback confirm modal")
	}
	modalView := app.View().Content
	if !strings.Contains(modalView, "\x1b]8;;") {
		t.Fatalf("expected OSC 8 hyperlink in keyring prompt modal")
	}
	next, _ = app.Update(confirm.ResultMsg{ID: "keyring.fallback", Confirmed: false})
	app = next.(App)
	if !app.opts.Config.KeyringPrompted {
		t.Fatalf("expected KeyringPrompted remembered even when declined")
	}

	// Second probe must NOT prompt again.
	next, _ = app.Update(KeyringProbeResultMsg{Store: session.NewMemoryStore(), KeyringOK: false})
	app = next.(App)
	if app.activeOverlay == overlayConfirm {
		t.Fatalf("keyring fallback must only prompt once")
	}

	// BackgroundColorMsg auto-switches light/dark.
	app.opts.Config.Theme = "auto"
	app.isDark = true
	next, _ = app.Update(tea.BackgroundColorMsg{})
	app = next.(App)
	if app.themeName != "catppuccin-latte" && app.themeName != "catppuccin-mocha" {
		t.Fatalf("unexpected auto theme: %q", app.themeName)
	}
}

func TestCtrlCFromModalAndMultilineSnapshotError(t *testing.T) {
	ring := logging.NewRingBuffer(100)
	logger, _, err := logging.NewTUI(logging.Options{Level: "debug", Ring: ring})
	if err != nil {
		t.Fatalf("logging.NewTUI: %v", err)
	}
	app := New(Options{Demo: true, NoProbe: true, Logger: logger, LogRing: ring})
	next, _ := app.Update(tea.WindowSizeMsg{Width: 100, Height: 26})
	app = next.(App)

	// Ctrl+C must quit immediately even when a confirm modal is open.
	app.openConfirm("test.quit", "Confirm", "Wait", func(*App, bool) tea.Cmd { return nil })
	_, quitCmd := app.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if quitCmd == nil {
		t.Fatalf("expected ctrl+c to return tea.Quit even when modal is open")
	}
	if _, ok := quitCmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg from ctrl+c, got %T", quitCmd())
	}
	app.closeAllOverlays()

	// Multi-line SnapshotLoadedMsg error must log, stay single-line in status bar, and keep UI responsive.
	var lines []string
	for range 20 {
		lines = append(lines, "yaml: unmarshal error line detail")
	}
	multiErr := errors.New(strings.Join(lines, "\n"))
	next, _ = app.Update(SnapshotLoadedMsg{Gen: app.sessionGen, Err: multiErr})
	app = next.(App)
	if ring.Len() == 0 || !strings.Contains(strings.Join(ring.Lines(), "\n"), "failed to load snapshot") {
		t.Fatalf("expected error logged to ring buffer, got %v", ring.Lines())
	}
	if len(app.snap.LastValidation) != 1 || app.snap.LastValidation[0].Section != "load" {
		t.Fatalf("expected load error recorded in LastValidation, got %+v", app.snap.LastValidation)
	}
	rendered := app.View().Content
	gotLines := strings.Count(rendered, "\n") + 1
	if gotLines > 26 {
		t.Fatalf("multi-line error overflowed viewport height: got %d lines, want <= 26", gotLines)
	}

	// Keys must remain responsive after the error.
	next, _ = app.Update(tea.KeyPressMsg{Code: '6', Text: "6"})
	app = next.(App)
	if app.activeTab != TabConfig {
		t.Fatalf("expected tab switch to TabConfig, got %v", app.activeTab)
	}
	next, _ = app.Update(tea.KeyPressMsg{Code: '~', Text: "~"})
	app = next.(App)
	if !app.logDrawer.IsOpen() {
		t.Fatalf("expected ~ to open debug log drawer")
	}
}

func TestArrowKeyTabNavigationNoWrap(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})
	next, _ := app.Update(app.loadSnapshotCmd()())
	app = next.(App)

	// Clamp at left edge (no wrap-around to TabConfig).
	next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	app = next.(App)
	if app.activeTab != TabUsers {
		t.Fatalf("left at first tab wrapped to %v, want TabUsers", app.activeTab)
	}

	// Step forward through all 6 admin tabs using right and l.
	want := []Tab{TabGroups, TabRules, TabOIDC, TabSecurity, TabConfig}
	for i, w := range want {
		key := tea.KeyPressMsg{Code: tea.KeyRight}
		if i%2 == 1 {
			key = tea.KeyPressMsg{Code: 'l', Text: "l"}
		}
		next, _ = app.Update(key)
		app = next.(App)
		if app.activeTab != w {
			t.Fatalf("step %d got tab %v, want %v", i, app.activeTab, w)
		}
	}

	// Clamp at right edge (no wrap-around to TabUsers).
	next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	app = next.(App)
	if app.activeTab != TabConfig {
		t.Fatalf("right at last tab wrapped to %v, want TabConfig", app.activeTab)
	}

	// Step back using left and h.
	next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	app = next.(App)
	if app.activeTab != TabSecurity {
		t.Fatalf("left from TabConfig got %v, want TabSecurity", app.activeTab)
	}
	next, _ = app.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	app = next.(App)
	if app.activeTab != TabOIDC {
		t.Fatalf("h from TabSecurity got %v, want TabOIDC", app.activeTab)
	}

	// Open modal intercepts left/right instead of switching tabs.
	app.openConfirm("modal.block", "Confirm", "Stay on tab", func(*App, bool) tea.Cmd { return nil })
	next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	app = next.(App)
	if app.activeTab != TabOIDC {
		t.Fatalf("right inside open modal switched tab to %v, want TabOIDC", app.activeTab)
	}
	app.closeAllOverlays()

	// Self-Service mode (3 tabs) clamps at TabUsers and TabRules.
	app.selfService = true
	app.activeTab = TabUsers
	next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	app = next.(App)
	if app.activeTab != TabUsers {
		t.Fatalf("self-service left at first tab got %v, want TabUsers", app.activeTab)
	}
	for range 5 {
		next, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		app = next.(App)
	}
	if app.activeTab != TabRules {
		t.Fatalf("self-service right past last tab got %v, want TabRules", app.activeTab)
	}
}
