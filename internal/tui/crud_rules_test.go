package tui

import (
	"context"
	"slices"
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
)

func TestRuleSubjectAndMethodPickers(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})
	next, _ := app.Update(app.loadSnapshotCmd()())
	app = next.(App)
	app.activeTab = TabRules
	app.rebuildViewItems()

	_ = app.openRuleSubjectsMulti()
	if app.activeOverlay != overlayMulti || app.onMultiID != "rule.subjects" {
		t.Fatalf("expected rule.subjects multiselect open")
	}
	cmd := app.invokeMultiSubmit(multiselect.SubmitMsg{
		ID:       "rule.subjects",
		Selected: []string{"group:admins", "user:alice"},
	})
	msg := cmd().(MutationResultMsg)
	if msg.Err != nil {
		t.Fatalf("update subjects failed: %v", msg.Err)
	}
	snap, _ := app.backend.Snapshot(context.Background())
	if !slices.Contains(snap.Rules[0].Subjects, "group:admins") {
		t.Fatalf("expected group:admins on rule-1, got %+v", snap.Rules[0].Subjects)
	}

	_ = app.openRuleMethodsMulti()
	cmd = app.invokeMultiSubmit(multiselect.SubmitMsg{
		ID:       "rule.methods",
		Selected: []string{"GET", "POST"},
	})
	msg = cmd().(MutationResultMsg)
	if msg.Err != nil {
		t.Fatalf("update methods failed: %v", msg.Err)
	}
	snap, _ = app.backend.Snapshot(context.Background())
	if !slices.Equal(snap.Rules[0].Methods, []string{"GET", "POST"}) {
		t.Fatalf("expected [GET POST] on rule-1, got %+v", snap.Rules[0].Methods)
	}
}
