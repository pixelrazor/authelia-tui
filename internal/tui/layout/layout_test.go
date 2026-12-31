package layout

import "testing"

func TestRegistryReverseOrderAndBounds(t *testing.T) {
	reg := NewRegistry()
	reg.Register("", Rect{X: 0, Y: 0, W: 10, H: 10})
	reg.Register("empty", Rect{X: 0, Y: 0, W: 0, H: 5})
	reg.Register("pane.list", Rect{X: 0, Y: 0, W: 40, H: 20})
	reg.Register("list.row.2", Rect{X: 2, Y: 5, W: 36, H: 1})
	reg.Register("modal.confirm", Rect{X: 10, Y: 4, W: 20, H: 6})
	reg.Register("confirm.ok", Rect{X: 15, Y: 5, W: 6, H: 1})

	if id, ok := reg.Hit(17, 5); !ok || id != "confirm.ok" {
		t.Fatalf("Hit(17,5) = (%q, %v), want confirm.ok", id, ok)
	}
	if id, ok := reg.Hit(12, 5); !ok || id != "modal.confirm" {
		t.Fatalf("Hit(12,5) = (%q, %v), want modal.confirm", id, ok)
	}
	if id, ok := reg.Hit(3, 5); !ok || id != "list.row.2" {
		t.Fatalf("Hit(3,5) = (%q, %v), want list.row.2", id, ok)
	}
	if id, ok := reg.Hit(1, 1); !ok || id != "pane.list" {
		t.Fatalf("Hit(1,1) = (%q, %v), want pane.list", id, ok)
	}
	if _, ok := reg.Hit(45, 5); ok {
		t.Fatalf("expected miss outside registered rects")
	}

	reg.Reset()
	if _, ok := reg.Hit(17, 5); ok {
		t.Fatalf("expected miss after Reset")
	}
}
