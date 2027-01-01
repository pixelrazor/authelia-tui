package tui

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
)

func (m *App) openAddBanForm() tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "kind", Label: "Ban Type", Value: "ip", Options: []string{"ip", "user"}},
		{Key: "target", Label: "Target", Placeholder: "198.51.100.42 or username", Required: true},
		{Key: "reason", Label: "Reason", Placeholder: "Suspicious login attempts", Required: true},
	}
	return m.openForm("ban.add", "Add Regulation Ban", "Add Ban", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		ban := authelia.RegulationBan{
			Kind:   vals["kind"],
			Target: vals["target"],
			Reason: vals["reason"],
			Source: "admin",
		}
		return func() tea.Msg {
			err := b.AddBan(context.Background(), ban)
			return MutationResultMsg{Gen: gen, Summary: "Added ban for " + ban.Target, Err: err}
		}
	})
}

func (m *App) openEditSecurityItem() tea.Cmd {
	item, ok := m.dir.Selected()
	if !ok {
		return nil
	}
	if m.selfService && item.ID == "account:profile" {
		p := m.snap.CurrentUser
		fields := []form.FieldSpec{
			{Key: "username", Label: "Username", Value: p.Username, ReadOnly: true},
			{Key: "preferred_2fa", Label: "Preferred 2FA", Value: defaultStr(p.Preferred2FA, "totp"), Options: []string{"totp", "webauthn", "mobile_push"}},
			{Key: "locale", Label: "Language/Locale", Value: defaultStr(p.Locale, "en-US"), Options: []string{"en-US", "en-GB", "de-DE", "fr-FR", "ja-JP"}},
		}
		return m.openForm("self.profile", "My Account Preferences", "Save", fields, func(a *App, vals map[string]string) tea.Cmd {
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.UpdateSelfProfile(context.Background(), vals["preferred_2fa"], vals["locale"])
				return MutationResultMsg{Gen: gen, Summary: "Updated account preferences", Err: err}
			}
		})
	}
	if id, found := strings.CutPrefix(item.ID, "webauthn:"); found {
		currentDesc := ""
		for _, w := range m.snap.WebAuthn {
			if w.ID == id {
				currentDesc = w.Description
				break
			}
		}
		fields := []form.FieldSpec{
			{Key: "description", Label: "Description", Value: currentDesc, Required: true},
		}
		return m.openForm("webauthn.rename", "Rename Security Key", "Save", fields, func(a *App, vals map[string]string) tea.Cmd {
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.RenameWebAuthn(context.Background(), id, vals["description"])
				return MutationResultMsg{Gen: gen, Summary: "Renamed security key", Err: err, Select: item.ID}
			}
		})
	}
	if user, found := strings.CutPrefix(item.ID, "recovery:"); found {
		m.openConfirm("recovery.regen", "Regenerate recovery codes?", "Replace existing codes for "+user+" with 8 fresh codes.", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				_, codes, err := b.RegenerateRecoveryCodes(context.Background(), user)
				return RecoveryCodesGeneratedMsg{Gen: gen, Username: user, Codes: codes, Err: err}
			}
		})
		return nil
	}
	return nil
}

