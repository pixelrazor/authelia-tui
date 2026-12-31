package tui

import (
	"context"
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
)

func TestUserPasswordAndResetFlows(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})
	next, _ := app.Update(app.loadSnapshotCmd()())
	app = next.(App)
	app.activeTab = TabUsers
	app.rebuildViewItems()

	_ = app.openSetUserPasswordForm()
	if app.activeOverlay != overlayForm || app.onFormID != "user.password" {
		t.Fatalf("expected user.password form open")
	}
	cmd := app.invokeFormSubmit("user.password", map[string]string{
		"password": "new-strong-password",
		"confirm":  "new-strong-password",
		"scheme":   "bcrypt",
	})
	msg := cmd().(MutationResultMsg)
	if msg.Err != nil {
		t.Fatalf("SetUserPassword failed: %v", msg.Err)
	}
	snap, err := app.backend.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	var alice authelia.User
	for _, u := range snap.Users {
		if u.Username == "alice" {
			alice = u
		}
	}
	if !alice.PasswordSet || alice.PasswordScheme != "bcrypt" {
		t.Fatalf("expected alice password scheme updated to bcrypt, got %+v", alice)
	}

	_ = app.openSendPasswordResetConfirm()
	cmd = app.invokeConfirm("user.reset", true)
	msg = cmd().(MutationResultMsg)
	if msg.Err != nil {
		t.Fatalf("SendPasswordReset failed: %v", msg.Err)
	}
}
