package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/tui/components/contextmenu"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/palette"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/toast"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

type actionSpec struct {
	ID             string
	Key            string
	ExtraKeys      []string
	FooterLabel    string
	MenuLabel      string
	EmptyMenuLabel string
	PaletteTitle   string
	PaletteTitleFn func(App) string
	MenuGroup      int
	InContext      bool
	InEmptyMenu    bool
	InPalette      bool
	Destructive    bool
	Available      func(App) bool
	ItemVisible    func(App, directory.Item) bool
	InFooter       func(App) bool
	Run            func(*App) tea.Cmd
}

func inWorkspace(m App) bool {
	return m.mode == modeWorkspace
}

func isAdminTab(tab Tab) func(App) bool {
	return func(m App) bool {
		return inWorkspace(m) && !m.selfService && m.activeTab == tab
	}
}

func workspaceActionSpecs() []actionSpec {
	return []actionSpec{
		{
			ID: "new", Key: "n", FooterLabel: "new", MenuLabel: "New Item", EmptyMenuLabel: "New Item",
			PaletteTitle: "Create New Item (current tab)", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool {
				return inWorkspace(m) && !m.selfService && m.activeTab != TabConfig
			},
			InFooter: func(m App) bool {
				return inWorkspace(m) && !m.selfService && m.activeTab != TabConfig
			},
			Run: func(m *App) tea.Cmd {
				switch m.activeTab {
				case TabUsers:
					return m.openCreateUserForm()
				case TabGroups:
					return m.openCreateGroupForm()
				case TabRules:
					return m.openCreateRuleForm()
				case TabOIDC:
					return m.openCreateOIDCForm()
				case TabSecurity:
					return m.openAddBanForm()
				default:
					return nil
				}
			},
		},
		{
			ID: "edit", Key: "e", FooterLabel: "edit", MenuLabel: "Edit", PaletteTitle: "Edit Selected Item",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: func(m App) bool {
				if !inWorkspace(m) {
					return false
				}
				if m.selfService {
					return true
				}
				return m.activeTab == TabUsers || m.activeTab == TabRules || m.activeTab == TabOIDC || m.activeTab == TabSecurity
			},
			InFooter: func(m App) bool {
				return inWorkspace(m) && (m.selfService || m.activeTab == TabUsers || m.activeTab == TabRules || m.activeTab == TabOIDC)
			},
			Run: func(m *App) tea.Cmd {
				if m.selfService {
					return m.openEditSecurityItem()
				}
				switch m.activeTab {
				case TabUsers:
					return m.openEditUserForm()
				case TabRules:
					return m.openEditRuleForm()
				case TabOIDC:
					return m.openEditOIDCForm()
				case TabSecurity:
					return m.openEditSecurityItem()
				default:
					return nil
				}
			},
		},
		{
			ID: "groups", Key: "g", FooterLabel: "groups", MenuLabel: "Manage Groups / Members", PaletteTitle: "Manage Group Memberships",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: func(m App) bool {
				return inWorkspace(m) && !m.selfService && (m.activeTab == TabUsers || m.activeTab == TabGroups)
			},
			InFooter: func(m App) bool {
				return inWorkspace(m) && !m.selfService && (m.activeTab == TabUsers || m.activeTab == TabGroups)
			},
			Run: func(m *App) tea.Cmd {
				if m.activeTab == TabUsers {
					return m.openUserGroupsMulti()
				}
				return m.openGroupMembersMulti()
			},
		},
		{
			ID: "user.password", Key: "p", FooterLabel: "password", MenuLabel: "Set Password...", PaletteTitle: "Set Selected User Password",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabUsers),
			InFooter:  isAdminTab(TabUsers),
			Run:       func(m *App) tea.Cmd { return m.openSetUserPasswordForm() },
		},
		{
			ID: "user.reset", Key: "R", MenuLabel: "Send Password Reset", PaletteTitle: "Send Password Reset Email",
			MenuGroup: 1, InContext: true, InPalette: true,
			Available: isAdminTab(TabUsers),
			Run:       func(m *App) tea.Cmd { return m.openSendPasswordResetConfirm() },
		},
		{
			ID: "user.logout", Key: "o", MenuLabel: "Force Sign-Out Sessions", PaletteTitle: "Force Sign-Out Selected User",
			MenuGroup: 1, InContext: true, InPalette: true, Destructive: true,
			Available: isAdminTab(TabUsers),
			Run:       func(m *App) tea.Cmd { return m.logoutSelectedUser() },
		},
		{
			ID: "rule.up", Key: "K", MenuLabel: "Move Rule Up", PaletteTitle: "Move Access Rule Up",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabRules),
			Run:       func(m *App) tea.Cmd { return m.moveSelectedRule(-1) },
		},
		{
			ID: "rule.down", Key: "J", MenuLabel: "Move Rule Down", PaletteTitle: "Move Access Rule Down",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabRules),
			Run:       func(m *App) tea.Cmd { return m.moveSelectedRule(1) },
		},
		{
			ID: "rule.subjects", Key: "s", FooterLabel: "subjects", MenuLabel: "Pick Subjects...", PaletteTitle: "Pick Access Rule Subjects",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabRules),
			InFooter:  isAdminTab(TabRules),
			Run:       func(m *App) tea.Cmd { return m.openRuleSubjectsMulti() },
		},
		{
			ID: "rule.methods", Key: "m", MenuLabel: "Pick HTTP Methods...", PaletteTitle: "Pick Access Rule Methods",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabRules),
			Run:       func(m *App) tea.Cmd { return m.openRuleMethodsMulti() },
		},
		{
			ID: "oidc.secret", Key: "S", FooterLabel: "secret", MenuLabel: "Rotate Secret...", PaletteTitle: "Rotate OIDC Client Secret",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabOIDC),
			InFooter:  isAdminTab(TabOIDC),
			Run:       func(m *App) tea.Cmd { return m.openRotateOIDCSecretConfirm() },
		},
		{
			ID: "oidc.scopes", Key: "s", FooterLabel: "scopes", MenuLabel: "Edit Scopes...", PaletteTitle: "Edit OIDC Client Scopes",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabOIDC),
			InFooter:  isAdminTab(TabOIDC),
			Run:       func(m *App) tea.Cmd { return m.openOIDCScopesMulti() },
		},
		{
			ID: "oidc.grants", Key: "g", MenuLabel: "Edit Grant Types...", PaletteTitle: "Edit OIDC Client Grant Types",
			MenuGroup: 0, InContext: true, InPalette: true,
			Available: isAdminTab(TabOIDC),
			Run:       func(m *App) tea.Cmd { return m.openOIDCGrantsMulti() },
		},
		{
			ID: "policy.check", Key: "c", FooterLabel: "check", MenuLabel: "Check Policy...", EmptyMenuLabel: "Check Policy...",
			PaletteTitle: "Check Access Control Policy", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool { return inWorkspace(m) && !m.selfService },
			InFooter:  isAdminTab(TabRules),
			Run:       func(m *App) tea.Cmd { return m.openCheckPolicyForm() },
		},
		{
			ID: "config.validate", Key: "v", FooterLabel: "validate", MenuLabel: "Validate Config", EmptyMenuLabel: "Validate Config",
			PaletteTitle: "Validate Configuration", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool { return inWorkspace(m) && !m.selfService },
			InFooter:  isAdminTab(TabConfig),
			Run:       func(m *App) tea.Cmd { return m.validateConfigCmd() },
		},
		{
			ID: "health.check", Key: "H", FooterLabel: "health", MenuLabel: "Probe Health", EmptyMenuLabel: "Probe Health",
			PaletteTitle: "Run Server Health Probes", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: inWorkspace,
			InFooter:  isAdminTab(TabConfig),
			Run:       func(m *App) tea.Cmd { return m.checkHealthCmd() },
		},
		{
			ID: "self.password", Key: "p", FooterLabel: "password", MenuLabel: "Change Password...", PaletteTitle: "Change My Password",
			MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabUsers },
			InFooter:  func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabUsers },
			Run:       func(m *App) tea.Cmd { return m.openChangeOwnPasswordForm() },
		},
		{
			ID: "sec.totp_register", Key: "n", FooterLabel: "enroll totp", MenuLabel: "Register TOTP...", EmptyMenuLabel: "Register TOTP...",
			PaletteTitle: "Register TOTP Authenticator", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabGroups },
			InFooter:  func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabGroups },
			Run:       func(m *App) tea.Cmd { return m.openRegisterTOTPConfirm() },
		},
		{
			ID: "sec.totp_register_admin", Key: "A", FooterLabel: "enroll totp", MenuLabel: "Register TOTP...", EmptyMenuLabel: "Register TOTP...",
			PaletteTitle: "Register User TOTP Authenticator", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: isAdminTab(TabSecurity),
			InFooter:  isAdminTab(TabSecurity),
			Run:       func(m *App) tea.Cmd { return m.openRegisterTOTPConfirm() },
		},
		{
			ID: "self.duo_device", Key: "D", FooterLabel: "duo", MenuLabel: "Select Duo Device...", EmptyMenuLabel: "Select Duo Device...",
			PaletteTitle: "Select Preferred Duo Device", MenuGroup: 0, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: func(m App) bool {
				return inWorkspace(m) && m.selfService && (m.activeTab == TabUsers || m.activeTab == TabGroups)
			},
			InFooter: func(m App) bool {
				return inWorkspace(m) && m.selfService && (m.activeTab == TabUsers || m.activeTab == TabGroups)
			},
			Run: func(m *App) tea.Cmd { return m.openSelectDuoDeviceForm() },
		},
		{
			ID: "self.logout_all", Key: "X", FooterLabel: "sign out all", MenuLabel: "Sign Out All Sessions", EmptyMenuLabel: "Sign Out All Sessions",
			PaletteTitle: "Sign Out All My Sessions", MenuGroup: 1, InContext: true, InEmptyMenu: true, InPalette: true, Destructive: true,
			Available: func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabRules },
			InFooter:  func(m App) bool { return inWorkspace(m) && m.selfService && m.activeTab == TabRules },
			Run:       func(m *App) tea.Cmd { return m.openSignOutAllSessionsConfirm() },
		},
		{
			ID: "delete", Key: "d", FooterLabel: "delete", MenuLabel: "Delete / Revoke", PaletteTitle: "Delete / Revoke Selected Item",
			MenuGroup: 1, InContext: true, InPalette: true, Destructive: true,
			Available: func(m App) bool {
				return inWorkspace(m) && (m.selfService || m.activeTab != TabConfig)
			},
			InFooter: func(m App) bool {
				return inWorkspace(m) && (m.selfService || m.activeTab != TabConfig)
			},
			Run: func(m *App) tea.Cmd {
				if m.selfService {
					return m.openDeleteSecurityItem()
				}
				switch m.activeTab {
				case TabUsers:
					return m.openDeleteUserConfirm()
				case TabGroups:
					return m.openDeleteGroupConfirm()
				case TabRules:
					return m.openDeleteRuleConfirm()
				case TabOIDC:
					return m.openDeleteOIDCConfirm()
				case TabSecurity:
					return m.openDeleteSecurityItem()
				default:
					return nil
				}
			},
		},
		{
			ID: "filter", Key: "/", FooterLabel: "filter", PaletteTitle: "Filter Current List",
			InPalette: true, Available: inWorkspace, InFooter: inWorkspace,
			Run: func(m *App) tea.Cmd { return m.filter.Activate() },
		},
		{
			ID: "refresh", Key: "r", FooterLabel: "refresh", MenuLabel: "Refresh", EmptyMenuLabel: "Refresh",
			PaletteTitle: "Refresh Data", MenuGroup: 1, InContext: true, InEmptyMenu: true, InPalette: true,
			Available: inWorkspace,
			Run: func(m *App) tea.Cmd {
				m.statusMsg = "Refreshing..."
				return m.loadSnapshotCmd()
			},
		},
		{
			ID: "mode.selfservice",
			PaletteTitleFn: func(m App) string {
				if m.selfService {
					return "Switch to Admin Workspace"
				}
				return "Preview Self-Service User Dashboard"
			},
			InPalette: true,
			Available: inWorkspace,
			Run: func(m *App) tea.Cmd {
				m.selfService = !m.selfService
				m.activeTab = 0
				m.rebuildViewItems()
				label := "Admin Workspace (6 tabs)"
				if m.selfService {
					label = "Self-Service Dashboard (3 tabs)"
				}
				return m.toast.Show("Switched to "+label, toast.KindInfo, 0)
			},
		},
		{
			ID: "logs.toggle", Key: "~",
			PaletteTitleFn: func(m App) string {
				if m.logDrawer.IsOpen() {
					return "Hide Debug Log Drawer"
				}
				return "Show Debug Log Drawer"
			},
			InPalette: true, Available: inWorkspace,
			Run: func(m *App) tea.Cmd { m.logDrawer.Toggle(); return nil },
		},
		{
			ID: "logs.clear", PaletteTitle: "Clear Debug Logs",
			InPalette: true,
			Available: func(m App) bool { return inWorkspace(m) && m.logDrawer.IsOpen() },
			Run:       func(m *App) tea.Cmd { m.logDrawer.Clear(); return nil },
		},
		{
			ID: "palette", Key: "ctrl+p", ExtraKeys: []string{":"}, FooterLabel: "palette",
			Available: inWorkspace, InFooter: inWorkspace,
			Run: func(m *App) tea.Cmd { return m.openCommandPalette() },
		},
		{
			ID: "theme.picker", Key: "T", FooterLabel: "themes", PaletteTitle: "Open Theme Picker",
			InPalette: true, Available: func(App) bool { return true }, InFooter: inWorkspace,
			Run: func(m *App) tea.Cmd { m.openThemePicker(); return nil },
		},
		{
			ID: "theme.cycle", Key: "t", PaletteTitle: "Cycle Next Theme",
			InPalette: true, Available: inWorkspace,
			Run: func(m *App) tea.Cmd {
				next := m.opts.Registry.Next(m.themeName)
				m.applyTheme(next)
				return tea.Batch(m.persistThemeCmd(next.Name), m.toast.Show("Theme: "+next.DisplayName, toast.KindInfo, 0))
			},
		},
		{
			ID: "auth.elevate", Key: "E", PaletteTitle: "Elevate Session (OTP / Reauth)",
			InPalette: true, Available: inWorkspace,
			Run: func(m *App) tea.Cmd { return m.openElevateSessionForm() },
		},
		{
			ID: "profile.save", PaletteTitle: "Save Server Profile...",
			InPalette: true, Available: inWorkspace,
			Run: func(m *App) tea.Cmd { return m.openSaveProfileForm() },
		},
		{
			ID: "profile.delete", PaletteTitle: "Delete Server Profile...",
			InPalette: true, Available: func(m App) bool { return inWorkspace(m) && len(m.opts.Config.Profiles) > 0 },
			Run: func(m *App) tea.Cmd { return m.openDeleteProfileFlow() },
		},
		{
			ID: "logout", Key: "L", PaletteTitle: "Sign Out / Switch Server",
			InPalette: true, Available: inWorkspace,
			Run: func(m *App) tea.Cmd {
				m.openConfirm("logout", "Return to Connect screen?", "Clear current workspace session and switch servers.", func(a *App, confirmed bool) tea.Cmd {
					if !confirmed {
						return nil
					}
					return a.logoutCmd()
				})
				return nil
			},
		},
		{
			ID: "help.toggle", Key: "?", FooterLabel: "help",
			Available: inWorkspace, InFooter: inWorkspace,
			Run: func(m *App) tea.Cmd { m.help.ShowAll = !m.help.ShowAll; return nil },
		},
		{
			ID: "quit", Key: "q", ExtraKeys: []string{"ctrl+c"}, FooterLabel: "quit", PaletteTitle: "Quit authelia-tui",
			InPalette: true, Available: func(App) bool { return true }, InFooter: inWorkspace,
			Run: func(*App) tea.Cmd { return tea.Quit },
		},
	}
}

