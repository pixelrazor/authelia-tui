package tui

import (
	"context"
	"slices"
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
)

func TestDemoBackendCRUDLifecycleAndCrossTabSync(t *testing.T) {
	ctx := context.Background()
	b := NewDemoBackend()

	// Create user + sync groups bidirectionally.
	err := b.CreateUser(ctx, authelia.User{
		Username: "carol", DisplayName: "Carol Danvers", Email: "carol@example.com", Groups: []string{"engineering"},
	})
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if err := b.SetUserGroups(ctx, "carol", []string{"admins", "engineering"}); err != nil {
		t.Fatalf("SetUserGroups failed: %v", err)
	}
	snap, err := b.Snapshot(ctx)
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	var foundAdmin bool
	for _, g := range snap.Groups {
		if g.Name == "admins" && slices.Contains(g.Members, "carol") {
			foundAdmin = true
		}
	}
	if !foundAdmin {
		t.Fatalf("expected carol synced into admins group")
	}

	// Built-in group protection.
	if err := b.DeleteGroup(ctx, "authelia-admin"); err == nil {
		t.Fatalf("expected built-in group delete to fail")
	}

	// Rule create, reorder, check policy, delete.
	if err := b.CreateRule(ctx, authelia.AccessRule{
		ID: "r-test", Domains: []string{"secret.example.com"}, Subjects: []string{"group:admins"}, Policy: "two_factor",
	}); err != nil {
		t.Fatalf("CreateRule failed: %v", err)
	}
	res, err := b.CheckPolicy(ctx, authelia.PolicyCheckRequest{
		URL: "https://secret.example.com/app", Method: "GET", Username: "carol",
	})
	if err != nil || !res.Matched || res.Policy != "two_factor" {
		t.Fatalf("unexpected policy check result: %+v err=%v", res, err)
	}
	if err := b.MoveRule(ctx, "r-test", -1); err != nil {
		t.Fatalf("MoveRule failed: %v", err)
	}
	if err := b.DeleteRule(ctx, "r-test"); err != nil {
		t.Fatalf("DeleteRule failed: %v", err)
	}

	// OIDC client CRUD.
	if err := b.CreateOIDCClient(ctx, authelia.OIDCClient{
		ClientID: "nextcloud", ClientName: "Nextcloud", AuthorizationPolicy: "two_factor",
		ConsentMode: "explicit", RedirectURIs: []string{"https://cloud.example.com/callback"},
	}); err != nil {
		t.Fatalf("CreateOIDCClient failed: %v", err)
	}
	if err := b.DeleteOIDCClient(ctx, "nextcloud"); err != nil {
		t.Fatalf("DeleteOIDCClient failed: %v", err)
	}

	// Validate config & delete user.
	if _, err := b.ValidateConfig(ctx); err != nil {
		t.Fatalf("ValidateConfig failed: %v", err)
	}
	if err := b.DeleteUser(ctx, "carol"); err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}
}
