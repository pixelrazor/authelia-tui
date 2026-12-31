package authelia

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// ChangeOwnPassword updates the signed-in user's password via
// POST /api/user/password without logging or storing either password.
func (c *Client) ChangeOwnPassword(ctx context.Context, oldPass, newPass string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/password", map[string]string{
		"old_password": oldPass,
		"new_password": newPass,
	}, nil)
}

// SetPreferred2FA updates the signed-in user's preferred second-factor method
// via POST /api/user/info/2fa_method.
func (c *Client) SetPreferred2FA(ctx context.Context, method string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/info/2fa_method", map[string]string{
		"method": strings.TrimSpace(method),
	}, nil)
}

// GetTOTP fetches the signed-in user's TOTP metadata (excluding the shared
// secret) from GET /api/user/info/totp.
func (c *Client) GetTOTP(ctx context.Context) (TOTPConfig, error) {
	var cfg TOTPConfig
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/info/totp", nil, &cfg); err != nil {
		return TOTPConfig{}, err
	}
	return cfg, nil
}

// StartTOTPRegister initiates TOTP enrollment via
// POST /api/user/info/totp/register and returns the one-time otpauth:// URI
// (or base32 secret when no URI is supplied).
func (c *Client) StartTOTPRegister(ctx context.Context) (string, error) {
	var res struct {
		URI    string `json:"uri"`
		URL    string `json:"url"`
		Secret string `json:"secret"`
	}
	if err := c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/info/totp/register", map[string]any{}, &res); err != nil {
		return "", err
	}
	if res.URI != "" {
		return res.URI, nil
	}
	if res.URL != "" {
		return res.URL, nil
	}
	return res.Secret, nil
}

// FinishTOTPRegister confirms TOTP enrollment with a verification token via
// PUT /api/user/info/totp/register.
func (c *Client) FinishTOTPRegister(ctx context.Context, token string) error {
	return c.doPortalJSON(ctx, false, http.MethodPut, "/api/user/info/totp/register", map[string]string{
		"token": strings.TrimSpace(token),
	}, nil)
}

// DeleteTOTP removes the signed-in user's TOTP configuration via
// DELETE /api/user/info/totp.
func (c *Client) DeleteTOTP(ctx context.Context) error {
	return c.doPortalJSON(ctx, false, http.MethodDelete, "/api/user/info/totp", nil, nil)
}

// ListWebAuthnCredentials fetches registered security keys/passkeys from
// GET /api/user/info/webauthn.
func (c *Client) ListWebAuthnCredentials(ctx context.Context) ([]WebAuthnCredential, error) {
	var creds []WebAuthnCredential
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/info/webauthn", nil, &creds); err != nil {
		return nil, err
	}
	return creds, nil
}

// RenameWebAuthnCredential updates a security key's description via
// PUT /api/user/info/webauthn/{id}.
func (c *Client) RenameWebAuthnCredential(ctx context.Context, id, description string) error {
	return c.doPortalJSON(ctx, false, http.MethodPut, "/api/user/info/webauthn/"+url.PathEscape(id), map[string]string{
		"description": strings.TrimSpace(description),
	}, nil)
}

// DeleteWebAuthnCredential revokes a registered security key via
// DELETE /api/user/info/webauthn/{id}.
func (c *Client) DeleteWebAuthnCredential(ctx context.Context, id string) error {
	return c.doPortalJSON(ctx, false, http.MethodDelete, "/api/user/info/webauthn/"+url.PathEscape(id), nil, nil)
}

// GetRecoveryCodesStatus fetches one-time recovery code inventory from
// GET /api/user/info/recovery-codes.
func (c *Client) GetRecoveryCodesStatus(ctx context.Context) (RecoveryCodesStatus, error) {
	var status RecoveryCodesStatus
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/info/recovery-codes", nil, &status); err != nil {
		return RecoveryCodesStatus{}, err
	}
	return status, nil
}

// GenerateRecoveryCodes replaces existing recovery codes via
// POST /api/user/info/recovery-codes and returns the new status alongside the
// one-time plaintext codes.
func (c *Client) GenerateRecoveryCodes(ctx context.Context) (RecoveryCodesStatus, []string, error) {
	var res struct {
		Status RecoveryCodesStatus `json:"status"`
		Total  int                 `json:"total"`
		Codes  []string            `json:"codes"`
	}
	if err := c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/info/recovery-codes", map[string]any{}, &res); err != nil {
		return RecoveryCodesStatus{}, nil, err
	}
	st := res.Status
	if st.Total == 0 {
		st.Total = res.Total
		if st.Total == 0 {
			st.Total = len(res.Codes)
		}
	}
	if st.Remaining == 0 {
		st.Remaining = len(res.Codes)
	}
	return st, res.Codes, nil
}

// ListDuoDevices fetches available Duo devices from
// GET /api/secondfactor/duo_devices.
func (c *Client) ListDuoDevices(ctx context.Context) ([]string, error) {
	var res struct {
		Devices []struct {
			Device string `json:"device"`
		} `json:"devices"`
	}
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/secondfactor/duo_devices", nil, &res); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(res.Devices))
	for _, d := range res.Devices {
		if name := strings.TrimSpace(d.Device); name != "" {
			out = append(out, name)
		}
	}
	return out, nil
}

// SetDuoDevice selects the preferred Duo Push device via
// POST /api/secondfactor/duo_device.
func (c *Client) SetDuoDevice(ctx context.Context, device string) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/secondfactor/duo_device", map[string]string{
		"device": strings.TrimSpace(device),
	}, nil)
}

// ListExternalIdentityLinks fetches linked external OIDC accounts from
// GET /api/user/info/external-identities.
func (c *Client) ListExternalIdentityLinks(ctx context.Context) ([]ExternalIdentityLink, error) {
	var links []ExternalIdentityLink
	if err := c.doPortalJSON(ctx, false, http.MethodGet, "/api/user/info/external-identities", nil, &links); err != nil {
		return nil, err
	}
	return links, nil
}

// DeleteExternalIdentityLink unlinks an external identity via
// DELETE /api/user/info/external-identities/{id}.
func (c *Client) DeleteExternalIdentityLink(ctx context.Context, id string) error {
	return c.doPortalJSON(ctx, false, http.MethodDelete, "/api/user/info/external-identities/"+url.PathEscape(id), nil, nil)
}

// CancelPendingExternalLink cancels a pending external identity link request
// via DELETE /api/user/info/external-identities/pending/{id}.
func (c *Client) CancelPendingExternalLink(ctx context.Context, id string) error {
	return c.doPortalJSON(ctx, false, http.MethodDelete, "/api/user/info/external-identities/pending/"+url.PathEscape(id), nil, nil)
}

// RevokeOwnSession revokes a single active session belonging to the signed-in
// user via DELETE /api/user/sessions/{id}.
func (c *Client) RevokeOwnSession(ctx context.Context, id string) error {
	return c.doPortalJSON(ctx, false, http.MethodDelete, "/api/user/sessions/"+url.PathEscape(id), nil, nil)
}

// LogoutOwnSessions revokes all active sessions belonging to the signed-in
// user via POST /api/user/sessions/logout.
func (c *Client) LogoutOwnSessions(ctx context.Context) error {
	return c.doPortalJSON(ctx, false, http.MethodPost, "/api/user/sessions/logout", map[string]any{}, nil)
}
