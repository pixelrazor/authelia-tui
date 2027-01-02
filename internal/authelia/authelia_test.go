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

func TestLoadRealWorldAutheliaYAML(t *testing.T) {
	dir := t.TempDir()
	usersPath := filepath.Join(dir, "users_database.yml")
	if err := os.WriteFile(usersPath, []byte("users:\n  alice:\n    displayname: Alice\n    email: alice@example.com\n    groups: admins\n"), 0o600); err != nil {
		t.Fatalf("write users file: %v", err)
	}
	users, err := LoadUsersFile(context.Background(), usersPath)
	if err != nil || len(users) != 1 || len(users[0].Groups) != 1 || users[0].Groups[0] != "admins" {
		t.Fatalf("LoadUsersFile scalar group = (%+v, %v)", users, err)
	}
	cfgPath := filepath.Join(dir, "configuration.yml")
	cfgYAML := `theme: auto
authentication_backend:
  file:
    path: /nonexistent/container/path/users_database.yml
access_control:
  default_policy: two_factor
  rules:
    - domain: public.example.com
      policy: bypass
      subject: user:alice
    - domain_regex:
        - '^app[0-9]+\.example\.com$'
      policy: two_factor
      subject:
        - ['group:admins', 'group:dev']
        - 'user:bob'
      query:
        - - operator: equal
            key: mode
            value: [debug, verbose]
identity_providers:
  oidc:
    clients:
      - client_id: app
        client_name: App
        redirect_uris: https://app.example.com/cb
        scopes: openid
        grant_types: authorization_code
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("write cfg file: %v", err)
	}
	sum, err := LoadConfigSummary(context.Background(), cfgPath)
	if err != nil {
		t.Fatalf("LoadConfigSummary failed: %v", err)
	}
	if sum.UsersFilePath != usersPath {
		t.Fatalf("UsersFilePath = %q, want %q", sum.UsersFilePath, usersPath)
	}
	if len(sum.Rules) != 2 {
		t.Fatalf("len(Rules) = %d, want 2", len(sum.Rules))
	}
	if len(sum.Rules[0].Domains) != 1 || sum.Rules[0].Domains[0] != "public.example.com" {
		t.Fatalf("rule 0 domains = %v", sum.Rules[0].Domains)
	}
	if len(sum.Rules[0].Subjects) != 1 || sum.Rules[0].Subjects[0] != "user:alice" {
		t.Fatalf("rule 0 subjects = %v", sum.Rules[0].Subjects)
	}
	if len(sum.Rules[1].Domains) != 1 || sum.Rules[1].Domains[0] != `^app[0-9]+\.example\.com$` {
		t.Fatalf("rule 1 domain_regex = %v", sum.Rules[1].Domains)
	}
	if len(sum.Rules[1].Subjects) != 2 || sum.Rules[1].Subjects[0] != "group:admins & group:dev" {
		t.Fatalf("rule 1 subjects = %v", sum.Rules[1].Subjects)
	}
	if len(sum.Rules[1].Query) != 1 || sum.Rules[1].Query[0].Key != "mode" || sum.Rules[1].Query[0].Value != "debug, verbose" {
		t.Fatalf("rule 1 query = %+v", sum.Rules[1].Query)
	}
	if len(sum.OIDCClients) != 1 || len(sum.OIDCClients[0].RedirectURIs) != 1 || len(sum.OIDCClients[0].Scopes) != 1 {
		t.Fatalf("unexpected scalar oidc client: %+v", sum.OIDCClients)
	}
}

func TestLoadTemplatedSecretsConfig(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "configuration.yml")
	cfgYAML := `theme: auto
jwt_secret: {{ secret "/run/secrets/jwt_secret" }}
session:
  secret: {{ env "SESSION_SECRET" }}
notifier:
  smtp:
    password: !secret /run/secrets/smtp_password
access_control:
  default_policy: deny
  rules:
    - domain: app.example.com
      policy: two_factor
      subject: group:admins
identity_providers:
  oidc:
    jwks:
      - key: |
          {{ secret "/run/secrets/oidc_key" | mindent 10 "|" | msquote }}
    {{- if env "ENABLE_OIDC" }}
    clients:
      - client_id: grafana
        client_name: Grafana
        client_secret: {{ secret "/run/secrets/grafana_secret" }}
        public: {{ env "IS_PUBLIC" }}
        authorization_policy: two_factor
        redirect_uris:
          - https://{{ env "APP_HOST" }}/callback
        scopes: [openid, profile, email]
    {{- end }}
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("write templated cfg: %v", err)
	}
	sum, err := LoadConfigSummary(context.Background(), cfgPath)
	if err != nil {
		t.Fatalf("LoadConfigSummary templated failed: %v", err)
	}
	if !sum.Templated {
		t.Fatalf("expected Templated=true")
	}
	if len(sum.Rules) != 1 || sum.Rules[0].Policy != "two_factor" {
		t.Fatalf("unexpected rules: %+v", sum.Rules)
	}
	if len(sum.OIDCClients) != 1 {
		t.Fatalf("expected 1 OIDC client, got %+v", sum.OIDCClients)
	}
	c := sum.OIDCClients[0]
	if c.ClientID != "grafana" || !c.HasSecret || c.Public {
		t.Fatalf("unexpected OIDC client: %+v", c)
	}
	if len(c.RedirectURIs) != 1 || c.RedirectURIs[0] != "https://authelia-template/callback" {
		t.Fatalf("unexpected redirect URI: %+v", c.RedirectURIs)
	}
	foundTemplateField := false
	for _, sec := range sum.Sections {
		if sec.Name == "general" {
			for _, f := range sec.Fields {
				if f.Key == "template_filters" {
					foundTemplateField = true
				}
			}
		}
	}
	if !foundTemplateField {
		t.Fatalf("expected template_filters field in general section, got %+v", sum.Sections)
	}
}
