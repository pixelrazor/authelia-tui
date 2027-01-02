package authelia

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigFileStoreRulesPreserveCommentsAndSiblings(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "configuration.yml")
	initial := `# Top-level homelab config comment
server:
  address: tcp://:9091/
access_control:
  default_policy: deny
  rules:
    - domain: [public.example.com]
      policy: bypass
`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatalf("write initial config: %v", err)
	}
	store := NewConfigFileStore(path)

	if err := store.CreateRule(ctx, AccessRule{
		Domains: []string{"app.example.com"}, Subjects: []string{"group:admins"}, Policy: "two_factor",
	}); err != nil {
		t.Fatalf("CreateRule failed: %v", err)
	}
	if err := store.MoveRule(ctx, "rule-2", -1); err != nil {
		t.Fatalf("MoveRule failed: %v", err)
	}
	if err := store.UpdateRule(ctx, AccessRule{
		ID: "rule-1", Domains: []string{"app.example.com"}, Policy: "one_factor",
	}); err != nil {
		t.Fatalf("UpdateRule failed: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read updated config: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, "# Top-level homelab config comment") || !strings.Contains(text, "tcp://:9091/") {
		t.Fatalf("expected comment and sibling section preserved:\n%s", text)
	}

	sum, err := LoadConfigSummary(ctx, path)
	if err != nil || len(sum.Rules) != 2 || sum.Rules[0].Policy != "one_factor" {
		t.Fatalf("unexpected summary: %+v err=%v", sum, err)
	}

	if err := store.DeleteRule(ctx, "rule-2"); err != nil {
		t.Fatalf("DeleteRule failed: %v", err)
	}
	sum, _ = LoadConfigSummary(ctx, path)
	if len(sum.Rules) != 1 {
		t.Fatalf("expected 1 rule after delete, got %d", len(sum.Rules))
	}
}

func TestConfigFileStoreOIDCClientsAndSecretRotation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "configuration.yml")
	store := NewConfigFileStore(path)

	if err := store.CreateOIDCClient(ctx, OIDCClient{
		ClientID: "grafana", ClientName: "Grafana", AuthorizationPolicy: "two_factor",
		ConsentMode: "pre-configured", RedirectURIs: []string{"https://grafana.example.com/callback"},
		Scopes: []string{"openid", "profile"}, GrantTypes: []string{"authorization_code"},
	}); err != nil {
		t.Fatalf("CreateOIDCClient failed: %v", err)
	}
	plain, err := store.RotateOIDCClientSecret(ctx, "grafana")
	if err != nil || len(plain) < 20 {
		t.Fatalf("RotateOIDCClientSecret failed: %v len=%d", err, len(plain))
	}
	// Editing metadata must preserve client_secret digest.
	if err := store.UpdateOIDCClient(ctx, OIDCClient{
		ClientID: "grafana", ClientName: "Grafana Ops", AuthorizationPolicy: "two_factor",
		ConsentMode: "explicit", RedirectURIs: []string{"https://grafana.example.com/callback"},
		Scopes: []string{"openid", "profile", "groups"}, GrantTypes: []string{"authorization_code"},
	}); err != nil {
		t.Fatalf("UpdateOIDCClient failed: %v", err)
	}
	sum, err := LoadConfigSummary(ctx, path)
	if err != nil || len(sum.OIDCClients) != 1 || !sum.OIDCClients[0].HasSecret || sum.OIDCClients[0].ClientName != "Grafana Ops" {
		t.Fatalf("unexpected OIDC summary: %+v err=%v", sum.OIDCClients, err)
	}
	if err := store.DeleteOIDCClient(ctx, "grafana"); err != nil {
		t.Fatalf("DeleteOIDCClient failed: %v", err)
	}
}

func TestConfigFileStoreGuardsTemplatedConfig(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "configuration.yml")
	initial := `jwt_secret: {{ secret "/run/secrets/jwt_secret" }}
access_control:
  default_policy: deny
  rules: []
`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatalf("write templated config: %v", err)
	}
	store := NewConfigFileStore(path)
	err := store.CreateRule(ctx, AccessRule{Domains: []string{"app.example.com"}, Policy: "two_factor"})
	if err == nil {
		t.Fatalf("expected error writing to templated config")
	}
	if !strings.Contains(err.Error(), "template syntax") {
		t.Fatalf("expected template-guard message, got %v", err)
	}
	after, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read config after guarded write: %v", readErr)
	}
	if string(after) != initial {
		t.Fatalf("templated config was modified on disk:\n%s", string(after))
	}
}
