package directory

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestDirectoryClickDoubleClickRightClickScrollAndDynamicKey(t *testing.T) {
	m := New("Users (2)", "No users", theme.BuildStyles(theme.BuiltinThemes()[0]))
	now := time.Now()
	m.nowFn = func() time.Time { return now }
	m.SetItems([]Item{
		{
			ID:    "alice",
			Label: "alice",
			Title: "alice",
			Fields: []Field{
				{Key: "email", Value: "alice@example.com"},
				{Key: "password_modified_date", Value: "2026-12-01"},
				{Key: "access_control_rules", Value: "3 matching"},
			},
		},
		{ID: "bob", Label: "bob", Title: "bob", Fields: []Field{{Key: "email", Value: "bob@example.com"}}},
	})

	zones := layout.NewRegistry()
	out := m.View(100, 16, 2, 0.35, false, zones)
	if !strings.Contains(out, "password_modified_date") || !strings.Contains(out, "access_control_rules") {
		t.Fatalf("expected full snake_case field keys without awkward wrapping")
	}

	// Single click selects row 1.
	m, cmd := m.Update(tea.MouseClickMsg{X: 4, Y: 6, Button: tea.MouseLeft}, zones)
	if cmd != nil || m.Cursor() != 1 {
		t.Fatalf("expected single-click select row 1, got cursor=%d cmd=%v", m.Cursor(), cmd)
	}
	// Double click within 400ms activates row 1.
	now = now.Add(150 * time.Millisecond)
	m, cmd = m.Update(tea.MouseClickMsg{X: 4, Y: 6, Button: tea.MouseLeft}, zones)
	act, ok := cmd().(ActivateMsg)
	if !ok || act.Item.ID != "bob" {
		t.Fatalf("expected ActivateMsg for bob, got %+v", act)
	}

	// Right-click emits ContextMenuMsg.
	m, cmd = m.Update(tea.MouseClickMsg{X: 4, Y: 5, Button: tea.MouseRight}, zones)
	cm, ok := cmd().(ContextMenuMsg)
	if !ok || !cm.HasItem || cm.Item.ID != "alice" {
		t.Fatalf("expected ContextMenuMsg for alice, got %+v", cm)
	}

	// Wheel scroll over detail pane scrolls detail without changing list selection.
	m, _ = m.Update(tea.MouseWheelMsg{X: 70, Y: 6, Button: tea.MouseWheelDown}, zones)
	if m.Cursor() != 0 || m.detailOffset != 1 {
		t.Fatalf("expected detail scroll only: cursor=%d detailOffset=%d", m.Cursor(), m.detailOffset)
	}

	// Hover does not shift layout width.
	wBefore := len(strings.Split(m.View(100, 16, 2, 0.35, false, zones), "\n")[0])
	m, _ = m.Update(tea.MouseMotionMsg{X: 4, Y: 6}, zones)
	wAfter := len(strings.Split(m.View(100, 16, 2, 0.35, false, zones), "\n")[0])
	if wBefore != wAfter {
		t.Fatalf("hover changed row width: %d != %d", wBefore, wAfter)
	}
}
