package authelia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminAPIRoutesToAdminURLWithCSRF(t *testing.T) {
	var gotCSRF string
	var createdUser string
	var loggedOut bool

	adminMux := http.NewServeMux()
	adminMux.HandleFunc("/api/admin/users", func(w http.ResponseWriter, r *http.Request) {
		gotCSRF = r.Header.Get("X-CSRF-Token")
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   []map[string]any{{"username": "alice", "email": "alice@example.com"}},
			})
		case http.MethodPost:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			createdUser, _ = body["username"].(string)
			w.WriteHeader(http.StatusCreated)
		}
	})
	adminMux.HandleFunc("/api/admin/users/alice/sessions/logout", func(w http.ResponseWriter, _ *http.Request) {
		loggedOut = true
		w.WriteHeader(http.StatusOK)
	})
	adminMux.HandleFunc("/api/admin/groups", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "OK",
			"data":   []string{"admins", "dev"},
		})
	})

	portalSrv := httptest.NewServer(http.NotFoundHandler())
	defer portalSrv.Close()
	adminSrv := httptest.NewServer(adminMux)
	defer adminSrv.Close()

	client, err := NewClient(portalSrv.URL, adminSrv.URL)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	client.SetCSRFToken("csrf-test-token")

	ctx := context.Background()
	users, err := client.AdminListUsers(ctx)
	if err != nil || len(users) != 1 || users[0].Username != "alice" {
		t.Fatalf("AdminListUsers = (%+v, %v)", users, err)
	}
	if gotCSRF != "csrf-test-token" {
		t.Fatalf("expected X-CSRF-Token forwarded, got %q", gotCSRF)
	}
	if err := client.AdminCreateUser(ctx, User{Username: "bob"}, ""); err != nil || createdUser != "bob" {
		t.Fatalf("AdminCreateUser failed: %v user=%q", err, createdUser)
	}
	if err := client.AdminLogoutUser(ctx, "alice"); err != nil || !loggedOut {
		t.Fatalf("AdminLogoutUser failed: %v loggedOut=%v", err, loggedOut)
	}
	groups, err := client.AdminListGroups(ctx)
	if err != nil || len(groups) != 2 {
		t.Fatalf("AdminListGroups = (%+v, %v)", groups, err)
	}
}
