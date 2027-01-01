// Package users adapts [authelia.User] records into [directory.Item] entries.
package users

import (
	"fmt"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildItems converts users and matching rule counts into [directory.Item] rows.
func BuildItems(users []authelia.User, rules []authelia.AccessRule) []directory.Item {
	items := make([]directory.Item, 0, len(users))
	for _, u := range users {
		status := "active"
		suffix := ""
		if u.Disabled {
			status = "disabled"
			suffix = " [off]"
		}
		mfa := "none"
		var parts []string
		if u.HasTOTP {
			parts = append(parts, "TOTP")
		}
		if u.WebAuthnCount > 0 {
			parts = append(parts, fmt.Sprintf("WebAuthn(%d)", u.WebAuthnCount))
		}
		if len(parts) > 0 {
			mfa = strings.Join(parts, ", ")
		}
		matchCount := 0
		for _, r := range rules {
			if ruleMatchesUser(r, u) {
				matchCount++
			}
		}
		groups := strings.Join(u.Groups, ", ")
		if groups == "" {
			groups = "(none)"
		}
		passInfo := "not set"
		if u.PasswordSet {
			passInfo = "set"
			if u.PasswordScheme != "" {
				passInfo += " (" + u.PasswordScheme + ")"
			}
		}
		items = append(items, directory.Item{
			ID:    u.Username,
			Label: u.Username + suffix,
			Title: u.DisplayName + " (" + u.Username + ")",
			Fields: []directory.Field{
				{Key: "username", Value: u.Username},
				{Key: "display_name", Value: u.DisplayName},
				{Key: "email", Value: u.Email},
				{Key: "status", Value: status},
				{Key: "groups", Value: groups},
				{Key: "mfa_factors", Value: mfa},
				{Key: "preferred_2fa", Value: valueOrDash(u.Preferred2FA)},
				{Key: "locale", Value: valueOrDash(u.Locale)},
				{Key: "password_digest", Value: passInfo},
				{Key: "access_control_rules", Value: fmt.Sprintf("%d matching", matchCount)},
				{Key: "last_login", Value: valueOrDash(u.LastLogin)},
			},
		})
	}
	return items
}

func ruleMatchesUser(r authelia.AccessRule, u authelia.User) bool {
	if len(r.Subjects) == 0 {
		return true
	}
	for _, s := range r.Subjects {
		if s == "user:"+u.Username {
			return true
		}
		if after, ok := strings.CutPrefix(s, "group:"); ok {
			for _, g := range u.Groups {
				if g == after {
					return true
				}
			}
		}
	}
	return false
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
