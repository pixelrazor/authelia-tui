// Package tui implements the Bubble Tea v2 terminal user interface for
// authelia-tui using the Elm Architecture, a uniform [Backend] contract,
// reverse z-order mouse hit-testing, and single-active-overlay coordination.
package tui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/log/v2"

	"github.com/pixelrazor/authelia-tui/internal/auth"
	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/logging"
	"github.com/pixelrazor/authelia-tui/internal/session"
	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/confirm"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/contextmenu"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/filter"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/logdrawer"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/palette"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/themepicker"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/toast"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/configview"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/groups"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/login"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/oidc"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/rules"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/security"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/users"
)

type appMode int

const (
	modeLogin appMode = iota
	modeWorkspace
)

// Tab identifies an active workspace tab.
type Tab int

const (
	// TabUsers lists users (or Account in Self-Service mode).
	TabUsers Tab = iota
	// TabGroups lists groups (or 2FA & Devices in Self-Service mode).
	TabGroups
	// TabRules lists access control rules (or Sessions in Self-Service mode).
	TabRules
	// TabOIDC lists registered OIDC clients.
	TabOIDC
	// TabSecurity lists sessions, MFA factors, external links, and bans.
	TabSecurity
	// TabConfig lists configuration sections, health probes, and validation.
	TabConfig
)

func adminTabs() []Tab {
	return []Tab{TabUsers, TabGroups, TabRules, TabOIDC, TabSecurity, TabConfig}
}

func selfTabs() []Tab {
	return []Tab{TabUsers, TabGroups, TabRules}
}

func (t Tab) label(selfService bool) string {
	if selfService {
		switch t {
		case TabUsers:
			return "Account"
		case TabGroups:
			return "2FA & Devices"
		case TabRules:
			return "Sessions"
		default:
			return "Account"
		}
	}
	switch t {
	case TabUsers:
		return "Users"
	case TabGroups:
		return "Groups"
	case TabRules:
		return "Rules"
	case TabOIDC:
		return "OIDC"
	case TabSecurity:
		return "Security"
	case TabConfig:
		return "Config"
	default:
		return "Users"
	}
}

// Options configures a new root [App] model.
type Options struct {
	Version    string
	Config     config.Config
	ConfigPath string
	CacheDir   string
	Registry   *theme.Registry
	Logger     *log.Logger
	LogRing    *logging.RingBuffer
	Demo       bool
	Backend    Backend
	NoProbe    bool
}

// App is the thin root [tea.Model] coordinating mode switching, overlays,
// hit-zones, theming, async backend calls, and split-pane layout.
type App struct {
	opts         Options
	backend      Backend
	client       *authelia.Client
	currentUser  string
	sessionStore session.Store
	sessionGen   uint64

	mode        appMode
	selfService bool
	activeTab   Tab
	width       int
	height      int
	isDark      bool
	mouseOn     bool
	splitRatio  float64
	draggingDiv bool
	hoveredZone string
	statusMsg   string
	errMsg      string
	pendingSel  string

	themeName   string
	activeTheme theme.Theme
	pickerSaved string
	styles      theme.Styles
	keys        KeyMap
	help        help.Model
	zones       *layout.Registry

	snap authelia.Snapshot

	loginView   login.Model
	dir         directory.Model
	filter      filter.Model
	toast       toast.Model
	logDrawer   logdrawer.Model
	confirm     confirm.Model
	form        form.Model
	multi       multiselect.Model
	palette     palette.Model
	picker      themepicker.Model
	contextMenu contextmenu.Model

	activeOverlay overlayKind
	onConfirm     func(*App, bool) tea.Cmd
	onConfirmID   string
	onFormSubmit  func(*App, map[string]string) tea.Cmd
	onFormID      string
	onMultiSubmit func(*App, multiselect.SubmitMsg) tea.Cmd
	onMultiID     string
}

