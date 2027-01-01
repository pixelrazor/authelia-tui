package tui

import (
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/tui/views/login"
)

func TestAuthReset2FAElevationAndStaleGen(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})

	// Chained two-step password reset preserves step 2 callback.
	next, _ := app.Update(login.ResetRequestedMsg{URL: "https://auth.example.com", Username: "alice"})
	app = next.(App)
	if app.activeOverlay != overlayForm || app.onFormID != "reset.step1" {
		t.Fatalf("expected reset.step1 form open")
	}
	_ = app.invokeFormSubmit("reset.step1", map[string]string{
		"url": "https://auth.example.com", "username": "alice",
	})
	if app.activeOverlay != overlayForm || app.onFormID != "reset.step2" {
		t.Fatalf("expected chained reset.step2 form open, got overlay=%v id=%q", app.activeOverlay, app.onFormID)
	}
	app.closeAllOverlays()

	// Needs2FA opens the 2FA verification modal.
	next, _ = app.Update(ConnectResultMsg{
		Gen:          app.sessionGen,
		URL:          "https://auth.example.com",
		Username:     "alice",
		Needs2FA:     true,
		Available2FA: []string{"totp", "recovery_code"},
	})
	app = next.(App)
	if app.activeOverlay != overlayForm || app.onFormID != "auth.2fa" {
		t.Fatalf("expected auth.2fa modal open")
	}
	app.closeAllOverlays()

	// Non-admin connect automatically activates Self-Service mode.
	next, _ = app.Update(ConnectResultMsg{
		Gen:      app.sessionGen,
		URL:      "https://auth.example.com",
		Username: "bob",
		Backend:  NewDemoBackend(),
		IsAdmin:  false,
	})
	app = next.(App)
	if !app.selfService {
		t.Fatalf("expected non-admin session to activate selfService mode")
	}

	// Elevation flow in demo mode.
	_ = app.openElevateSessionForm()
	cmd := app.invokeFormSubmit("auth.elevate", map[string]string{"otp": "12345678"})
	em := cmd().(ElevationDoneMsg)
	next, _ = app.Update(em)
	app = next.(App)
	if !app.snap.Server.ElevationActive {
		t.Fatalf("expected ElevationActive true after elevation")
	}

	// Stale sessionGen response is ignored.
	app.sessionGen = 5
	next, _ = app.Update(ConnectResultMsg{Gen: 4, Username: "stale", IsAdmin: true})
	app = next.(App)
	if app.currentUser == "stale" {
		t.Fatalf("stale ConnectResultMsg should have been discarded")
	}
}
