package multiselect

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestMultiselectDiffAndClickOutside(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	m.Open("groups", "Edit Groups", "Toggle memberships", []Option{
		{ID: "admins", Label: "admins", Selected: true},
		{ID: "devs", Label: "devs", Selected: false},
	})
	zones := layout.NewRegistry()
	_ = m.View(80, 24, zones)

	// Toggle off admins, move down, toggle on devs, apply.
	m, _ = m.Update(tea.KeyPressMsg{Code: ' ', Text: " "}, zones)
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown}, zones)
	m, _ = m.Update(tea.KeyPressMsg{Code: ' ', Text: " "}, zones)
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	res, ok := cmd().(SubmitMsg)
	if !ok || !slices.Equal(res.Added, []string{"devs"}) || !slices.Equal(res.Removed, []string{"admins"}) {
		t.Fatalf("unexpected diff: %+v", res)
	}

	m.Open("groups", "Edit Groups", "", []Option{{ID: "a", Label: "a"}})
	_ = m.View(80, 24, zones)
	m2, cmd := m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected click outside to close")
	}
	if _, ok := cmd().(CancelledMsg); !ok {
		t.Fatalf("expected CancelledMsg")
	}
}
