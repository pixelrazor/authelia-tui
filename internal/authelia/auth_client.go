package authelia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/session"
)

// PortalConfig models GET /api/configuration.
type PortalConfig struct {
	AvailableMethods       []string `json:"available_methods"`
	PasswordChangeDisabled bool     `json:"password_change_disabled"`
	PasswordResetDisabled  bool     `json:"password_reset_disabled"`
	RecoveryCodesDisabled  bool     `json:"recovery_codes_disabled"`
}

// UserInfoAdministration describes the admin feature hint returned by
// GET /api/user/info. It is a display hint only and authorizes nothing.
type UserInfoAdministration struct {
	UserManagement  bool `json:"user_management"`
	GroupManagement bool `json:"group_management"`
}

// UserInfoResponse models GET /api/user/info.
type UserInfoResponse struct {
	DisplayName      string                  `json:"display_name"`
	Emails           []string                `json:"emails"`
	Method           string                  `json:"method"`
	HasTOTP          bool                    `json:"has_totp"`
	HasWebAuthn      bool                    `json:"has_webauthn"`
	HasDuo           bool                    `json:"has_duo"`
	HasRecoveryCodes bool                    `json:"has_recovery_codes"`
	LowRecoveryCodes bool                    `json:"low_recovery_codes"`
	Administration   *UserInfoAdministration `json:"administration,omitempty"`
}

// ElevationStatus models GET /api/user/session/elevation and
// GET /api/admin/session/elevation.
type ElevationStatus struct {
	Elevated      bool `json:"elevated"`
	RequireSecond bool `json:"require_second_factor"`
	SkipSecond    bool `json:"skip_second_factor"`
	CanSkip       bool `json:"can_skip_second_factor"`
}

// OIDCDiscovery captures key metadata from /.well-known/openid-configuration.
type OIDCDiscovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JWKsURI               string `json:"jwks_uri"`
}

func (c *Client) extractCSRF(resp *http.Response) {
	for _, ck := range resp.Cookies() {
		if ck.Name == "authelia_csrf" && ck.Value != "" {
			c.SetCSRFToken(ck.Value)
		}
	}
}

func (c *Client) doPortalJSON(ctx context.Context, useAdmin bool, method, path string, body any, out any) error {
	base := c.BaseURL()
	if useAdmin && c.AdminURL() != "" {
		base = c.AdminURL()
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode portal request: %w", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return fmt.Errorf("build portal request %s %s: %w", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf := c.getCSRFToken(); csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("portal request %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	c.extractCSRF(resp)

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read portal response %s %s: %w", method, path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("portal %s %s returned status %d", method, path, resp.StatusCode)
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	var env struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err == nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return json.Unmarshal(raw, out)
}

// GetConfiguration fetches GET /api/configuration.
func (c *Client) GetConfiguration(ctx context.Context) (PortalConfig, error) {
	var cfg PortalConfig
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/configuration", nil, &cfg); err != nil {
		return PortalConfig{}, err
	}
	return cfg, nil
}

// GetUserInfo fetches GET /api/user/info.
func (c *Client) GetUserInfo(ctx context.Context) (UserInfoResponse, error) {
	var info UserInfoResponse
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/info", nil, &info); err != nil {
		return UserInfoResponse{}, err
	}
	return info, nil
}

// GetOIDCDiscovery fetches /.well-known/openid-configuration.
func (c *Client) GetOIDCDiscovery(ctx context.Context) (OIDCDiscovery, error) {
	var disc OIDCDiscovery
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/.well-known/openid-configuration", nil, &disc); err != nil {
		return OIDCDiscovery{}, err
	}
	return disc, nil
}

// SubmitTOTP verifies a TOTP code via POST /api/secondfactor/totp.
func (c *Client) SubmitTOTP(ctx context.Context, code string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/secondfactor/totp", map[string]string{
		"token": strings.TrimSpace(code),
	}, nil)
}

// SubmitRecoveryCode verifies a recovery code via POST /api/secondfactor/recovery-code.
func (c *Client) SubmitRecoveryCode(ctx context.Context, code string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/secondfactor/recovery-code", map[string]string{
		"recoveryCode": strings.TrimSpace(code),
	}, nil)
}

// SubmitDuoPush triggers a Duo Push challenge via POST /api/secondfactor/duo.
func (c *Client) SubmitDuoPush(ctx context.Context) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/secondfactor/duo", map[string]any{}, nil)
}