// New constructs a new root [App] from opts.
func New(opts Options) App {
	if opts.Registry == nil {
		opts.Registry = theme.NewRegistry()
	}
	if opts.Version == "" {
		opts.Version = "dev"
	}
	if opts.Logger == nil {
		opts.Logger, _, _ = logging.NewTUI(logging.Options{})
	}
	themePref := opts.Config.Theme
	if themePref == "" {
		themePref = config.DefaultTheme
	}
	th := opts.Registry.Resolve(themePref, true)
	styles := theme.BuildStyles(th)

	policy, err := session.ParsePolicy(opts.Config.TokenStorage)
	if err != nil {
		policy = session.PolicyKeyring
	}

	b := opts.Backend
	mode := modeLogin
	if opts.Demo {
		if b == nil {
			b = NewDemoBackend()
		}
		mode = modeWorkspace
	} else if b == nil {
		var client *authelia.Client
		if opts.Config.URL != "" {
			client, _ = authelia.NewClient(opts.Config.URL, opts.Config.AdminURL)
		}
		lb := NewLiveBackend(client, opts.Config.ConfigPath, opts.Config.UsersFile)
		lb.SetCLI(opts.Config.AutheliaBin)
		b = lb
		if opts.Config.ConfigPath != "" || opts.Config.UsersFile != "" {
			mode = modeWorkspace
		}
	}

	h := help.New()
	h.Styles = styles.Help
	h.SetWidth(80)

	app := App{
		opts:         opts,
		backend:      b,
		sessionStore: session.NewMemoryStore(),
		mode:         mode,
		activeTab:    TabUsers,
		width:        100,
		height:       30,
		isDark:       true,
		mouseOn:      opts.Config.MouseEnabled(),
		splitRatio:   0.36,
		themeName:    th.Name,
		activeTheme:  th,
		styles:       styles,
		keys:         DefaultKeyMap(),
		help:         h,
		zones:        layout.NewRegistry(),
		loginView: login.New(login.Options{
			URL:           opts.Config.URL,
			Username:      opts.Config.Username,
			StoragePolicy: policy,
			Styles:        styles,
		}),
		dir:         directory.New("Users", "No items match.", styles),
		filter:      filter.New(styles),
		toast:       toast.New(styles),
		logDrawer:   logdrawer.New(opts.LogRing, styles),
		confirm:     confirm.New(styles),
		form:        form.New(styles),
		multi:       multiselect.New(styles),
		palette:     palette.New(styles),
		picker:      themepicker.New(opts.Registry, styles),
		contextMenu: contextmenu.New(styles),
		statusMsg:   "Ready",
	}
	if opts.Demo {
		app.statusMsg = "Demo mode — realistic Authelia dataset (no server required)"
	}
	return app
}

// Init requests terminal background color detection, probes the OS keyring
// asynchronously (with a short timeout), and loads initial workspace data.
func (m App) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor}
	yamlOnly := m.opts.Config.URL == "" && (m.opts.Config.ConfigPath != "" || m.opts.Config.UsersFile != "") && !m.opts.Demo
	if !m.opts.NoProbe && !yamlOnly {
		cmds = append(cmds, m.probeStorageCmd())
	}
	if m.mode == modeWorkspace {
		cmds = append(cmds, m.loadSnapshotCmd())
	} else {
		cmds = append(cmds, m.loginView.Focus())
	}
	return tea.Batch(cmds...)
}

func (m App) probeStorageCmd() tea.Cmd {
	policy, err := session.ParsePolicy(m.opts.Config.TokenStorage)
	if err != nil {
		policy = session.PolicyKeyring
	}
	cacheDir := m.opts.CacheDir
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		st, ok, hint := auth.ProbeStorage(ctx, policy, cacheDir)
		return KeyringProbeResultMsg{Store: st, KeyringOK: ok, Hint: hint}
	}
}

func (m App) loadSnapshotCmd() tea.Cmd {
	gen := m.sessionGen
	b := m.backend
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := b.Snapshot(ctx)
		return SnapshotLoadedMsg{Gen: gen, Snapshot: snap, Err: err}
	}
}

func (m App) persistThemeCmd(name string) tea.Cmd {
	if m.opts.ConfigPath == "" {
		return nil
	}
	path := m.opts.ConfigPath
	fallback := m.opts.Config
	return func() tea.Msg {
		err := config.SaveTheme(path, fallback, name)
		return themeSavedMsg{Name: name, Err: err}
	}
}

func (m App) persistStorageCmd(policy session.Policy) tea.Cmd {
	if m.opts.ConfigPath == "" {
		return nil
	}
	path := m.opts.ConfigPath
	fallback := m.opts.Config
	return func() tea.Msg {
		err := config.SaveTokenStorage(path, fallback, string(policy), true)
		return storageSavedMsg{Policy: policy, Err: err}
	}
}

