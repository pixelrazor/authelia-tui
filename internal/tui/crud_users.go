package tui

import (
	"context"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
)

const (
	formUserCreateID    = "user.create"
	formUserEditID      = "user.edit"
	confirmUserDeleteID = "user.delete"
	multiUserGroupsID   = "user.groups"
)

func (m App) selectedUser() (authelia.User, bool) {
	item, ok := m.dir.Selected()
	if !ok || m.activeTab != TabUsers {
		return authelia.User{}, false
	}
	for _, u := range m.snap.Users {
		if u.Username == item.ID {
			return u, true
		}
	}
	return authelia.User{}, false
}

func (m *App) openCreateUserForm() tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "username", Label: "Username", Placeholder: "carol", Required: true, Validate: authelia.ValidateUsername},
		{Key: "display_name", Label: "Display Name", Placeholder: "Carol Danvers", Required: true},
		{Key: "email", Label: "Email", Placeholder: "carol@example.com", Required: true},
		{Key: "preferred_2fa", Label: "Preferred 2FA", Value: "totp", Options: []string{"totp", "webauthn", "mobile_push"}},
		{Key: "locale", Label: "Locale", Value: "en-US", Placeholder: "en-US"},
		{Key: "disabled", Label: "Disabled", Checkbox: true, Value: "false"},
	}
	return m.openForm(formUserCreateID, "New User", "Create", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		user := authelia.User{
			Username:     vals["username"],
			DisplayName:  vals["display_name"],
			Email:        vals["email"],
			Preferred2FA: vals["preferred_2fa"],
			Locale:       vals["locale"],
			Disabled:     vals["disabled"] == "true",
			PasswordSet:  false,
		}
		return func() tea.Msg {
			err := b.CreateUser(context.Background(), user)
			return MutationResultMsg{Gen: gen, Summary: "Created user " + user.Username, Err: err, Select: user.Username}
		}
	})
}

func (m *App) openEditUserForm() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	disabled := "false"
	if u.Disabled {
		disabled = "true"
	}
	fields := []form.FieldSpec{
		{Key: "username", Label: "Username", Value: u.Username, ReadOnly: true},
		{Key: "display_name", Label: "Display Name", Value: u.DisplayName, Required: true},
		{Key: "email", Label: "Email", Value: u.Email, Required: true},
		{Key: "preferred_2fa", Label: "Preferred 2FA", Value: u.Preferred2FA, Options: []string{"totp", "webauthn", "mobile_push"}},
		{Key: "locale", Label: "Locale", Value: u.Locale},
		{Key: "disabled", Label: "Disabled", Checkbox: true, Value: disabled},
	}
	target := u.Username
	return m.openForm(formUserEditID, "Edit User: "+target, "Save", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		updated := authelia.User{
			Username:     target,
			DisplayName:  vals["display_name"],
			Email:        vals["email"],
			Preferred2FA: vals["preferred_2fa"],
			Locale:       vals["locale"],
			Disabled:     vals["disabled"] == "true",
		}
		return func() tea.Msg {
			err := b.UpdateUser(context.Background(), updated)
			return MutationResultMsg{Gen: gen, Summary: "Updated user " + target, Err: err, Select: target}
		}
	})
}

func (m *App) openDeleteUserConfirm() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	target := u.Username
	m.openConfirm(confirmUserDeleteID, "Delete user "+target+"?", "Remove this account, its group memberships, and active sessions.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.DeleteUser(context.Background(), target)
			return MutationResultMsg{Gen: gen, Summary: "Deleted user " + target, Err: err}
		}
	})
	return nil
}

func (m *App) openUserGroupsMulti() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	opts := make([]multiselect.Option, 0, len(m.snap.Groups))
	for _, g := range m.snap.Groups {
		opts = append(opts, multiselect.Option{
			ID:       g.Name,
			Label:    g.Name,
			Selected: slices.Contains(u.Groups, g.Name),
		})
	}
	target := u.Username
	m.openMulti(multiUserGroupsID, "Groups for "+target, "Space to toggle, Enter to sync across Users & Groups", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		selected := slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.SetUserGroups(context.Background(), target, selected)
			return MutationResultMsg{Gen: gen, Summary: "Updated groups for " + target, Err: err, Select: target}
		}
	})
	return nil
}

func (m *App) logoutSelectedUser() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	target := u.Username
	m.openConfirm("user.logout", "Sign out "+target+"?", "Revoke all active sessions for "+target+".", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.RevokeUserSessions(context.Background(), target)
			return MutationResultMsg{Gen: gen, Summary: "Revoked sessions for " + target, Err: err}
		}
	})
	return nil
}

func (m *App) openSetUserPasswordForm() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	target := u.Username
	fields := []form.FieldSpec{
		{Key: "username", Label: "Username", Value: target, ReadOnly: true},
		{Key: "password", Label: "New Password", Placeholder: "min 8 chars (hidden)", Required: true, Password: true},
		{Key: "confirm", Label: "Confirm Password", Placeholder: "repeat password", Required: true, Password: true},
		{Key: "scheme", Label: "Hash Scheme", Value: "argon2id", Options: []string{"argon2id", "bcrypt"}},
	}
	cmd := m.openForm("user.password", "Set Password: "+target, "Set Password", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		pw := vals["password"]
		scheme := vals["scheme"]
		return func() tea.Msg {
			err := b.SetUserPassword(context.Background(), target, pw, scheme)
			return MutationResultMsg{Gen: gen, Summary: "Updated password for " + target + " (" + scheme + ")", Err: err, Select: target}
		}
	})
	m.form.SetFormValidator(func(vals map[string]string) error {
		if len(vals["password"]) < 8 {
			return errors.New("password must be at least 8 characters")
		}
		if vals["password"] != vals["confirm"] {
			return errors.New("passwords do not match")
		}
		return nil
	})
	return cmd
}

func (m *App) openSendPasswordResetConfirm() tea.Cmd {
	u, ok := m.selectedUser()
	if !ok {
		return nil
	}
	target := u.Username
	m.openConfirm("user.reset", "Send password reset to "+target+"?", "Trigger a password reset email via Authelia.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.SendPasswordReset(context.Background(), target)
			return MutationResultMsg{Gen: gen, Summary: "Sent password reset for " + target, Err: err, Select: target}
		}
	})
	return nil
}
