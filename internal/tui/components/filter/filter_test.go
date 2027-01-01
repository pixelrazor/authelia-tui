package filter

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
)

func TestFilterLifecycleAndMatches(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	_ = m.Activate()
	m, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	m, _ = m.Update(tea.KeyPressMsg{Code: 'l', Text: "l"})
	if m.Value() != "al" {
		t.Fatalf("Value() = %q, want al", m.Value())
	}
	if !m.Matches("Alice", "bob") || m.Matches("charlie") {
		t.Fatalf("unexpected Matches result")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Active() || m.Value() != "al" {
		t.Fatalf("enter should blur and keep query")
	}
	_ = m.Activate()
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.Active() || m.Value() != "" {
		t.Fatalf("esc should clear and blur")
	}
}
