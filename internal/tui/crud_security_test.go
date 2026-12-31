package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/tui/components/confirm"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
)

func TestSelfServiceAndSecurityWorkflows(t *testing.T) {
	b := NewDemoBackend()
	m := New(Options{Demo: true, Backend: b, NoProbe: true})
	nextInit, _ := m.Update(m.loadSnapshotCmd()())
	m = nextInit.(App)
	m.selfService = true
	m.activeTab = TabUsers
	m.rebuildViewItems()

	// Change own password (p)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	m = next.(App)
	if m.activeOverlay != overlayForm || m.onFormID != "self.password" {
		t.Fatalf("expected self.password form, got overlay=%v id=%q", m.activeOverlay, m.onFormID)
	}
	next, cmd := m.Update(form.SubmitMsg{ID: "self.password", Values: map[string]string{
		"old_password": "old-password",
		"new_password": "new-password-123",
		"confirm":      "new-password-123",
	}})
	m = next.(App)
	res := cmd().(MutationResultMsg)
	if res.Err != nil {
		t.Fatalf("ChangeOwnPassword failed: %v", res.Err)
	}

	// Select Duo device (D)
	next, _ = m.Update(tea.KeyPressMsg{Code: 'D', Text: "D"})
	m = next.(App)
	if m.activeOverlay != overlayForm || m.onFormID != "self.duo_device" {
		t.Fatalf("expected self.duo_device form, got overlay=%v id=%q", m.activeOverlay, m.onFormID)
	}
	next, cmd = m.Update(form.SubmitMsg{ID: "self.duo_device", Values: map[string]string{"device": "pixel-9"}})
	m = next.(App)
	res = cmd().(MutationResultMsg)
	if res.Err != nil {
		t.Fatalf("SelectDuoDevice failed: %v", res.Err)
	}
	snap, _ := b.Snapshot(context.Background())
	if snap.CurrentUser.DuoDeviceSelected != "pixel-9" {
		t.Fatalf("expected Duo device pixel-9, got %q", snap.CurrentUser.DuoDeviceSelected)
	}

	// Switch to 2FA & Devices tab and enroll TOTP (n)
	m.activeTab = TabGroups
	m.rebuildViewItems()
	next, _ = m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	m = next.(App)
	if m.activeOverlay != overlayConfirm || m.onConfirmID != "sec.totp_register" {
		t.Fatalf("expected sec.totp_register confirm, got overlay=%v id=%q", m.activeOverlay, m.onConfirmID)
	}
	next, cmd = m.Update(confirm.ResultMsg{ID: "sec.totp_register", Confirmed: true})
	m = next.(App)
	totpMsg := cmd().(TOTPEnrolledMsg)
	if totpMsg.Err != nil || !strings.HasPrefix(totpMsg.URI, "otpauth://totp/") {
		t.Fatalf("unexpected TOTP enroll msg: %+v", totpMsg)
	}
	next, _ = m.Update(totpMsg)
	m = next.(App)
	if m.activeOverlay != overlayConfirm || m.onConfirmID != "totp.enrolled_shown" {
		t.Fatalf("expected one-time totp.enrolled_shown modal, got overlay=%v id=%q", m.activeOverlay, m.onConfirmID)
	}
	m.closeAllOverlays()

	// Stale generation TOTPEnrolledMsg must be ignored.
	next, _ = m.Update(TOTPEnrolledMsg{Gen: m.sessionGen + 5, Username: "alice", URI: "otpauth://stale"})
	m = next.(App)
	if m.activeOverlay != overlayNone {
		t.Fatalf("stale TOTPEnrolledMsg should not open modal")
	}

	// Recovery codes regeneration shows one-time modal.
	_, codes, err := b.RegenerateRecoveryCodes(context.Background(), snap.CurrentUser.Username)
	if err != nil || len(codes) != 8 {
		t.Fatalf("expected 8 recovery codes, got %d err=%v", len(codes), err)
	}
	next, _ = m.Update(RecoveryCodesGeneratedMsg{Gen: m.sessionGen, Username: snap.CurrentUser.Username, Codes: codes})
	m = next.(App)
	if m.activeOverlay != overlayConfirm || m.onConfirmID != "recovery.codes_shown" {
		t.Fatalf("expected recovery.codes_shown modal, got overlay=%v id=%q", m.activeOverlay, m.onConfirmID)
	}
	m.closeAllOverlays()

	// Switch to Self-Service Sessions tab and sign out all sessions (X).
	m.activeTab = TabRules
	m.rebuildViewItems()
	next, _ = m.Update(tea.KeyPressMsg{Code: 'X', Text: "X"})
	m = next.(App)
	if m.activeOverlay != overlayConfirm || m.onConfirmID != "self.logout_all" {
		t.Fatalf("expected self.logout_all confirm, got overlay=%v id=%q", m.activeOverlay, m.onConfirmID)
	}
	next, cmd = m.Update(confirm.ResultMsg{ID: "self.logout_all", Confirmed: true})
	m = next.(App)
	res = cmd().(MutationResultMsg)
	if res.Err != nil {
		t.Fatalf("SignOutAllOwnSessions failed: %v", res.Err)
	}
	snap, _ = b.Snapshot(context.Background())
	for _, s := range snap.Sessions {
		if s.Username == snap.CurrentUser.Username {
			t.Fatalf("expected all own sessions removed, found %+v", s)
		}
	}

	// Switch back to Admin Security tab and verify TOTP register hotkey (A).
	m.selfService = false
	m.activeTab = TabSecurity
	m.rebuildViewItems()
	next, _ = m.Update(tea.KeyPressMsg{Code: 'A', Text: "A"})
	m = next.(App)
	if m.activeOverlay != overlayConfirm || m.onConfirmID != "sec.totp_register" {
		t.Fatalf("expected admin sec.totp_register confirm, got overlay=%v id=%q", m.activeOverlay, m.onConfirmID)
	}
}
