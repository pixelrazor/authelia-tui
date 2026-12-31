// Package security adapts sessions, MFA factors (TOTP, WebAuthn, recovery
// codes), external identity links, and regulation bans into [directory.Item]
// entries for both Admin and Self-Service modes.
package security

import (
	"fmt"
	"time"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildAdminItems creates the unified Admin Security tab items covering active
// sessions, TOTP, WebAuthn/Passkeys, recovery codes, external identity links,
// and regulation bans.
func BuildAdminItems(snap authelia.Snapshot) []directory.Item {
	var items []directory.Item

	for _, s := range snap.Sessions {
		tag := "session"
		if s.Current {
			tag = "session*"
		}
		items = append(items, directory.Item{
			ID:    "session:" + s.ID,
			Label: fmt.Sprintf("[%s] %s @ %s", tag, s.Username, s.IP),
			Title: "Active Session — " + s.Username,
			Fields: []directory.Field{
				{Key: "kind", Value: "session"},
				{Key: "session_id", Value: s.ID},
				{Key: "username", Value: s.Username},
				{Key: "ip_address", Value: s.IP},
				{Key: "auth_level", Value: s.AuthLevel},
				{Key: "user_agent", Value: s.UserAgent},
				{Key: "created_at", Value: fmtTime(s.CreatedAt)},
				{Key: "last_activity", Value: fmtTime(s.LastActivity)},
			},
		})
	}
	for _, t := range snap.TOTPConfigs {
		items = append(items, directory.Item{
			ID:    "totp:" + t.Username,
			Label: fmt.Sprintf("[totp] %s (%s/%d)", t.Username, t.Algorithm, t.Digits),
			Title: "TOTP — " + t.Username,
			Fields: []directory.Field{
				{Key: "kind", Value: "totp"},
				{Key: "username", Value: t.Username},
				{Key: "issuer", Value: t.Issuer},
				{Key: "algorithm", Value: t.Algorithm},
				{Key: "digits", Value: fmt.Sprintf("%d", t.Digits)},
				{Key: "period_seconds", Value: fmt.Sprintf("%d", t.Period)},
				{Key: "created_at", Value: fmtTime(t.CreatedAt)},
			},
		})
	}
	for _, w := range snap.WebAuthn {
		items = append(items, directory.Item{
			ID:    "webauthn:" + w.ID,
			Label: fmt.Sprintf("[passkey] %s — %s", w.Username, w.Description),
			Title: "WebAuthn Credential — " + w.Description,
			Fields: []directory.Field{
				{Key: "kind", Value: "webauthn"},
				{Key: "credential_id", Value: w.ID},
				{Key: "username", Value: w.Username},
				{Key: "description", Value: w.Description},
				{Key: "attachment", Value: w.Attachment},
				{Key: "discoverable", Value: fmt.Sprintf("%t", w.Discoverable)},
				{Key: "sign_count", Value: fmt.Sprintf("%d", w.SignCount)},
				{Key: "authenticator", Value: w.Authenticator},
				{Key: "created_at", Value: fmtTime(w.CreatedAt)},
				{Key: "last_used_at", Value: fmtTime(w.LastUsedAt)},
			},
		})
	}
	for _, rc := range snap.RecoveryCodes {
		status := "healthy"
		if rc.Remaining <= 2 {
			status = "low"
		}
		items = append(items, directory.Item{
			ID:    "recovery:" + rc.Username,
			Label: fmt.Sprintf("[recovery] %s (%d/%d %s)", rc.Username, rc.Remaining, rc.Total, status),
			Title: "Recovery Codes — " + rc.Username,
			Fields: []directory.Field{
				{Key: "kind", Value: "recovery_codes"},
				{Key: "username", Value: rc.Username},
				{Key: "remaining", Value: fmt.Sprintf("%d / %d", rc.Remaining, rc.Total)},
				{Key: "status", Value: status},
				{Key: "generated_at", Value: fmtTime(rc.GeneratedAt)},
			},
		})
	}
	for _, l := range snap.ExternalLinks {
		state := "linked"
		if l.PendingLink {
			state = "pending"
		}
		items = append(items, directory.Item{
			ID:    "extlink:" + l.ID,
			Label: fmt.Sprintf("[oidc-link] %s → %s (%s)", l.Username, l.Provider, state),
			Title: "External Identity Link — " + l.Provider,
			Fields: []directory.Field{
				{Key: "kind", Value: "external_identity_link"},
				{Key: "link_id", Value: l.ID},
				{Key: "username", Value: l.Username},
				{Key: "provider", Value: l.Provider},
				{Key: "email", Value: l.Email},
				{Key: "subject", Value: l.Subject},
				{Key: "state", Value: state},
				{Key: "linked_at", Value: fmtTime(l.LinkedAt)},
			},
		})
	}
	for _, b := range snap.RegulationBans {
		items = append(items, directory.Item{
			ID:    "ban:" + b.ID,
			Label: fmt.Sprintf("[ban:%s] %s", b.Kind, b.Target),
			Title: "Regulation Ban — " + b.Target,
			Fields: []directory.Field{
				{Key: "kind", Value: "regulation_ban"},
				{Key: "ban_type", Value: b.Kind},
				{Key: "target", Value: b.Target},
				{Key: "reason", Value: b.Reason},
				{Key: "source", Value: b.Source},
				{Key: "created_at", Value: fmtTime(b.CreatedAt)},
				{Key: "expires_at", Value: fmtTime(b.ExpiresAt)},
			},
		})
	}
	return items
}

// BuildSelfAccountItems builds the Self-Service Account tab items.
func BuildSelfAccountItems(snap authelia.Snapshot) []directory.Item {
	p := snap.CurrentUser
	items := []directory.Item{
		{
			ID:    "account:profile",
			Label: p.Username + " (profile)",
			Title: "My Account — " + p.DisplayName,
			Fields: []directory.Field{
				{Key: "username", Value: p.Username},
				{Key: "display_name", Value: p.DisplayName},
				{Key: "email", Value: p.Email},
				{Key: "preferred_2fa", Value: p.Preferred2FA},
				{Key: "locale", Value: p.Locale},
				{Key: "duo_device", Value: p.DuoDeviceSelected},
				{Key: "password_policy", Value: p.PasswordPolicy},
			},
		},
	}
	for _, l := range snap.ExternalLinks {
		if l.Username != p.Username {
			continue
		}
		items = append(items, directory.Item{
			ID:    "extlink:" + l.ID,
			Label: fmt.Sprintf("[link] %s (%s)", l.Provider, l.Email),
			Title: "Linked Identity — " + l.Provider,
			Fields: []directory.Field{
				{Key: "provider", Value: l.Provider},
				{Key: "email", Value: l.Email},
				{Key: "subject", Value: l.Subject},
				{Key: "linked_at", Value: fmtTime(l.LinkedAt)},
			},
		})
	}
	return items
}

// BuildSelfMFAItems builds the Self-Service 2FA & Devices tab items.
func BuildSelfMFAItems(snap authelia.Snapshot) []directory.Item {
	user := snap.CurrentUser.Username
	var items []directory.Item
	for _, t := range snap.TOTPConfigs {
		if t.Username == user {
			items = append(items, directory.Item{
				ID:    "totp:" + t.Username,
				Label: fmt.Sprintf("[totp] %s (%s/%d)", t.Issuer, t.Algorithm, t.Digits),
				Title: "My TOTP Authenticator",
				Fields: []directory.Field{
					{Key: "issuer", Value: t.Issuer},
					{Key: "algorithm", Value: t.Algorithm},
					{Key: "digits", Value: fmt.Sprintf("%d", t.Digits)},
					{Key: "period_seconds", Value: fmt.Sprintf("%d", t.Period)},
					{Key: "created_at", Value: fmtTime(t.CreatedAt)},
				},
			})
		}
	}
	for _, w := range snap.WebAuthn {
		if w.Username == user {
			items = append(items, directory.Item{
				ID:    "webauthn:" + w.ID,
				Label: "[passkey] " + w.Description,
				Title: "Security Key — " + w.Description,
				Fields: []directory.Field{
					{Key: "description", Value: w.Description},
					{Key: "attachment", Value: w.Attachment},
					{Key: "discoverable", Value: fmt.Sprintf("%t", w.Discoverable)},
					{Key: "authenticator", Value: w.Authenticator},
					{Key: "last_used_at", Value: fmtTime(w.LastUsedAt)},
				},
			})
		}
	}
	for _, rc := range snap.RecoveryCodes {
		if rc.Username == user {
			items = append(items, directory.Item{
				ID:    "recovery:" + rc.Username,
				Label: fmt.Sprintf("[recovery] %d/%d remaining", rc.Remaining, rc.Total),
				Title: "My Recovery Codes",
				Fields: []directory.Field{
					{Key: "remaining", Value: fmt.Sprintf("%d / %d", rc.Remaining, rc.Total)},
					{Key: "generated_at", Value: fmtTime(rc.GeneratedAt)},
				},
			})
		}
	}
	return items
}

// BuildSelfSessionItems builds the Self-Service Sessions tab items.
func BuildSelfSessionItems(snap authelia.Snapshot) []directory.Item {
	user := snap.CurrentUser.Username
	var items []directory.Item
	for _, s := range snap.Sessions {
		if s.Username != user {
			continue
		}
		label := fmt.Sprintf("%s (%s)", s.IP, s.AuthLevel)
		if s.Current {
			label += " [current]"
		}
		items = append(items, directory.Item{
			ID:    "session:" + s.ID,
			Label: label,
			Title: "My Session — " + s.IP,
			Fields: []directory.Field{
				{Key: "session_id", Value: s.ID},
				{Key: "ip_address", Value: s.IP},
				{Key: "auth_level", Value: s.AuthLevel},
				{Key: "user_agent", Value: s.UserAgent},
				{Key: "created_at", Value: fmtTime(s.CreatedAt)},
				{Key: "last_activity", Value: fmtTime(s.LastActivity)},
			},
		})
	}
	return items
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.UTC().Format("2006-01-02 15:04 UTC")
}