func (m App) footerActions() []footerAction {
	specs := workspaceActionSpecs()
	out := make([]footerAction, 0, 12)
	for _, spec := range specs {
		if spec.InFooter != nil && spec.InFooter(m) && spec.FooterLabel != "" {
			out = append(out, footerAction{
				ID:          spec.ID,
				Key:         spec.Key,
				Label:       spec.FooterLabel,
				Destructive: spec.Destructive,
			})
		}
	}
	return out
}

func (m App) contextMenuItems(hasItem bool, item directory.Item) []contextmenu.Item {
	specs := workspaceActionSpecs()
	var group0, group1 []contextmenu.Item
	for _, spec := range specs {
		if spec.Available != nil && !spec.Available(m) {
			continue
		}
		if hasItem {
			if !spec.InContext {
				continue
			}
			if spec.ItemVisible != nil && !spec.ItemVisible(m, item) {
				continue
			}
		} else if !spec.InEmptyMenu {
			continue
		}
		label := spec.MenuLabel
		if !hasItem && spec.EmptyMenuLabel != "" {
			label = spec.EmptyMenuLabel
		}
		entry := contextmenu.Item{
			ID:          spec.ID,
			Label:       label,
			Shortcut:    spec.Key,
			Destructive: spec.Destructive,
		}
		if spec.MenuGroup == 0 {
			group0 = append(group0, entry)
		} else {
			group1 = append(group1, entry)
		}
	}
	if len(group0) == 0 {
		return group1
	}
	if len(group1) == 0 {
		return group0
	}
	out := make([]contextmenu.Item, 0, len(group0)+1+len(group1))
	out = append(out, group0...)
	out = append(out, contextmenu.Item{Separator: true})
	out = append(out, group1...)
	return out
}

