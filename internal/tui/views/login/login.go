// Package login provides a concise, friendly Authelia connect and sign-in
// screen with masked password input, concise session persistence toggle, and
// one-click demo mode.
package login

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/session"
	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

const (
	fieldURL = iota
	fieldUser
	fieldPassword
	fieldRemember
	fieldSubmit
	fieldDemo
	fieldReset
	fieldQuit
	fieldCount
)

// SubmitMsg is emitted when the user submits valid connect credentials.
type SubmitMsg struct {
	URL      string
	Username string
	Password string
	Remember bool
}

// ResetRequestedMsg is emitted when the user clicks Reset Password on the login screen.
type ResetRequestedMsg struct {
	URL      string
	Username string
}

// DemoMsg is emitted when the user chooses to launch Demo Mode.
type DemoMsg struct{}

// QuitMsg is emitted when the user exits from the connect screen.
type QuitMsg struct{}

// Options configures a new login [Model].
type Options struct {
	URL           string
	Username      string
	StoragePolicy session.Policy
	StorageHint   string
	Styles        theme.Styles
}

// Model holds state for the concise connect/login view.
type Model struct {
	urlInput  textinput.Model
	userInput textinput.Model
	passInput textinput.Model

	focused       int
	hovered       string
	remember      bool
	busy          bool
	errMsg        string
	storagePolicy session.Policy
	storageHint   string
	styles        theme.Styles
}

// New constructs a login [Model] pre-filled from opts.
func New(opts Options) Model {
	if opts.StoragePolicy == "" {
		opts.StoragePolicy = session.PolicyKeyring
	}

	urlIn := textinput.New()
	urlIn.Prompt = ""
	urlIn.Placeholder = "https://auth.example.com"
	urlIn.SetValue(opts.URL)
	urlIn.SetWidth(38)
	urlIn.SetStyles(opts.Styles.TextInput)

	userIn := textinput.New()
	userIn.Prompt = ""
	userIn.Placeholder = "alice"
	userIn.SetValue(opts.Username)
	userIn.SetWidth(38)
	userIn.SetStyles(opts.Styles.TextInput)

	passIn := textinput.New()
	passIn.Prompt = ""
	passIn.Placeholder = "password (hidden)"
	passIn.EchoMode = textinput.EchoPassword
	passIn.EchoCharacter = '•'
	passIn.SetWidth(38)
	passIn.SetStyles(opts.Styles.TextInput)

	m := Model{
		urlInput:      urlIn,
		userInput:     userIn,
		passInput:     passIn,
		remember:      opts.StoragePolicy != session.PolicyNone,
		storagePolicy: opts.StoragePolicy,
		storageHint:   opts.StorageHint,
		styles:        opts.Styles,
	}
	if opts.URL != "" && opts.Username != "" {
		m.focused = fieldPassword
	} else if opts.URL != "" {
		m.focused = fieldUser
	}
	_ = m.applyFocus()
	return m
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
	m.urlInput.SetStyles(styles.TextInput)
	m.userInput.SetStyles(styles.TextInput)
	m.passInput.SetStyles(styles.TextInput)
}

// SetBusy toggles the submitting state.
func (m *Model) SetBusy(busy bool) {
	m.busy = busy
}

// SetError displays a concise inline error message.
func (m *Model) SetError(msg string) {
	m.errMsg = msg
}

// SetStorageHint updates the session storage hint shown beneath the checkbox.
func (m *Model) SetStorageHint(policy session.Policy, hint string) {
	m.storagePolicy = policy
	m.storageHint = hint
}

// Focus returns the active field cursor blink command.
func (m *Model) Focus() tea.Cmd {
	return m.applyFocus()
}

func (m *Model) applyFocus() tea.Cmd {
	m.urlInput.Blur()
	m.userInput.Blur()
	m.passInput.Blur()
	switch m.focused {
	case fieldURL:
		return m.urlInput.Focus()
	case fieldUser:
		return m.userInput.Focus()
	case fieldPassword:
		return m.passInput.Focus()
	default:
		return nil
	}
}

