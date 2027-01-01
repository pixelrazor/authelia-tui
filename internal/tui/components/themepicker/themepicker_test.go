package themepicker

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestThemePickerPreviewSelectCancel(t *testing.T) {
	reg := theme.NewRegistry()
	m := New(reg, theme.BuildStyles(reg.List()[0]))
	m.Open("catppuccin-mocha")
	zones := layout.NewRegistry()
	_ = m.View(100, 30, zones)

	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyDown}, zones)
	prev, ok := cmd().(PreviewMsg)
	if !ok || prev.Theme.Name != "catppuccin-latte" {
		t.Fatalf("expected preview of catppuccin-latte, got %+v", prev)
	}
	m, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	sel, ok := cmd().(SelectedMsg)
	if !ok || sel.Theme.Name != "catppuccin-latte" {
		t.Fatalf("expected selection of catppuccin-latte, got %+v", sel)
	}

	m.Open("catppuccin-mocha")
	_ = m.View(100, 30, zones)
	m2, cmd := m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected picker closed on click outside")
	}
	if _, ok := cmd().(CancelledMsg); !ok {
		t.Fatalf("expected CancelledMsg")
	}
}
