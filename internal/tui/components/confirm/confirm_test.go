package confirm

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestConfirmKeyboardMouseAndHyperlink(t *testing.T) {
	styles := theme.BuildStyles(theme.BuiltinThemes()[0])
	m := New(styles)
	m.Open("del", "Delete user?", "Remove alice permanently.")
	m.SetLabels("Keep", "Delete")
	m.SetLink("Docs: ", "Token storage", "https://example.com/docs")

	zones := layout.NewRegistry()
	out := m.View(80, 24, zones)
	if !strings.Contains(out, "\x1b]8;;https://example.com/docs\x1b\\") {
		t.Fatalf("expected OSC 8 hyperlink in rendered output")
	}

	// Click outside cancels.
	m2, cmd := m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected modal closed after clicking outside")
	}
	res, ok := cmd().(ResultMsg)
	if !ok || res.Confirmed || res.ID != "del" {
		t.Fatalf("unexpected outside click result: %+v", res)
	}

	// Keyboard toggle + enter confirms.
	m.Open("del", "Delete user?", "Remove alice permanently.")
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight}, zones)
	m, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	res, ok = cmd().(ResultMsg)
	if !ok || !res.Confirmed {
		t.Fatalf("expected confirmed=true, got %+v", res)
	}
}
