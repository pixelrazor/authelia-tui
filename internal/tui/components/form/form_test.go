package form

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestFormValidationDirtyCancelAndSubmit(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	_ = m.Open("user.create", "New User", "Create", []FieldSpec{
		{Key: "username", Label: "Username", Required: true},
		{Key: "policy", Label: "Policy", Value: "two_factor", Options: []string{"one_factor", "two_factor", "deny"}},
		{Key: "disabled", Label: "Disabled", Checkbox: true, Value: "false"},
	})
	zones := layout.NewRegistry()
	_ = m.View(100, 30, zones)

	// Pristine cancel emits CancelledMsg and closes.
	m2, cmd := m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected pristine form to close on outside click")
	}
	if _, ok := cmd().(CancelledMsg); !ok {
		t.Fatalf("expected CancelledMsg")
	}

	// Dirty cancel emits DirtyCancelMsg and stays open.
	_ = m.Open("user.create", "New User", "Create", []FieldSpec{
		{Key: "username", Label: "Username", Required: true},
		{Key: "policy", Label: "Policy", Value: "two_factor", Options: []string{"one_factor", "two_factor", "deny"}},
	})
	m, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"}, zones)
	if !m.Dirty() {
		t.Fatalf("expected form to be dirty")
	}
	_ = m.View(100, 30, zones)
	m, cmd = m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft}, zones)
	if !m.IsOpen() {
		t.Fatalf("dirty form must stay open until confirmed")
	}
	if _, ok := cmd().(DirtyCancelMsg); !ok {
		t.Fatalf("expected DirtyCancelMsg")
	}

	// Submit valid form.
	m, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	sub, ok := cmd().(SubmitMsg)
	if !ok || sub.Values["username"] != "a" || sub.Values["policy"] != "two_factor" {
		t.Fatalf("unexpected SubmitMsg: %+v", sub)
	}
}
