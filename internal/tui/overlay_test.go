package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestOverlayChainedCallbacksAndReplacement(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})

	secondRan := false
	app.openConfirm("step1", "Step 1", "Continue?", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			t.Fatalf("expected step1 confirmed")
		}
		a.openConfirm("step2", "Step 2", "Finish?", func(_ *App, confirmed2 bool) tea.Cmd {
			secondRan = confirmed2
			return nil
		})
		return nil
	})

	// Completing step1 must capture & clear step1 callback BEFORE invoking so step2 callback survives.
	_ = app.invokeConfirm("step1", true)
	if app.activeOverlay != overlayConfirm || app.onConfirmID != "step2" {
		t.Fatalf("expected step2 overlay active, got overlay=%v id=%q", app.activeOverlay, app.onConfirmID)
	}
	_ = app.invokeConfirm("step2", true)
	if !secondRan {
		t.Fatalf("expected chained step2 callback to run")
	}

	// Stale callback ID must be ignored.
	staleRan := false
	app.openConfirm("real", "Real", "Body", func(_ *App, _ bool) tea.Cmd {
		staleRan = true
		return nil
	})
	_ = app.invokeConfirm("other", true)
	if staleRan {
		t.Fatalf("mismatched confirm ID should not invoke callback")
	}
}
