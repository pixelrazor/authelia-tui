package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

func TestCommandsRegistrySingleSource(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})
	app.activeTab = TabUsers
	app.snap = demoSnapshot()

	footer := app.footerActions()
	if len(footer) == 0 {
		t.Fatalf("expected footer actions on Users tab")
	}
	menu := app.contextMenuItems(true, directory.Item{ID: "alice"})
	if len(menu) == 0 {
		t.Fatalf("expected context menu items on Users tab")
	}
	pal := app.paletteCommands()
	if len(pal) == 0 {
		t.Fatalf("expected command palette entries")
	}

	// Hotkey 'T' opens theme picker.
	cmd, ok := app.matchWorkspaceAction(tea.KeyPressMsg{Code: 'T', Text: "T"})
	if !ok {
		t.Fatalf("expected 'T' matched in actionSpec registry")
	}
	_ = cmd
	if app.activeOverlay != overlayThemePicker {
		t.Fatalf("expected theme picker open, got overlay=%v", app.activeOverlay)
	}
}
