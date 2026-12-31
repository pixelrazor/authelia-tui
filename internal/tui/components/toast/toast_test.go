package toast

import (
	"testing"
	"time"

	"github.com/pixelrazor/authelia-tui/internal/theme"
)

func TestToastSequenceGuard(t *testing.T) {
	m := New(theme.BuildStyles(theme.BuiltinThemes()[0]))
	_ = m.Show("first", KindInfo, time.Millisecond)
	firstSeq := m.seq
	_ = m.Show("second", KindWarn, time.Millisecond)

	// Stale dismiss must not hide the newer toast.
	m, _ = m.Update(DismissMsg{seq: firstSeq})
	if !m.Active() || m.Text() != "second" {
		t.Fatalf("stale dismiss cleared newer toast")
	}
	m, _ = m.Update(DismissMsg{seq: m.seq})
	if m.Active() {
		t.Fatalf("current dismiss should hide toast")
	}
}
