package authelia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthClientCSRF2FAResetElevationAndSession(t *testing.T) {
	var sawCSRF string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "authelia_csrf", Value: "csrf-123", Path: "/"})
		http.SetCookie(w, &http.Cookie{Name: "authelia_session", Value: "sess-xyz", Path: "/"})
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "OK",
			"data":   map[string]any{"username": "alice", "authentication_level": 1},
		})
	})
	mux.HandleFunc("/api/secondfactor/totp", func(w http.ResponseWriter, r *http.Request) {
		sawCSRF = r.Header.Get("X-CSRF-Token")
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/user/info", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "OK",
			"data": map[string]any{
				"display_name":   "Alice",
				"administration": map[string]any{"user_management": true, "group_management": true},
			},
		})
	})
	mux.HandleFunc("/api/reset-password/identity/start", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/reset-password/identity/finish", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/reset-password", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/admin/session/elevation", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "OK", "data": map[string]any{"elevated": true}})
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/logout", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := NewClient(srv.URL, "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()
	if _, err := c.GetState(ctx); err != nil {
		t.Fatalf("GetState failed: %v", err)
	}
	// Populate CSRF cookie via doPortalJSON.
	info, err := c.GetUserInfo(ctx)
	if err != nil || info.Administration == nil || !info.Administration.UserManagement {
		t.Fatalf("GetUserInfo = (%+v, %v)", info, err)
	}
	if err := c.RestoreSession(c.ExportSession("alice")); err != nil {
		t.Fatalf("RestoreSession failed: %v", err)
	}
	if _, err := c.GetAdminElevation(ctx); err != nil {
		t.Fatalf("GetAdminElevation failed: %v", err)
	}
	if err := c.StartAdminElevation(ctx); err != nil {
		t.Fatalf("StartAdminElevation failed: %v", err)
	}
	if err := c.FinishAdminElevation(ctx, "12345678"); err != nil {
		t.Fatalf("FinishAdminElevation failed: %v", err)
	}
	if err := c.StartPasswordReset(ctx, "alice"); err != nil {
		t.Fatalf("StartPasswordReset failed: %v", err)
	}
	if err := c.FinishPasswordReset(ctx, "tok-1", "new-password-123"); err != nil {
		t.Fatalf("FinishPasswordReset failed: %v", err)
	}

	// Ensure CSRF token from cookie is forwarded on POST.
	c.SetCSRFToken("csrf-123")
	if err := c.SubmitTOTP(ctx, "123456"); err != nil || sawCSRF != "csrf-123" {
		t.Fatalf("SubmitTOTP err=%v sawCSRF=%q", err, sawCSRF)
	}
	exported := c.ExportSession("alice")
	if exported.Cookie != "sess-xyz" || exported.CSRFToken != "csrf-123" {
		t.Fatalf("unexpected exported session: %+v", exported)
	}
	if err := c.Logout(ctx); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
}
