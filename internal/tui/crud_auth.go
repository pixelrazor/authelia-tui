package tui

import (
	"context"
	"errors"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/auth"
	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
)

func (m *App) openPasswordResetStep1(rawURL, username string) tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "url", Label: "Server URL", Placeholder: "https://auth.example.com", Value: defaultStr(rawURL, m.opts.Config.URL), Required: true, Validate: authelia.ValidateURL},
		{Key: "username", Label: "Username", Placeholder: "alice", Value: defaultStr(username, m.opts.Config.Username), Required: true, Validate: authelia.ValidateUsername},
	}
	return m.openForm("reset.step1", "Reset Password (Step 1/2)", "Send Email", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		targetURL := vals["url"]
		user := vals["username"]
		// Chain step 2 modal cleanly while sending reset request.
		_ = a.openPasswordResetStep2(targetURL)
		return func() tea.Msg {
			client, err := authelia.NewClient(targetURL, "")
			if err != nil {
				return PasswordResetDoneMsg{Gen: gen, Step: 1, URL: targetURL, Err: err}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := client.StartPasswordReset(ctx, user); err != nil {
				return PasswordResetDoneMsg{Gen: gen, Step: 1, URL: targetURL, Err: err}
			}
			return PasswordResetDoneMsg{Gen: gen, Step: 1, URL: targetURL, Summary: "Reset email requested for " + user}
		}
	})
}

func (m *App) openPasswordResetStep2(rawURL string) tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "url", Label: "Server URL", Value: rawURL, ReadOnly: true},
		{Key: "token", Label: "Reset Token", Placeholder: "token from email", Required: true},
		{Key: "password", Label: "New Password", Placeholder: "min 8 chars (hidden)", Required: true, Password: true},
		{Key: "confirm", Label: "Confirm Password", Placeholder: "repeat password", Required: true, Password: true},
	}
	cmd := m.openForm("reset.step2", "Reset Password (Step 2/2)", "Reset", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		targetURL := rawURL
		tok := vals["token"]
		pw := vals["password"]
		return func() tea.Msg {
			client, err := authelia.NewClient(targetURL, "")
			if err != nil {
				return PasswordResetDoneMsg{Gen: gen, Step: 2, Err: err}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := client.FinishPasswordReset(ctx, tok, pw); err != nil {
				return PasswordResetDoneMsg{Gen: gen, Step: 2, Err: err}
			}
			return PasswordResetDoneMsg{Gen: gen, Step: 2, Summary: "Password reset completed"}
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

func (m *App) openSecondFactorModal(pending ConnectResultMsg) tea.Cmd {
	methods := slices.Clone(pending.Available2FA)
	if len(methods) == 0 {
		methods = []string{"totp", "recovery_code", "duo"}
	}
	fields := []form.FieldSpec{
		{Key: "method", Label: "Method", Value: methods[0], Options: methods},
		{Key: "code", Label: "Code / Token", Placeholder: "6-digit TOTP or recovery code"},
	}
	return m.openForm("auth.2fa", "Two-Factor Verification", "Verify", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		client := pending.Client
		username := pending.Username
		rawURL := pending.URL
		remember := pending.Remember
		cfg := a.opts.Config
		cfgPath := a.opts.ConfigPath
		return func() tea.Msg {
			if client == nil {
				return ConnectResultMsg{Gen: gen, Err: errors.New("missing active client for 2FA verification")}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var err error
			switch vals["method"] {
			case "recovery_code":
				err = client.SubmitRecoveryCode(ctx, vals["code"])
			case "duo":
				err = client.SubmitDuoPush(ctx)
			default:
				err = client.SubmitTOTP(ctx, vals["code"])
			}
			if err != nil {
				return ConnectResultMsg{Gen: gen, Err: err}
			}
			isAdmin := false
			if info, infoErr := client.GetUserInfo(ctx); infoErr == nil && info.Administration != nil {
				isAdmin = info.Administration.UserManagement || info.Administration.GroupManagement
			}
			if cfgPath != "" {
				_ = config.SaveConnection(cfgPath, cfg, rawURL, cfg.AdminURL, username)
			}
			lb := NewLiveBackend(client, cfg.ConfigPath, cfg.UsersFile)
			lb.SetCLI(cfg.AutheliaBin)
			return ConnectResultMsg{
				Gen:      gen,
				URL:      rawURL,
				Username: username,
				Backend:  lb,
				Client:   client,
				Session:  client.ExportSession(username),
				IsAdmin:  isAdmin,
				Remember: remember,
			}
		}
	})
}

func (m *App) openElevateSessionForm() tea.Cmd {
	isAdmin := !m.selfService
	fields := []form.FieldSpec{
		{Key: "otp", Label: "Elevation OTP", Placeholder: "leave blank to send code first"},
	}
	title := "Elevate User Session"
	if isAdmin {
		title = "Elevate Admin Session"
	}
	return m.openForm("auth.elevate", title, "Continue", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		client := a.client
		otp := vals["otp"]
		return func() tea.Msg {
			if client == nil {
				return ElevationDoneMsg{Gen: gen, Elevated: true, Summary: "Demo session elevated"}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if otp == "" {
				var err error
				if isAdmin {
					err = client.StartAdminElevation(ctx)
				} else {
					err = client.StartUserElevation(ctx)
				}
				return ElevationDoneMsg{Gen: gen, Elevated: false, Summary: "Elevation OTP requested — run Elevate again with code", Err: err}
			}
			var err error
			if isAdmin {
				err = client.FinishAdminElevation(ctx, otp)
			} else {
				err = client.FinishUserElevation(ctx, otp)
			}
			return ElevationDoneMsg{Gen: gen, Elevated: err == nil, Summary: "Session elevated", Err: err}
		}
	})
}

func (m *App) logoutCmd() tea.Cmd {
	m.sessionGen++
	gen := m.sessionGen
	client := m.client
	store := m.sessionStore
	rawURL := m.opts.Config.URL
	username := m.currentUser
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if client != nil {
			_ = client.Logout(ctx)
		}
		if username != "" && rawURL != "" {
			_ = auth.ClearSession(ctx, store, rawURL, username)
		}
		return LogoutDoneMsg{Gen: gen}
	}
}
