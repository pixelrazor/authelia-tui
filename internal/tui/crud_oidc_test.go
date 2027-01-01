package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
)

func TestOIDCSecretRotationScopesAndGrants(t *testing.T) {
	app := New(Options{Demo: true, NoProbe: true})
	next, _ := app.Update(app.loadSnapshotCmd()())
	app = next.(App)
	app.activeTab = TabOIDC
	app.rebuildViewItems()

	// Rotate secret on confidential client grafana shows plaintext once in modal.
	_ = app.openRotateOIDCSecretConfirm()
	cmd := app.invokeConfirm("oidc.rotate_secret", true)
	rotMsg := cmd().(OIDCSecretRotatedMsg)
	if rotMsg.Err != nil || len(rotMsg.Secret) < 20 {
		t.Fatalf("expected rotated secret, got %+v", rotMsg)
	}
	next, _ = app.Update(rotMsg)
	app = next.(App)
	if app.activeOverlay != overlayConfirm || app.onConfirmID != "oidc.secret_shown" {
		t.Fatalf("expected one-time secret modal open")
	}
	if !strings.Contains(app.View().Content, rotMsg.Secret) {
		t.Fatalf("expected one-time secret visible in modal")
	}
	app.closeAllOverlays()

	// Edit scopes & grants.
	_ = app.openOIDCScopesMulti()
	cmd = app.invokeMultiSubmit(multiselect.SubmitMsg{
		ID: "oidc.scopes", Selected: []string{"openid", "email", "offline_access"},
	})
	if res := cmd().(MutationResultMsg); res.Err != nil {
		t.Fatalf("SetOIDCClientScopes failed: %v", res.Err)
	}
	_ = app.openOIDCGrantsMulti()
	cmd = app.invokeMultiSubmit(multiselect.SubmitMsg{
		ID: "oidc.grants", Selected: []string{"authorization_code", "refresh_token"},
	})
	if res := cmd().(MutationResultMsg); res.Err != nil {
		t.Fatalf("SetOIDCClientGrants failed: %v", res.Err)
	}
	snap, _ := app.backend.Snapshot(context.Background())
	if !slices.Contains(snap.OIDCClients[0].Scopes, "offline_access") {
		t.Fatalf("expected offline_access scope saved")
	}

	// Public client rejects secret rotation.
	app.dir.SelectByID("authelia-cli")
	if toastCmd := app.openRotateOIDCSecretConfirm(); toastCmd == nil {
		t.Fatalf("expected warning toast for public client")
	}
}
