package palette

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestPaletteFilterAndClickOutside(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	_ = m.Open([]Command{
		{ID: "validate", Title: "Validate Config", Shortcut: "v"},
		{ID: "themes", Title: "Open Theme Picker", Shortcut: "T"},
	})
	zones := layout.NewRegistry()
	_ = m.View(100, 30, zones)

	m, _ = m.Update(tea.KeyPressMsg{Code: 'v', Text: "v"}, zones)
	m, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"}, zones)
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	execMsg, ok := cmd().(ExecuteMsg)
	if !ok || execMsg.ID != "validate" {
		t.Fatalf("expected validate command, got %+v", execMsg)
	}

	_ = m.Open([]Command{{ID: "x", Title: "X"}})
	_ = m.View(100, 30, zones)
	m2, cmd := m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected palette closed on click outside")
	}
	if _, ok := cmd().(CancelledMsg); !ok {
		t.Fatalf("expected CancelledMsg")
	}
}
