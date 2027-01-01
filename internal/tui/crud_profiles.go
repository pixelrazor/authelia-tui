package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/toast"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/login"
)

func optionalURLValidate(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return authelia.ValidateURL(raw)
}

func (m *App) switchProfile(name string) tea.Cmd {
	if err := m.opts.Config.SelectProfile(name); err != nil {
		return m.toast.Show(err.Error(), toast.KindError, 0)
	}
	m.sessionGen++
	m.client = nil
	m.currentUser = ""
	m.selfService = false
	m.opts.Demo = false

	cfg := m.opts.Config
	var persistCmd tea.Cmd
	if m.opts.ConfigPath != "" {
		path := m.opts.ConfigPath
		persistCmd = func() tea.Msg {
			err := config.SaveActiveProfile(path, cfg, name)
			return profileSavedMsg{Name: name, Action: "switch", Err: err}
		}
	}

	if cfg.ConfigPath != "" || cfg.UsersFile != "" {
		var client *authelia.Client
		if cfg.URL != "" {
			client, _ = authelia.NewClient(cfg.URL, cfg.AdminURL)
		}
		lb := NewLiveBackend(client, cfg.ConfigPath, cfg.UsersFile)
		lb.SetCLI(cfg.AutheliaBin)
		m.backend = lb
		m.mode = modeWorkspace
		m.activeTab = TabUsers
		m.statusMsg = "Profile: " + name
		return tea.Batch(persistCmd, m.loadSnapshotCmd(), m.toast.Show("Switched profile to "+name, toast.KindInfo, 0))
	}

	m.mode = modeLogin
	m.loginView = login.New(login.Options{
		URL:           cfg.URL,
		Username:      cfg.Username,
		StoragePolicy: m.sessionStore.Policy(),
		Styles:        m.styles,
	})
	m.statusMsg = "Profile: " + name
	return tea.Batch(persistCmd, m.loginView.Focus(), m.toast.Show("Switched profile to "+name, toast.KindInfo, 0))
}

func (m *App) openSaveProfileForm() tea.Cmd {
	cfg := m.opts.Config
	fields := []form.FieldSpec{
		{Key: "name", Label: "Profile Name", Placeholder: "prod", Value: cfg.ActiveProfile, Required: true},
		{Key: "url", Label: "Portal URL", Placeholder: "https://auth.example.com", Value: cfg.URL, Validate: optionalURLValidate},
		{Key: "admin_url", Label: "Admin URL", Placeholder: "optional separate admin listener", Value: cfg.AdminURL, Validate: optionalURLValidate},
		{Key: "config_path", Label: "Config YAML", Placeholder: "/etc/authelia/configuration.yml", Value: cfg.ConfigPath},
		{Key: "users_file", Label: "Users YAML", Placeholder: "/etc/authelia/users_database.yml", Value: cfg.UsersFile},
		{Key: "username", Label: "Username", Placeholder: "alice", Value: cfg.Username},
	}
	cmd := m.openForm("profile.save", "Save Server Profile", "Save", fields, func(a *App, vals map[string]string) tea.Cmd {
		name := strings.TrimSpace(vals["name"])
		prof := config.Profile{
			URL:        strings.TrimSpace(vals["url"]),
			AdminURL:   strings.TrimSpace(vals["admin_url"]),
			ConfigPath: strings.TrimSpace(vals["config_path"]),
			UsersFile:  strings.TrimSpace(vals["users_file"]),
			Username:   strings.TrimSpace(vals["username"]),
		}
		if a.opts.Config.Profiles == nil {
			a.opts.Config.Profiles = make(map[string]config.Profile)
		}
		a.opts.Config.Profiles[name] = prof
		var persistCmd tea.Cmd
		if a.opts.ConfigPath != "" {
			path := a.opts.ConfigPath
			fallback := a.opts.Config
			persistCmd = func() tea.Msg {
				err := config.SaveProfile(path, fallback, name, prof)
				return profileSavedMsg{Name: name, Action: "save", Err: err}
			}
		}
		return tea.Batch(persistCmd, a.toast.Show("Saved profile "+name, toast.KindInfo, 0))
	})
	m.form.SetFormValidator(func(vals map[string]string) error {
		if strings.TrimSpace(vals["name"]) == "" {
			return errors.New("profile name must not be empty")
		}
		if strings.TrimSpace(vals["url"]) == "" &&
			strings.TrimSpace(vals["config_path"]) == "" &&
			strings.TrimSpace(vals["users_file"]) == "" {
			return errors.New("provide a Portal URL, Config YAML, or Users YAML path")
		}
		return nil
	})
	return cmd
}

func (m *App) openDeleteProfileFlow() tea.Cmd {
	names := m.opts.Config.ProfileNames()
	if len(names) == 0 {
		return m.toast.Show("No saved profiles to delete", toast.KindInfo, 0)
	}
	if active := m.opts.Config.ActiveProfile; active != "" {
		if _, ok := m.opts.Config.Profiles[active]; ok {
			m.openDeleteProfileConfirm(active)
			return nil
		}
	}
	fields := []form.FieldSpec{
		{Key: "name", Label: "Profile", Value: names[0], Options: names, Required: true},
	}
	return m.openForm("profile.delete.pick", "Delete Server Profile", "Continue", fields, func(a *App, vals map[string]string) tea.Cmd {
		a.openDeleteProfileConfirm(strings.TrimSpace(vals["name"]))
		return nil
	})
}

func (m *App) openDeleteProfileConfirm(name string) {
	m.openConfirm("profile.delete", "Delete profile "+name+"?", "Remove saved profile "+name+" from config.json (sessions are unaffected).", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		if a.opts.Config.Profiles != nil {
			delete(a.opts.Config.Profiles, name)
		}
		if a.opts.Config.ActiveProfile == name {
			a.opts.Config.ActiveProfile = ""
		}
		var persistCmd tea.Cmd
		if a.opts.ConfigPath != "" {
			path := a.opts.ConfigPath
			fallback := a.opts.Config
			persistCmd = func() tea.Msg {
				err := config.DeleteProfile(path, fallback, name)
				return profileSavedMsg{Name: name, Action: "delete", Err: err}
			}
		}
		return tea.Batch(persistCmd, a.toast.Show("Deleted profile "+name, toast.KindInfo, 0))
	})
}
