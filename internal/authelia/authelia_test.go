package authelia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateHelpers(t *testing.T) {
	if err := ValidateURL("https://auth.example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateURL("ftp://auth.example.com"); err == nil {
		t.Fatalf("expected scheme error")
	}
	if err := ValidateURL("https://user:pass@auth.example.com"); err == nil {
		t.Fatalf("expected embedded credentials error")
	}
	if err := ValidateUsername("alice_1"); err != nil {
		t.Fatalf("unexpected username error: %v", err)
	}
	if err := ValidateUsername("bad user!"); err == nil {
		t.Fatalf("expected username validation error")
	}
	if err := ValidateAccessRule(AccessRule{
		Domains:   []string{"*.example.com"},
		Policy:    "two_factor",
		Subjects:  []string{"group:admins"},
		Networks:  []string{"10.0.0.0/8"},
		Resources: []string{"^/admin"},
	}); err != nil {
		t.Fatalf("unexpected rule error: %v", err)
	}
	if err := ValidateOIDCClient(OIDCClient{
		ClientID:            "grafana",
		ClientName:          "Grafana",
		AuthorizationPolicy: "two_factor",
		ConsentMode:         "pre-configured",
		RedirectURIs:        []string{"https://grafana.example.com/login/generic_oauth"},
	}); err != nil {
		t.Fatalf("unexpected oidc client error: %v", err)
	}
}

func TestEvaluatePolicy(t *testing.T) {
	rules := []AccessRule{
		{ID: "pub", Domains: []string{"public.example.com"}, Policy: "bypass"},
		{ID: "lan", Domains: []string{"*.example.com"}, Networks: []string{"10.0.0.0/8"}, Resources: []string{"^/health$"}, Policy: "bypass"},
		{ID: "adm", Domains: []string{"admin.example.com"}, Subjects: []string{"group:admins"}, Methods: []string{"GET", "POST"}, Policy: "two_factor"},
	}

	res := EvaluatePolicy("deny", rules, PolicyCheckRequest{URL: "https://public.example.com/foo", Method: "GET"})
	if !res.Matched || res.Policy != "bypass" || res.RuleID != "pub" {
		t.Fatalf("unexpected pub match: %+v", res)
	}
	res = EvaluatePolicy("deny", rules, PolicyCheckRequest{URL: "https://app.example.com/health", IP: "10.2.3.4", Method: "GET"})
	if !res.Matched || res.RuleID != "lan" {
		t.Fatalf("unexpected lan match: %+v", res)
	}
	res = EvaluatePolicy("deny", rules, PolicyCheckRequest{URL: "https://admin.example.com/users", Username: "alice", Groups: []string{"admins"}, Method: "POST"})
	if !res.Matched || res.Policy != "two_factor" || res.RuleID != "adm" {
		t.Fatalf("unexpected admin match: %+v", res)
	}
	res = EvaluatePolicy("deny", rules, PolicyCheckRequest{URL: "https://admin.example.com/users", Username: "bob", Groups: []string{"users"}, Method: "GET"})
	if res.Matched || res.Policy != "deny" {
		t.Fatalf("expected default deny, got: %+v", res)
	}
}

func TestClientEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"OK"}`))
	})
	mux.HandleFunc("/api/health/verbose", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "ok",
			"cached": true,
			"providers": map[string]any{
				"storage": map[string]string{"status": "ok", "took": "1ms"},
			},
		})
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "OK",
			"data":   map[string]any{"username": "alice", "authentication_level": 2},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := NewClient(srv.URL, "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()
	h, err := c.CheckHealthVerbose(ctx)
	if err != nil || h.Status != "OK" || len(h.Providers) != 1 {
		t.Fatalf("CheckHealthVerbose = (%+v, %v)", h, err)
	}
	st, err := c.GetState(ctx)
	if err != nil || st.Username != "alice" || st.AuthenticationLevel != 2 {
		t.Fatalf("GetState = (%+v, %v)", st, err)
	}
}

func TestLoadYAMLFiles(t *testing.T) {
	dir := t.TempDir()
	usersPath := filepath.Join(dir, "users_database.yml")
	usersYAML := `users:
  alice:
    displayname: Alice Admin
    email: alice@example.com
    password: "$argon2id$v=19$m=65536,t=3,p=4$dummyhash"
    groups: [admins, dev]
    disabled: false
`
	if err := os.WriteFile(usersPath, []byte(usersYAML), 0o600); err != nil {
		t.Fatalf("write users file: %v", err)
	}
	users, err := LoadUsersFile(context.Background(), usersPath)
	if err != nil || len(users) != 1 || users[0].Username != "alice" || users[0].PasswordScheme != "argon2id" {
		t.Fatalf("LoadUsersFile = (%+v, %v)", users, err)
	}

	cfgPath := filepath.Join(dir, "configuration.yml")
	cfgYAML := `theme: dark
default_2fa_method: totp
access_control:
  default_policy: deny
  rules:
    - domain: [app.example.com]
      policy: two_factor
identity_providers:
  oidc:
    clients:
      - client_id: grafana
        client_name: Grafana
        authorization_policy: two_factor
        redirect_uris: [https://grafana.example.com/callback]
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("write cfg file: %v", err)
	}
	sum, err := LoadConfigSummary(context.Background(), cfgPath)
	if err != nil || sum.DefaultPolicy != "deny" || len(sum.Rules) != 1 || len(sum.OIDCClients) != 1 {
		t.Fatalf("LoadConfigSummary = (%+v, %v)", sum, err)
	}
}