func (m *App) applyTheme(th theme.Theme) {
	m.activeTheme = th
	m.themeName = th.Name
	m.styles = theme.BuildStyles(th)
	m.help.Styles = m.styles.Help
	m.loginView.SetStyles(m.styles)
	m.dir.SetStyles(m.styles)
	m.filter.SetStyles(m.styles)
	m.toast.SetStyles(m.styles)
	m.logDrawer.SetStyles(m.styles)
	m.confirm.SetStyles(m.styles)
	m.form.SetStyles(m.styles)
	m.multi.SetStyles(m.styles)
	m.palette.SetStyles(m.styles)
	m.picker.SetStyles(m.styles)
	m.contextMenu.SetStyles(m.styles)
}

func (m *App) rebuildViewItems() {
	var all []directory.Item
	title := ""
	empty := "No matching items."

	if m.selfService {
		switch m.activeTab {
		case TabUsers:
			all = security.BuildSelfAccountItems(m.snap)
			title = fmt.Sprintf("My Account (%d)", len(all))
		case TabGroups:
			all = security.BuildSelfMFAItems(m.snap)
			title = fmt.Sprintf("2FA & Devices (%d)", len(all))
		case TabRules:
			all = security.BuildSelfSessionItems(m.snap)
			title = fmt.Sprintf("My Sessions (%d)", len(all))
		}
	} else {
		switch m.activeTab {
		case TabUsers:
			all = users.BuildItems(m.snap.Users, m.snap.Rules)
			title = fmt.Sprintf("Users (%d)", len(all))
		case TabGroups:
			all = groups.BuildItems(m.snap.Groups, m.snap.Rules)
			title = fmt.Sprintf("Groups (%d)", len(all))
		case TabRules:
			all = rules.BuildItems(m.snap.Rules)
			title = fmt.Sprintf("Access Control Rules (%d)", len(all))
		case TabOIDC:
			all = oidc.BuildItems(m.snap.OIDCClients)
			title = fmt.Sprintf("OIDC Clients (%d)", len(all))
		case TabSecurity:
			all = security.BuildAdminItems(m.snap)
			title = fmt.Sprintf("Security & MFA (%d)", len(all))
		case TabConfig:
			all = configview.BuildItems(m.snap)
			title = fmt.Sprintf("Config & Health (%d)", len(all))
		}
	}

	filtered := make([]directory.Item, 0, len(all))
	for _, it := range all {
		hay := make([]string, 0, 2+len(it.Fields))
		hay = append(hay, it.Label, it.Title)
		for _, f := range it.Fields {
			hay = append(hay, f.Key, f.Value)
		}
		if m.filter.Matches(hay...) {
			filtered = append(filtered, it)
		}
	}
	m.dir.SetTitle(title)
	m.dir.SetEmptyMessage(empty)
	m.dir.SetItems(filtered)
	if m.pendingSel != "" {
		m.dir.SelectByID(m.pendingSel)
		m.pendingSel = ""
	}
}