func (m *App) openDeleteSecurityItem() tea.Cmd {
	item, ok := m.dir.Selected()
	if !ok {
		return nil
	}
	switch {
	case strings.HasPrefix(item.ID, "session:"):
		id := strings.TrimPrefix(item.ID, "session:")
		m.openConfirm("sec.revoke_session", "Revoke session?", "Sign out session "+id+".", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.RevokeSession(context.Background(), id)
				return MutationResultMsg{Gen: gen, Summary: "Revoked session " + id, Err: err}
			}
		})
	case strings.HasPrefix(item.ID, "totp:"):
		user := strings.TrimPrefix(item.ID, "totp:")
		m.openConfirm("sec.delete_totp", "Delete TOTP config?", "Remove TOTP factor for "+user+".", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.DeleteTOTP(context.Background(), user)
				return MutationResultMsg{Gen: gen, Summary: "Deleted TOTP for " + user, Err: err}
			}
		})
	case strings.HasPrefix(item.ID, "webauthn:"):
		id := strings.TrimPrefix(item.ID, "webauthn:")
		m.openConfirm("sec.delete_webauthn", "Revoke security key?", "Remove WebAuthn credential "+id+".", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.DeleteWebAuthn(context.Background(), id)
				return MutationResultMsg{Gen: gen, Summary: "Revoked WebAuthn credential", Err: err}
			}
		})
	case strings.HasPrefix(item.ID, "ban:"):
		id := strings.TrimPrefix(item.ID, "ban:")
		m.openConfirm("sec.revoke_ban", "Revoke regulation ban?", "Lift ban "+id+".", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.RevokeBan(context.Background(), id)
				return MutationResultMsg{Gen: gen, Summary: "Revoked ban " + id, Err: err}
			}
		})
	case strings.HasPrefix(item.ID, "extlink:"):
		id := strings.TrimPrefix(item.ID, "extlink:")
		m.openConfirm("sec.unlink", "Unlink external identity?", "Disconnect external provider link "+id+".", func(a *App, confirmed bool) tea.Cmd {
			if !confirmed {
				return nil
			}
			gen := a.sessionGen
			b := a.backend
			return func() tea.Msg {
				err := b.UnlinkExternalIdentity(context.Background(), id)
				return MutationResultMsg{Gen: gen, Summary: "Unlinked external identity", Err: err}
			}
		})
	}
	return nil
}

func (m *App) openChangeOwnPasswordForm() tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "old_password", Label: "Current Password", Placeholder: "hidden", Required: true, Password: true},
		{Key: "new_password", Label: "New Password", Placeholder: "min 8 chars (hidden)", Required: true, Password: true},
		{Key: "confirm", Label: "Confirm Password", Placeholder: "repeat new password", Required: true, Password: true},
	}
	cmd := m.openForm("self.password", "Change My Password", "Update", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		oldPass := vals["old_password"]
		newPass := vals["new_password"]
		return func() tea.Msg {
			err := b.ChangeOwnPassword(context.Background(), oldPass, newPass)
			return MutationResultMsg{Gen: gen, Summary: "Updated account password", Err: err}
		}
	})
	m.form.SetFormValidator(func(vals map[string]string) error {
		if len(vals["new_password"]) < 8 {
			return errors.New("password must be at least 8 characters")
		}
		if vals["new_password"] != vals["confirm"] {
			return errors.New("passwords do not match")
		}
		return nil
	})
	return cmd
}

func (m *App) openRegisterTOTPConfirm() tea.Cmd {
	target := m.snap.CurrentUser.Username
	if !m.selfService {
		if item, ok := m.dir.Selected(); ok {
			if user, found := strings.CutPrefix(item.ID, "totp:"); found {
				target = user
			} else if user, found := strings.CutPrefix(item.ID, "recovery:"); found {
				target = user
			} else if user, found := strings.CutPrefix(item.ID, "session:"); found {
				for _, s := range m.snap.Sessions {
					if s.ID == user {
						target = s.Username
						break
					}
				}
			}
		}
		if target == "" && len(m.snap.Users) > 0 {
			target = m.snap.Users[0].Username
		}
	}
	if target == "" {
		return nil
	}
	m.openConfirm("sec.totp_register", "Register TOTP for "+target+"?", "Generate a new TOTP secret and display the otpauth:// URI once.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			uri, err := b.RegisterTOTP(context.Background(), target)
			return TOTPEnrolledMsg{Gen: gen, Username: target, URI: uri, Err: err}
		}
	})
	return nil
}

func (m *App) openSelectDuoDeviceForm() tea.Cmd {
	current := m.snap.CurrentUser.DuoDeviceSelected
	fields := []form.FieldSpec{
		{Key: "device", Label: "Duo Device", Placeholder: "phone-1 or tablet", Value: current, Required: true},
	}
	return m.openForm("self.duo_device", "Select Duo Device", "Save", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		device := vals["device"]
		return func() tea.Msg {
			err := b.SelectDuoDevice(context.Background(), device)
			return MutationResultMsg{Gen: gen, Summary: "Selected Duo device " + device, Err: err}
		}
	})
}

func (m *App) openSignOutAllSessionsConfirm() tea.Cmd {
	m.openConfirm("self.logout_all", "Sign out all sessions?", "Revoke every active session belonging to your account.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.SignOutAllOwnSessions(context.Background())
			return MutationResultMsg{Gen: gen, Summary: "Signed out all active sessions", Err: err}
		}
	})
	return nil
}
