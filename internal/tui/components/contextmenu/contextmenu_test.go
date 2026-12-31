package contextmenu

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

func TestContextMenuSelectAndRetarget(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	m.Open(10, 5, []Item{
		{ID: "edit", Label: "Edit", Shortcut: "e"},
		{Separator: true},
		{ID: "del", Label: "Delete", Shortcut: "d", Destructive: true},
	})
	zones := layout.NewRegistry()
	_, ox, oy, ok := m.View(80, 24, zones)
	if !ok {
		t.Fatalf("expected menu to render")
	}

	// Click first item.
	m2, cmd := m.Update(tea.MouseClickMsg{X: ox + 3, Y: oy + 1, Button: tea.MouseLeft}, zones)
	if m2.IsOpen() {
		t.Fatalf("expected menu closed after selection")
	}
	sel, ok := cmd().(SelectMsg)
	if !ok || sel.ID != "edit" {
		t.Fatalf("expected edit, got %+v", sel)
	}

	// Right-click outside requests retarget.
	m.Open(10, 5, []Item{{ID: "edit", Label: "Edit"}})
	_, _, _, _ = m.View(80, 24, zones)
	m3, cmd := m.Update(tea.MouseClickMsg{X: 2, Y: 2, Button: tea.MouseRight}, zones)
	if m3.IsOpen() {
		t.Fatalf("expected menu closed after outside right-click")
	}
	dis, ok := cmd().(DismissMsg)
	if !ok || !dis.RetargetRightClick || dis.X != 2 || dis.Y != 2 {
		t.Fatalf("unexpected dismiss msg: %+v", dis)
	}
}