// Update routes messages, overlays, chrome controls, and sub-views cleanly.
func (m App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Always allow Ctrl+C to quit immediately regardless of open modals or filter focus.
	if kp, ok := msg.(tea.KeyPressMsg); ok && kp.String() == "ctrl+c" {
		return m, tea.Quit
	}
	// Always handle toast ticks, window resize, and background color detection.
	switch msg := msg.(type) {
	case toast.DismissMsg:
		var cmd tea.Cmd
		m.toast, cmd = m.toast.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.SetWidth(max(msg.Width-2, 20))
		return m, nil

	case tea.BackgroundColorMsg:
		m.isDark = msg.IsDark()
		if strings.EqualFold(strings.TrimSpace(m.opts.Config.Theme), "auto") || m.opts.Config.Theme == "" {
			m.applyTheme(m.opts.Registry.Resolve("auto", m.isDark))
		}
		return m, nil

	case KeyringProbeResultMsg:
		if msg.Store != nil {
			m.sessionStore = msg.Store
		}
		m.opts.Logger.Debug("storage probe completed", "policy", string(m.sessionStore.Policy()), "keyring_ok", msg.KeyringOK)
		m.loginView.SetStorageHint(m.sessionStore.Policy(), msg.Hint)
		if !msg.KeyringOK && !m.opts.Config.KeyringPrompted && !m.hasOpenModal() {
			m.opts.Config.KeyringPrompted = true
			m.openConfirm(
				"keyring.fallback",
				"OS keyring unavailable",
				"No desktop keyring responded within 2s (common on headless Linux/SSH). Store opaque session cookies in a private 0600 file under cache dir instead? Passwords are never stored.",
				func(a *App, accepted bool) tea.Cmd {
					chosen := session.PolicyNone
					label := "Kept memory-only sessions"
					if accepted {
						chosen = session.PolicyFile
						label = "Enabled private 0600 session file storage"
					}
					if st, err := session.Open(chosen, a.opts.CacheDir); err == nil {
						a.sessionStore = st
					}
					a.opts.Config.TokenStorage = string(chosen)
					a.opts.Config.KeyringPrompted = true
					return tea.Batch(a.persistStorageCmd(chosen), a.toast.Show(label, toast.KindInfo, 0))
				},
			)
			m.confirm.SetLabels("Keep memory-only", "Use 0600 file")
			m.confirm.SetLink("Docs: ", "Token storage guide", auth.DocsTokenStorageURL)
		}
		return m, nil

	case SnapshotLoadedMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("failed to load snapshot", "err", msg.Err)
			m.snap.LastValidation = []authelia.ValidationIssue{{
				Severity: "error",
				Section:  "load",
				Message:  msg.Err.Error(),
			}}
			m.rebuildViewItems()
			m.errMsg = auth.FormatError(msg.Err) + " (press ~ for logs)"
			return m, m.toast.Show(m.errMsg, toast.KindError, 0)
		}
		m.errMsg = ""
		m.snap = msg.Snapshot
		m.rebuildViewItems()
		m.opts.Logger.Debug("snapshot loaded", "users", len(m.snap.Users), "rules", len(m.snap.Rules), "oidc", len(m.snap.OIDCClients))
		return m, nil

	case MutationResultMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("mutation failed", "summary", msg.Summary, "err", msg.Err)
			m.errMsg = auth.FormatError(msg.Err)
			return m, m.toast.Show(m.errMsg, toast.KindError, 0)
		}
		m.errMsg = ""
		m.pendingSel = msg.Select
		m.statusMsg = msg.Summary
		m.opts.Logger.Info("mutation applied", "summary", msg.Summary)
		return m, tea.Batch(m.loadSnapshotCmd(), m.toast.Show(msg.Summary, toast.KindInfo, 0))

	case OIDCSecretRotatedMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("oidc secret rotation failed", "client_id", msg.ClientID, "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		m.openConfirm(
			"oidc.secret_shown",
			"New secret for "+msg.ClientID,
			"Copy this secret now — only its PBKDF2-SHA512 digest is saved and it will not be shown again:\n\n"+msg.Secret,
			func(*App, bool) tea.Cmd { return nil },
		)
		m.confirm.SetLabels("Close", "Done")
		return m, tea.Batch(m.loadSnapshotCmd(), m.toast.Show("Rotated secret for "+msg.ClientID, toast.KindInfo, 0))

	case TOTPEnrolledMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("totp enrollment failed", "username", msg.Username, "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		m.openConfirm(
			"totp.enrolled_shown",
			"TOTP enrolled for "+msg.Username,
			"Scan or import this URI now — it will not be shown again:\n\n"+msg.URI,
			func(*App, bool) tea.Cmd { return nil },
		)
		m.confirm.SetLabels("Close", "Done")
		return m, tea.Batch(m.loadSnapshotCmd(), m.toast.Show("Enrolled TOTP for "+msg.Username, toast.KindInfo, 0))

	case RecoveryCodesGeneratedMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("recovery code generation failed", "username", msg.Username, "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		body := "Save these one-time recovery codes now — they will not be shown again:\n\n" + strings.Join(msg.Codes, "\n")
		m.openConfirm(
			"recovery.codes_shown",
			"Recovery codes for "+msg.Username,
			body,
			func(*App, bool) tea.Cmd { return nil },
		)
		m.confirm.SetLabels("Close", "Done")
		return m, tea.Batch(m.loadSnapshotCmd(), m.toast.Show(fmt.Sprintf("Generated %d recovery codes for %s", len(msg.Codes), msg.Username), toast.KindInfo, 0))

	case PolicyCheckDoneMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("policy check failed", "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		summary := fmt.Sprintf("Policy: %s — %s", strings.ToUpper(msg.Result.Policy), msg.Result.Reason)
		m.statusMsg = summary
		kind := toast.KindInfo
		if msg.Result.Policy == "deny" {
			kind = toast.KindWarn
		}
		return m, m.toast.Show(summary, kind, 5*time.Second)

	case ConfigValidatedMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("config validation failed", "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		m.snap.LastValidation = msg.Issues
		m.rebuildViewItems()
		if len(msg.Issues) == 0 {
			return m, m.toast.Show("Config validation passed (0 issues)", toast.KindInfo, 0)
		}
		return m, m.toast.Show(fmt.Sprintf("Validation found %d issue(s)", len(msg.Issues)), toast.KindWarn, 0)

	case HealthCheckedMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("health check failed", "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		m.snap.Health = msg.Health
		m.rebuildViewItems()
		return m, m.toast.Show("Health status: "+msg.Health.Status, toast.KindInfo, 0)

	case ConnectResultMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		m.loginView.SetBusy(false)
		if msg.Err != nil {
			m.opts.Logger.Error("portal connect failed", "url", msg.URL, "err", msg.Err)
			m.loginView.SetError(auth.FormatError(msg.Err))
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		if msg.Needs2FA {
			return m, m.openSecondFactorModal(msg)
		}
		m.client = msg.Client
		m.currentUser = msg.Username
		m.backend = msg.Backend
		m.selfService = !msg.IsAdmin
		m.activeTab = TabUsers
		m.mode = modeWorkspace
		m.statusMsg = "Connected to " + msg.URL
		if msg.Remember && msg.Session.Cookie != "" {
			st := m.sessionStore
			sess := msg.Session
			return m, tea.Batch(
				m.loadSnapshotCmd(),
				func() tea.Msg {
					_ = auth.SaveSession(context.Background(), st, sess)
					return nil
				},
			)
		}
		return m, m.loadSnapshotCmd()

	case PasswordResetDoneMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("password reset failed", "step", msg.Step, "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		return m, m.toast.Show(msg.Summary, toast.KindInfo, 0)

	case ElevationDoneMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		if msg.Err != nil {
			m.opts.Logger.Error("session elevation failed", "err", msg.Err)
			return m, m.toast.Show(auth.FormatError(msg.Err), toast.KindError, 0)
		}
		m.snap.Server.ElevationActive = msg.Elevated
		return m, m.toast.Show(msg.Summary, toast.KindInfo, 0)

	case LogoutDoneMsg:
		if msg.Gen != m.sessionGen {
			return m, nil
		}
		m.client = nil
		m.currentUser = ""
		m.selfService = false
		m.mode = modeLogin
		m.statusMsg = "Signed out"
		return m, m.loginView.Focus()

	case storageSavedMsg:
		if msg.Err != nil {
			m.opts.Logger.Warn("failed to persist token storage preference", "err", msg.Err)
		}
		return m, nil

	case themeSavedMsg:
		if msg.Err != nil {
			m.opts.Logger.Warn("failed to persist theme preference", "err", msg.Err)
		}
		return m, nil

	case profileSavedMsg:
		if msg.Err != nil {
			m.opts.Logger.Warn("failed to persist profile update", "profile", msg.Name, "action", msg.Action, "err", msg.Err)
		}
		return m, nil

	// Typed modal completion messages.
	case confirm.ResultMsg:
		return m, m.invokeConfirm(msg.ID, msg.Confirmed)

	case form.SubmitMsg:
		return m, m.invokeFormSubmit(msg.ID, msg.Values)

	case form.CancelledMsg:
		if m.onFormID == msg.ID {
			m.onFormSubmit, m.onFormID = nil, ""
		}
		return m, nil

	case form.DirtyCancelMsg:
		if m.form.IsOpen() && m.form.ID() == msg.ID {
			m.openConfirmOverForm("form.discard", "Discard unsaved changes?", "You have edited fields in this form.", func(a *App, discard bool) tea.Cmd {
				if discard {
					a.closeAllOverlays()
					return nil
				}
				// Restore focus to the still-open dirty form.
				a.activeOverlay = overlayForm
				return nil
			})
			m.confirm.SetLabels("Keep editing", "Discard")
		}
		return m, nil

	case multiselect.SubmitMsg:
		return m, m.invokeMultiSubmit(msg)

	case multiselect.CancelledMsg:
		if m.onMultiID == msg.ID {
			m.onMultiSubmit, m.onMultiID = nil, ""
		}
		return m, nil

	case contextmenu.SelectMsg:
		return m, m.executeCommand(msg.ID)

	case contextmenu.DismissMsg:
		if msg.RetargetRightClick {
			var cmd tea.Cmd
			m.dir, cmd = m.dir.Update(tea.MouseClickMsg{X: msg.X, Y: msg.Y, Button: tea.MouseRight}, m.zones)
			return m, cmd
		}
		return m, nil

	case palette.ExecuteMsg:
		return m, m.executeCommand(msg.ID)

	case palette.CancelledMsg:
		return m, nil

	case themepicker.PreviewMsg:
		m.applyTheme(msg.Theme)
		return m, nil

	case themepicker.SelectedMsg:
		m.applyTheme(msg.Theme)
		return m, tea.Batch(m.persistThemeCmd(msg.Theme.Name), m.toast.Show("Theme: "+msg.Theme.DisplayName, toast.KindInfo, 0))

	case themepicker.CancelledMsg:
		if prev, ok := m.opts.Registry.Get(m.pickerSaved); ok {
			m.applyTheme(prev)
		}
		return m, nil

	case filter.ChangedMsg:
		m.rebuildViewItems()
		return m, nil

	case directory.ActivateMsg:
		return m, m.executeCommand("edit")

	case directory.ContextMenuMsg:
		m.openContextMenu(msg)
		return m, nil

	case login.DemoMsg:
		m.sessionGen++
		m.opts.Demo = true
		m.backend = NewDemoBackend()
		m.mode = modeWorkspace
		m.statusMsg = "Demo mode — realistic Authelia dataset"
		return m, m.loadSnapshotCmd()

	case login.ResetRequestedMsg:
		return m, m.openPasswordResetStep1(msg.URL, msg.Username)

	case login.QuitMsg:
		return m, tea.Quit

	case login.SubmitMsg:
		m.sessionGen++
		gen := m.sessionGen
		rawURL := msg.URL
		adminURL := m.opts.Config.AdminURL
		username := msg.Username
		password := msg.Password
		remember := msg.Remember
		cfgPath := m.opts.ConfigPath
		cfg := m.opts.Config
		return m, func() tea.Msg {
			client, err := authelia.NewClient(rawURL, adminURL)
			if err != nil {
				return ConnectResultMsg{Gen: gen, Err: err}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := client.Login(ctx, username, password, remember); err != nil {
				return ConnectResultMsg{Gen: gen, Err: err}
			}
			st, stErr := client.GetState(ctx)
			if stErr == nil && st.AuthenticationLevel < 2 {
				var methods []string
				if pcfg, cfgErr := client.GetConfiguration(ctx); cfgErr == nil {
					methods = pcfg.AvailableMethods
				}
				return ConnectResultMsg{
					Gen:          gen,
					URL:          rawURL,
					Username:     username,
					Client:       client,
					Needs2FA:     true,
					Available2FA: methods,
					Remember:     remember,
				}
			}
			isAdmin := false
			if info, infoErr := client.GetUserInfo(ctx); infoErr == nil && info.Administration != nil {
				isAdmin = info.Administration.UserManagement || info.Administration.GroupManagement
			}
			if cfgPath != "" {
				_ = config.SaveConnection(cfgPath, cfg, rawURL, adminURL, username)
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
	}

	// Open modals always intercept input first.
	if handled, cmd := m.dispatchActiveModal(msg); handled {
		return m, cmd
	}

	// Divider drag continuation / release.
	switch msg := msg.(type) {
	case tea.MouseReleaseMsg:
		m.draggingDiv = false
		return m, nil
	case tea.MouseMotionMsg:
		if m.draggingDiv && m.width > 1 {
			ratio := float64(msg.X) / float64(m.width-1)
			m.splitRatio = min(max(ratio, 0.22), 0.65)
			return m, nil
		}
		if m.zones != nil {
			if id, ok := m.zones.Hit(msg.X, msg.Y); ok {
				m.hoveredZone = id
			} else {
				m.hoveredZone = ""
			}
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft && m.zones != nil {
			if id, ok := m.zones.Hit(msg.X, msg.Y); ok {
				switch {
				case id == "header.theme":
					m.openThemePicker()
					return m, nil
				case id == "header.auth" && m.mode == modeWorkspace:
					return m, m.executeCommand("logout")
				case id == "pane.divider":
					m.draggingDiv = true
					return m, nil
				case strings.HasPrefix(id, "tab."):
					if idx, err := strconv.Atoi(strings.TrimPrefix(id, "tab.")); err == nil {
						tabs := m.visibleTabs()
						if idx >= 0 && idx < len(tabs) {
							m.activeTab = tabs[idx]
							m.rebuildViewItems()
							return m, nil
						}
					}
				case strings.HasPrefix(id, "footer.action."):
					return m, m.executeCommand(strings.TrimPrefix(id, "footer.action."))
				}
			}
		}
	case tea.MouseWheelMsg:
		if m.logDrawer.IsOpen() && m.zones != nil {
			if id, ok := m.zones.Hit(msg.X, msg.Y); ok && id == "drawer.logs" {
				var cmd tea.Cmd
				m.logDrawer, cmd = m.logDrawer.Update(msg, m.zones)
				return m, cmd
			}
		}
	}

	if m.mode == modeLogin {
		var cmd tea.Cmd
		m.loginView, cmd = m.loginView.Update(msg, m.zones)
		return m, cmd
	}

	if m.filter.Active() {
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		return m, cmd
	}

	if kp, ok := msg.(tea.KeyPressMsg); ok {
		if idx := tabIndexFromKey(kp.String()); idx >= 0 {
			tabs := m.visibleTabs()
			if idx < len(tabs) {
				m.activeTab = tabs[idx]
				m.rebuildViewItems()
				return m, nil
			}
		}
		switch kp.String() {
		case "left", "h":
			m.stepTab(-1)
			return m, nil
		case "right", "l":
			m.stepTab(1)
			return m, nil
		}
		if cmd, matched := m.matchWorkspaceAction(kp); matched {
			return m, cmd
		}
	}

	var cmd tea.Cmd
	m.dir, cmd = m.dir.Update(msg, m.zones)
	return m, cmd
}

func (m App) visibleTabs() []Tab {
	if m.selfService {
		return selfTabs()
	}
	return adminTabs()
}

func (m *App) stepTab(delta int) {
	tabs := m.visibleTabs()
	idx := slices.Index(tabs, m.activeTab)
	next := idx + delta
	if idx < 0 || next < 0 || next >= len(tabs) {
		return
	}
	m.activeTab = tabs[next]
	m.rebuildViewItems()
}

func tabIndexFromKey(k string) int {
	if len(k) == 1 && k[0] >= '1' && k[0] <= '6' {
		return int(k[0] - '1')
	}
	return -1
}

// View resets the hit-zone registry, paints the active screen and overlays, and
// returns a declarative [tea.View].
func (m App) View() tea.View {
	m.zones.Reset()
	w := max(m.width, 40)
	h := max(m.height, 14)

	var screen string
	if m.mode == modeLogin {
		header := m.renderHeader(w)
		footer := m.renderStatusLine(w)
		headerH := lipgloss.Height(header)
		bodyH := max(h-headerH-lipgloss.Height(footer), 6)
		body := m.loginView.View(w, bodyH, headerH, m.zones)
		screen = lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	} else {
		header := m.renderHeader(w)
		tabBar := m.renderTabBar(w)
		statusLine := m.renderStatusLine(w)
		statusH := lipgloss.Height(statusLine)

		var fullHelp string
		helpH := 1
		if m.help.ShowAll {
			fullHelp = m.styles.StatusBar.Width(w).Render(m.help.View(m.keys))
			helpH = lipgloss.Height(fullHelp)
		}
		footerH := statusH + helpH
		originY := lipgloss.Height(header) + lipgloss.Height(tabBar)
		parts := []string{header, tabBar}

		if m.filter.Active() || m.filter.Value() != "" {
			fb := m.filter.View()
			originY += lipgloss.Height(fb)
			parts = append(parts, fb)
		}

		drawerH := 0
		if m.logDrawer.IsOpen() {
			drawerH = min(9, max(h-originY-footerH-5, 4))
		}
		bodyH := max(h-originY-footerH-drawerH, 5)
		divHovered := m.hoveredZone == "pane.divider" || m.draggingDiv
		body := m.dir.View(w, bodyH, originY, m.splitRatio, divHovered, m.zones)
		parts = append(parts, body)

		if drawerH > 0 {
			parts = append(parts, m.logDrawer.View(w, drawerH, originY+bodyH, m.zones))
		}
		helpY := originY + bodyH + drawerH + statusH
		helpLine := fullHelp
		if !m.help.ShowAll {
			helpLine = m.renderFooterActions(w, helpY)
		}
		parts = append(parts, lipgloss.JoinVertical(lipgloss.Left, statusLine, helpLine))
		screen = lipgloss.JoinVertical(lipgloss.Left, parts...)
	}

	if m.activeOverlay == overlayContextMenu {
		if box, ox, oy, ok := m.contextMenu.View(w, h, m.zones); ok {
			screen = lipgloss.NewCompositor(
				lipgloss.NewLayer(screen),
				lipgloss.NewLayer(box).X(ox).Y(oy).Z(1),
			).Render()
		}
	} else if modal, ok := m.renderActiveModal(w, h); ok {
		screen = lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, modal)
	}

	v := tea.NewView(screen)
	v.AltScreen = true
	v.WindowTitle = "authelia-tui"
	if m.mouseOn {
		v.MouseMode = tea.MouseModeAllMotion
	} else {
		v.MouseMode = tea.MouseModeNone
	}
	return v
}

func (m App) renderHeader(width int) string {
	title := m.styles.Title.Render("◈ authelia-tui")
	ver := m.styles.Muted.Render(m.opts.Version)

	themeStyle := m.styles.Badge
	if m.hoveredZone == "header.theme" {
		themeStyle = m.styles.BadgeHover
	}
	themeBadge := themeStyle.Render("theme: " + m.activeTheme.DisplayName)

	authLabel := ""
	authStyle := m.styles.BadgeWarn
	if m.opts.Demo {
		authLabel = "DEMO MODE"
	} else if m.mode == modeWorkspace {
		authLabel = "CONNECTED"
		authStyle = m.styles.BadgeOK
		if m.selfService {
			authLabel = "SELF-SERVICE"
		}
	}
	var authBadge string
	if authLabel != "" {
		authBadge = authStyle.Render(authLabel)
	}

	left := lipgloss.JoinHorizontal(lipgloss.Center, title, " ", ver)
	right := themeBadge
	if authBadge != "" {
		right = lipgloss.JoinHorizontal(lipgloss.Center, themeBadge, " ", authBadge)
	}
	gap := max(width-lipgloss.Width(left)-lipgloss.Width(right)-2, 1)

	if m.zones != nil {
		tw := lipgloss.Width(themeBadge)
		rightStartX := 1 + lipgloss.Width(left) + gap
		m.zones.Register("header.theme", layout.Rect{X: rightStartX, Y: 0, W: tw, H: 1})
		if authBadge != "" {
			aw := lipgloss.Width(authBadge)
			m.zones.Register("header.auth", layout.Rect{X: rightStartX + tw + 1, Y: 0, W: aw, H: 1})
		}
	}

	return m.styles.Header.Width(width).Render(left + strings.Repeat(" ", gap) + right)
}

func (m App) renderTabBar(width int) string {
	tabs := m.visibleTabs()
	rendered := make([]string, len(tabs))
	x := 1
	for i, tab := range tabs {
		label := fmt.Sprintf("%d %s", i+1, tab.label(m.selfService))
		zoneID := fmt.Sprintf("tab.%d", i)
		style := m.styles.TabInactive
		switch {
		case tab == m.activeTab:
			style = m.styles.TabActive
		case m.hoveredZone == zoneID:
			style = m.styles.TabHover
		}
		r := style.Render(label)
		rendered[i] = r
		if m.zones != nil {
			tw := lipgloss.Width(r)
			m.zones.Register(zoneID, layout.Rect{X: x, Y: 1, W: tw, H: 1})
			x += tw
		}
	}
	return m.styles.TabBar.Width(width).Render(lipgloss.JoinHorizontal(lipgloss.Left, rendered...))
}

func singleLineTruncate(s string, maxWidth int) string {
	s = strings.Join(strings.Fields(s), " ")
	if maxWidth > 0 && lipgloss.Width(s) > maxWidth {
		runes := []rune(s)
		for len(runes) > 0 && lipgloss.Width(string(runes))+1 > maxWidth {
			runes = runes[:len(runes)-1]
		}
		return string(runes) + "…"
	}
	return s
}

func (m App) renderStatusLine(width int) string {
	avail := max(width-2, 16)
	status := singleLineTruncate(m.statusMsg, avail)
	if m.toast.Active() {
		status = m.toast.ViewWidth(avail)
	} else if m.errMsg != "" {
		badge := m.styles.BadgeErr.Render("ERROR")
		msgW := max(avail-lipgloss.Width(badge)-1, 8)
		status = badge + " " + singleLineTruncate(m.errMsg, msgW)
	}
	return m.styles.StatusBar.Width(width).MaxHeight(1).Render(status)
}
