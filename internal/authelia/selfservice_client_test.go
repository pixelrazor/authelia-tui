package authelia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSelfServiceClientFlows(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /api/user/password",
			"POST /api/user/info/2fa_method",
			"PUT /api/user/info/totp/register",
			"DELETE /api/user/info/totp",
			"PUT /api/user/info/webauthn/key-1",
			"DELETE /api/user/info/webauthn/key-1",
			"POST /api/secondfactor/duo_device",
			"DELETE /api/user/info/external-identities/link-1",
			"DELETE /api/user/info/external-identities/pending/link-2",
			"DELETE /api/user/sessions/sess-1",
			"POST /api/user/sessions/logout":
			_, _ = w.Write([]byte(`{"status":"OK"}`))
		case "GET /api/user/info/totp":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   map[string]any{"username": "alice", "issuer": "Authelia", "algorithm": "SHA1", "digits": 6, "period": 30},
			})
		case "POST /api/user/info/totp/register":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   map[string]any{"uri": "otpauth://totp/Authelia:alice?secret=JBSWY3DPEHPK3PXP&issuer=Authelia"},
			})
		case "GET /api/user/info/webauthn":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   []map[string]any{{"id": "key-1", "description": "YubiKey 5C"}},
			})
		case "GET /api/user/info/recovery-codes":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   map[string]any{"username": "alice", "total": 8, "remaining": 5},
			})
		case "POST /api/user/info/recovery-codes":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data": map[string]any{
					"total": 8,
					"codes": []string{"AAAA-1111", "BBBB-2222"},
				},
			})
		case "GET /api/secondfactor/duo_devices":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   map[string]any{"devices": []map[string]any{{"device": "phone-1"}, {"device": "tablet-1"}}},
			})
		case "GET /api/user/info/external-identities":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "OK",
				"data":   []map[string]any{{"id": "link-1", "provider": "github"}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	if err := c.ChangeOwnPassword(ctx, "old-secret", "new-secret-123"); err != nil {
		t.Fatalf("ChangeOwnPassword: %v", err)
	}
	if err := c.SetPreferred2FA(ctx, "webauthn"); err != nil {
		t.Fatalf("SetPreferred2FA: %v", err)
	}
	totpCfg, err := c.GetTOTP(ctx)
	if err != nil || totpCfg.Issuer != "Authelia" {
		t.Fatalf("GetTOTP: cfg=%+v err=%v", totpCfg, err)
	}
	uri, err := c.StartTOTPRegister(ctx)
	if err != nil || uri == "" {
		t.Fatalf("StartTOTPRegister: uri=%q err=%v", uri, err)
	}
	if err := c.FinishTOTPRegister(ctx, "123456"); err != nil {
		t.Fatalf("FinishTOTPRegister: %v", err)
	}
	if err := c.DeleteTOTP(ctx); err != nil {
		t.Fatalf("DeleteTOTP: %v", err)
	}
	keys, err := c.ListWebAuthnCredentials(ctx)
	if err != nil || len(keys) != 1 || keys[0].Description != "YubiKey 5C" {
		t.Fatalf("ListWebAuthnCredentials: %+v err=%v", keys, err)
	}
	if err := c.RenameWebAuthnCredential(ctx, "key-1", "Desk Key"); err != nil {
		t.Fatalf("RenameWebAuthnCredential: %v", err)
	}
	if err := c.DeleteWebAuthnCredential(ctx, "key-1"); err != nil {
		t.Fatalf("DeleteWebAuthnCredential: %v", err)
	}
	rc, err := c.GetRecoveryCodesStatus(ctx)
	if err != nil || rc.Remaining != 5 {
		t.Fatalf("GetRecoveryCodesStatus: %+v err=%v", rc, err)
	}
	rcNew, codes, err := c.GenerateRecoveryCodes(ctx)
	if err != nil || rcNew.Total != 8 || len(codes) != 2 {
		t.Fatalf("GenerateRecoveryCodes: st=%+v codes=%v err=%v", rcNew, codes, err)
	}
	devs, err := c.ListDuoDevices(ctx)
	if err != nil || len(devs) != 2 {
		t.Fatalf("ListDuoDevices: %v err=%v", devs, err)
	}
	if err := c.SetDuoDevice(ctx, "phone-1"); err != nil {
		t.Fatalf("SetDuoDevice: %v", err)
	}
	links, err := c.ListExternalIdentityLinks(ctx)
	if err != nil || len(links) != 1 || links[0].Provider != "github" {
		t.Fatalf("ListExternalIdentityLinks: %+v err=%v", links, err)
	}
	if err := c.DeleteExternalIdentityLink(ctx, "link-1"); err != nil {
		t.Fatalf("DeleteExternalIdentityLink: %v", err)
	}
	if err := c.CancelPendingExternalLink(ctx, "link-2"); err != nil {
		t.Fatalf("CancelPendingExternalLink: %v", err)
	}
	if err := c.RevokeOwnSession(ctx, "sess-1"); err != nil {
		t.Fatalf("RevokeOwnSession: %v", err)
	}
	if err := c.LogoutOwnSessions(ctx); err != nil {
		t.Fatalf("LogoutOwnSessions: %v", err)
	}
	if len(seen) < 18 {
		t.Fatalf("expected all 18 endpoints exercised, got %d", len(seen))
	}
}