func (m App) paletteCommands() []palette.Command {
	specs := workspaceActionSpecs()
	cmds := make([]palette.Command, 0, len(specs)+len(m.opts.Config.Profiles))
	for _, spec := range specs {
		if !spec.InPalette {
			continue
		}
		if spec.Available != nil && !spec.Available(m) {
			continue
		}
		title := spec.PaletteTitle
		if spec.PaletteTitleFn != nil {
			title = spec.PaletteTitleFn(m)
		}
		cmds = append(cmds, palette.Command{
			ID:       spec.ID,
			Title:    title,
			Shortcut: spec.Key,
		})
	}
	for _, name := range m.opts.Config.ProfileNames() {
		prof := m.opts.Config.Profiles[name]
		title := "Switch Profile: " + name
		if name == m.opts.Config.ActiveProfile {
			title += " (active)"
		}
		cmds = append(cmds, palette.Command{
			ID:          "profile:" + name,
			Title:       title,
			Description: fmt.Sprintf("%s (%s)", prof.URL, prof.Username),
		})
	}
	return cmds
}

func (m *App) executeCommand(id string) tea.Cmd {
	if name, ok := strings.CutPrefix(id, "profile:"); ok {
		return m.switchProfile(name)
	}
	for _, spec := range workspaceActionSpecs() {
		if spec.ID == id && spec.Run != nil {
			return spec.Run(m)
		}
	}
	return nil
}

func (m *App) matchWorkspaceAction(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	pressed := msg.String()
	for _, spec := range workspaceActionSpecs() {
		if spec.Run == nil {
			continue
		}
		if spec.Available != nil && !spec.Available(*m) {
			continue
		}
		if pressed == spec.Key {
			return spec.Run(m), true
		}
		for _, extra := range spec.ExtraKeys {
			if pressed == extra {
				return spec.Run(m), true
			}
		}
	}
	return nil, false
}