func (m Model) submit() (Model, tea.Cmd) {
	rawURL := strings.TrimSpace(m.urlInput.Value())
	if err := authelia.ValidateURL(rawURL); err != nil {
		m.errMsg = err.Error()
		m.focused = fieldURL
		return m, m.applyFocus()
	}
	user := strings.TrimSpace(m.userInput.Value())
	if err := authelia.ValidateUsername(user); err != nil {
		m.errMsg = err.Error()
		m.focused = fieldUser
		return m, m.applyFocus()
	}
	pass := m.passInput.Value()
	if pass == "" {
		m.errMsg = "password is required"
		m.focused = fieldPassword
		return m, m.applyFocus()
	}
	m.errMsg = ""
	m.busy = true
	rem := m.remember
	m.passInput.SetValue("")
	return m, func() tea.Msg {
		return SubmitMsg{
			URL:      rawURL,
			Username: user,
			Password: pass,
			Remember: rem,
		}
	}
}

// Update handles keyboard and mouse events on the connect screen.
func (m Model) Update(msg tea.Msg, zones *layout.Registry) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMotionMsg:
		if zones != nil {
			if id, ok := zones.Hit(msg.X, msg.Y); ok {
				m.hovered = id
			} else {
				m.hovered = ""
			}
		}
		return m, nil

	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft || zones == nil {
			return m, nil
		}
		id, ok := zones.Hit(msg.X, msg.Y)
		if !ok {
			return m, nil
		}
		switch id {
		case "login.url":
			m.focused = fieldURL
			return m, m.applyFocus()
		case "login.user":
			m.focused = fieldUser
			return m, m.applyFocus()
		case "login.password":
			m.focused = fieldPassword
			return m, m.applyFocus()
		case "login.remember":
			m.focused = fieldRemember
			m.remember = !m.remember
			return m, m.applyFocus()
		case "login.submit":
			return m.submit()
		case "login.demo":
			return m, func() tea.Msg { return DemoMsg{} }
		case "login.reset":
			return m, func() tea.Msg {
				return ResetRequestedMsg{URL: strings.TrimSpace(m.urlInput.Value()), Username: strings.TrimSpace(m.userInput.Value())}
			}
		case "login.quit":
			return m, func() tea.Msg { return QuitMsg{} }
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, func() tea.Msg { return QuitMsg{} }
		case "tab", "down":
			m.focused = (m.focused + 1) % fieldCount
			return m, m.applyFocus()
		case "shift+tab", "up":
			m.focused = (m.focused + fieldCount - 1) % fieldCount
			return m, m.applyFocus()
		case "enter":
			switch m.focused {
			case fieldDemo:
				return m, func() tea.Msg { return DemoMsg{} }
			case fieldReset:
				return m, func() tea.Msg {
					return ResetRequestedMsg{URL: strings.TrimSpace(m.urlInput.Value()), Username: strings.TrimSpace(m.userInput.Value())}
				}
			case fieldQuit:
				return m, func() tea.Msg { return QuitMsg{} }
			case fieldRemember:
				m.remember = !m.remember
				return m, nil
			default:
				return m.submit()
			}
		case " ", "space":
			if m.focused == fieldRemember {
				m.remember = !m.remember
				return m, nil
			}
		}

		var cmd tea.Cmd
		switch m.focused {
		case fieldURL:
			m.urlInput, cmd = m.urlInput.Update(msg)
			m.errMsg = ""
		case fieldUser:
			m.userInput, cmd = m.userInput.Update(msg)
			m.errMsg = ""
		case fieldPassword:
			m.passInput, cmd = m.passInput.Update(msg)
			m.errMsg = ""
		}
		return m, cmd

	default:
		var cmd tea.Cmd
		switch m.focused {
		case fieldURL:
			m.urlInput, cmd = m.urlInput.Update(msg)
		case fieldUser:
			m.userInput, cmd = m.userInput.Update(msg)
		case fieldPassword:
			m.passInput, cmd = m.passInput.Update(msg)
		}
		return m, cmd
	}
}