// Logout terminates the current portal session via POST /api/logout.
func (c *Client) Logout(ctx context.Context) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/logout", map[string]any{}, nil)
}

// StartPasswordReset sends a reset email via POST /api/reset-password/identity/start.
func (c *Client) StartPasswordReset(ctx context.Context, username string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/reset-password/identity/start", map[string]string{
		"username": strings.TrimSpace(username),
	}, nil)
}

// FinishPasswordReset completes password reset using token and newPassword.
func (c *Client) FinishPasswordReset(ctx context.Context, token, newPassword string) error {
	if err := c.doPortalJSON(ctx, false, http.MethodPost, "/api/reset-password/identity/finish", map[string]string{
		"token": strings.TrimSpace(token),
	}, nil); err != nil {
		return err
	}
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/reset-password", map[string]string{
		"password": newPassword,
	}, nil)
}

// GetAdminElevation checks GET /api/admin/session/elevation.
func (c *Client) GetAdminElevation(ctx context.Context) (ElevationStatus, error) {
	var st ElevationStatus
	if err := c.doPortalJSON(ctx, true, http.MethodGet, "/api/admin/session/elevation", nil, &st); err != nil {
		return ElevationStatus{}, err
	}
	return st, nil
}

// StartAdminElevation requests an OTP via POST /api/admin/session/elevation.
func (c *Client) StartAdminElevation(ctx context.Context) error {
	return c.doPortalJSON(ctx, true, http.MethodPost, "/api/admin/session/elevation", map[string]any{}, nil)
}

// FinishAdminElevation validates otp via PUT /api/admin/session/elevation.
func (c *Client) FinishAdminElevation(ctx context.Context, otp string) error {
	return c.doPortalJSON(ctx, true, http.MethodPut, "/api/admin/session/elevation", map[string]string{
		"value": strings.TrimSpace(otp),
	}, nil)
}

// GetUserElevation checks GET /api/user/session/elevation.
func (c *Client) GetUserElevation(ctx context.Context) (ElevationStatus, error) {
	var st ElevationStatus
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/session/elevation", nil, &st); err != nil {
		return ElevationStatus{}, err
	}
	return st, nil
}

// StartUserElevation requests an OTP via POST /api/user/session/elevation.
func (c *Client) StartUserElevation(ctx context.Context) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/session/elevation", map[string]any{}, nil)
}

// FinishUserElevation validates otp via PUT /api/user/session/elevation.
func (c *Client) FinishUserElevation(ctx context.Context, otp string) error {
	return c.doPortalJSON(ctx, false, http.MethodPut, "/api/user/session/elevation", map[string]string{
		"value": strings.TrimSpace(otp),
	}, nil)
}

// ExportSession extracts the opaque authelia_session cookie and CSRF token
// without ever storing passwords.
func (c *Client) ExportSession(username string) session.Session {
	sess := session.Session{
		URL:       c.BaseURL(),
		AdminURL:  c.AdminURL(),
		Username:  username,
		CSRFToken: c.getCSRFToken(),
	}
	u, err := url.Parse(c.BaseURL())
	if err != nil || c.httpClient.Jar == nil {
		return sess
	}
	for _, ck := range c.httpClient.Jar.Cookies(u) {
		if ck.Name == "authelia_session" {
			sess.Cookie = ck.Value
		}
		if ck.Name == "authelia_csrf" && sess.CSRFToken == "" {
			sess.CSRFToken = ck.Value
		}
	}
	return sess
}

// RestoreSession restores an opaque session cookie and CSRF token into c's
// cookie jar so returning sessions skip re-entering passwords.
func (c *Client) RestoreSession(sess session.Session) error {
	u, err := url.Parse(c.BaseURL())
	if err != nil {
		return fmt.Errorf("parse base url: %w", err)
	}
	var cookies []*http.Cookie
	if sess.Cookie != "" {
		cookies = append(cookies, &http.Cookie{Name: "authelia_session", Value: sess.Cookie, Path: "/"})
	}
	if sess.CSRFToken != "" {
		cookies = append(cookies, &http.Cookie{Name: "authelia_csrf", Value: sess.CSRFToken, Path: "/"})
		c.SetCSRFToken(sess.CSRFToken)
	}
	if c.httpClient.Jar != nil && len(cookies) > 0 {
		c.httpClient.Jar.SetCookies(u, cookies)
		if a := c.AdminURL(); a != "" {
			if au, err := url.Parse(a); err == nil {
				c.httpClient.Jar.SetCookies(au, cookies)
			}
		}
	}
	return nil
}
