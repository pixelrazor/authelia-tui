package login

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/session"
	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestLoginSubmitAndDemoClick(t *testing.T) {
	m := New(Options{
		URL:           "https://auth.example.com",
		Username:      "alice",
		StoragePolicy: session.PolicyKeyring,
		Styles:        theme.BuildStyles(theme.BuiltinThemes()[0]),
	})
	zones := layout.NewRegistry()
	_ = m.View(100, 30, 1, zones)

	// Type password and press enter to submit.
	m, _ = m.Update(tea.KeyPressMsg{Code: 's', Text: "s"}, zones)
	m, _ = m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"}, zones)
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, zones)
	sub, ok := cmd().(SubmitMsg)
	if !ok || sub.URL != "https://auth.example.com" || sub.Username != "alice" || sub.Password != "se" || !sub.Remember {
		t.Fatalf("unexpected SubmitMsg: %+v", sub)
	}

	// Click demo mode button.
	_ = m.View(100, 30, 1, zones)
	m2 := New(Options{Styles: theme.BuildStyles(theme.BuiltinThemes()[0])})
	_ = m2.View(100, 30, 1, zones)
	var demoRect layout.Rect
	found := false
	for x := 0; x < 100 && !found; x++ {
		for y := 0; y < 30; y++ {
			if id, ok := zones.Hit(x, y); ok && id == "login.demo" {
				demoRect = layout.Rect{X: x, Y: y, W: 1, H: 1}
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("login.demo zone not registered")
	}
	_, cmd = m2.Update(tea.MouseClickMsg{X: demoRect.X, Y: demoRect.Y, Button: tea.MouseLeft}, zones)
	if _, ok := cmd().(DemoMsg); !ok {
		t.Fatalf("expected DemoMsg on click")
	}
}