// View renders the centered connect/login panel at originY within width x height.
func (m Model) View(width, height, originY int, zones *layout.Registry) string {
	title := m.styles.ModalTitle.Render("◈ Connect to Authelia")
	lblW := 12

	renderRow := func(label, ctrl string, focused bool) string {
		ls := m.styles.DetailKey
		if focused {
			ls = m.styles.SectionTitle
		}
		return lipgloss.JoinHorizontal(lipgloss.Center, ls.Width(lblW).Render(label), ctrl)
	}

	urlRow := renderRow("Server URL", m.urlInput.View(), m.focused == fieldURL)
	userRow := renderRow("Username", m.userInput.View(), m.focused == fieldUser)
	passRow := renderRow("Password", m.passInput.View(), m.focused == fieldPassword)

	mark := "[ ]"
	if m.remember {
		mark = "[x]"
	}
	remStyle := m.styles.Checkbox
	if m.focused == fieldRemember {
		remStyle = m.styles.ListSelected
	} else if m.hovered == "login.remember" {
		remStyle = m.styles.ListHover
	}
	remRow := remStyle.Render(mark + " Remember session")

	storageNote := m.styles.Muted.Render(fmt.Sprintf("  %s", m.storageHint))
	if m.storageHint == "" {
		storageNote = m.styles.Muted.Render(fmt.Sprintf("  storage: %s (passwords are never stored)", m.storagePolicy))
	}

	btnStyle := func(f int, zone string) lipgloss.Style {
		if m.focused == f {
			return m.styles.ButtonActive
		}
		if m.hovered == zone {
			return m.styles.ButtonHover
		}
		return m.styles.Button
	}

	submitLabel := "Connect"
	if m.busy {
		submitLabel = "Connecting..."
	}
	submitBtn := btnStyle(fieldSubmit, "login.submit").Render(submitLabel)
	demoBtn := btnStyle(fieldDemo, "login.demo").Render("Demo Mode")
	resetBtn := btnStyle(fieldReset, "login.reset").Render("Reset")
	quitBtn := btnStyle(fieldQuit, "login.quit").Render("Quit")
	buttons := lipgloss.JoinHorizontal(lipgloss.Center, submitBtn, "  ", demoBtn, "  ", resetBtn, "  ", quitBtn)

	rows := []string{
		title,
		urlRow,
		userRow,
		passRow,
		"",
		remRow,
		storageNote,
	}
	if m.errMsg != "" {
		rows = append(rows, "", m.styles.BadgeErr.Render(m.errMsg))
	}
	rows = append(rows, "", buttons, m.styles.Muted.Render("tab next • enter connect • rare flags via config/env"))

	card := m.styles.Modal.Render(strings.Join(rows, "\n"))
	cw, ch := lipgloss.Size(card)
	ox := max((width-cw)/2, 0)
	oy := originY + max((height-ch)/2, 0)

	if zones != nil {
		cx := ox + 3
		// border(1) + top padding(1) + title(1) + marginBottom(1) = 4
		y := oy + 4
		zones.Register("login.url", layout.Rect{X: cx, Y: y, W: lblW + 38, H: 1})
		zones.Register("login.user", layout.Rect{X: cx, Y: y + 1, W: lblW + 38, H: 1})
		zones.Register("login.password", layout.Rect{X: cx, Y: y + 2, W: lblW + 38, H: 1})
		zones.Register("login.remember", layout.Rect{X: cx, Y: y + 4, W: lipgloss.Width(remRow), H: 1})
		btnY := y + 7
		if m.errMsg != "" {
			btnY += 2
		}
		sw := lipgloss.Width(submitBtn)
		dw := lipgloss.Width(demoBtn)
		rw := lipgloss.Width(resetBtn)
		qw := lipgloss.Width(quitBtn)
		zones.Register("login.submit", layout.Rect{X: cx, Y: btnY, W: sw, H: 1})
		zones.Register("login.demo", layout.Rect{X: cx + sw + 2, Y: btnY, W: dw, H: 1})
		zones.Register("login.reset", layout.Rect{X: cx + sw + 2 + dw + 2, Y: btnY, W: rw, H: 1})
		zones.Register("login.quit", layout.Rect{X: cx + sw + 2 + dw + 2 + rw + 2, Y: btnY, W: qw, H: 1})
	}

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, card)
}
