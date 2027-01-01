package logdrawer

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/logging"
	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestLogDrawerToggleScrollClear(t *testing.T) {
	rb := logging.NewRingBuffer(20)
	_, _ = rb.Write([]byte("line1\nline2\nline3\nline4\n"))
	m := New(rb, theme.BuildStyles(theme.BuiltinThemes()[0]))
	m.Toggle()
	zones := layout.NewRegistry()
	out := m.View(80, 6, 15, zones)
	if !strings.Contains(out, "line4") {
		t.Fatalf("expected newest line in drawer: %q", out)
	}
	if id, ok := zones.Hit(5, 16); !ok || id != "drawer.logs" {
		t.Fatalf("expected drawer.logs zone, got (%q, %v)", id, ok)
	}
	m, _ = m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp}, zones)
	if m.scrollBack == 0 {
		t.Fatalf("expected scrollBack > 0 after wheel up")
	}
	m.Clear()
	if rb.Len() != 0 {
		t.Fatalf("expected ring cleared")
	}
}
