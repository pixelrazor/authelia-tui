// Package confirm provides a keyboard- and mouse-friendly confirmation modal
// with optional OSC 8 clickable hyperlinks.
package confirm

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

// ResultMsg reports the user's choice when a confirmation modal closes.
type ResultMsg struct {
	ID        string
	Confirmed bool
}

// Model holds state for a yes/no confirmation modal.
type Model struct {
	open         bool
	id           string
	title        string
	body         string
	cancelLabel  string
	confirmLabel string
	linkPrefix   string
	linkLabel    string
	linkURL      string
	confirmOn    bool
	hovered      string
	styles       theme.Styles
}

// New constructs a closed [Model] styled with styles.
func New(styles theme.Styles) Model {
	return Model{styles: styles}
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
}

// IsOpen reports whether the modal is currently displayed.
func (m Model) IsOpen() bool {
	return m.open
}

// Open displays the confirmation dialog for id with title and body.
func (m *Model) Open(id, title, body string) {
	m.open = true
	m.id = id
	m.title = title
	m.body = body
	m.cancelLabel = "Cancel"
	m.confirmLabel = "Confirm"
	m.linkPrefix = ""
	m.linkLabel = ""
	m.linkURL = ""
	m.confirmOn = false
	m.hovered = ""
}

// SetLabels overrides the default Cancel / Confirm button labels for the open modal.
func (m *Model) SetLabels(cancelLabel, confirmLabel string) {
	if cancelLabel != "" {
		m.cancelLabel = cancelLabel
	}
	if confirmLabel != "" {
		m.confirmLabel = confirmLabel
	}
}

// SetLink displays an optional OSC 8 clickable hyperlink line below the modal body.
func (m *Model) SetLink(prefix, label, url string) {
	m.linkPrefix = prefix
	m.linkLabel = label
	m.linkURL = url
}

// Close hides the modal without emitting a [ResultMsg].
func (m *Model) Close() {
	m.open = false
	m.hovered = ""
}

// Update handles keyboard and mouse events while the modal is open.
func (m Model) Update(msg tea.Msg, zones *layout.Registry) (Model, tea.Cmd) {
	if !m.open {
		return m, nil
	}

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
		switch {
		case ok && id == "confirm.ok":
			return m.finish(true)
		case ok && id == "confirm.cancel":
			return m.finish(false)
		case !ok || (id != "modal.confirm" && !strings.HasPrefix(id, "confirm.")):
			return m.finish(false)
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "n", "N":
			return m.finish(false)
		case "y", "Y":
			return m.finish(true)
		case "left", "h", "right", "l", "tab", "shift+tab":
			m.confirmOn = !m.confirmOn
			return m, nil
		case "enter":
			return m.finish(m.confirmOn)
		}
	}

	return m, nil
}

func (m Model) finish(confirmed bool) (Model, tea.Cmd) {
	id := m.id
	m.open = false
	m.hovered = ""
	return m, func() tea.Msg {
		return ResultMsg{ID: id, Confirmed: confirmed}
	}
}

// View renders the modal centered within width x height and registers hit-zones.
func (m Model) View(width, height int, zones *layout.Registry) string {
	if !m.open {
		return ""
	}

	cancelStyle := m.styles.Button
	if !m.confirmOn {
		cancelStyle = m.styles.ButtonActive
	} else if m.hovered == "confirm.cancel" {
		cancelStyle = m.styles.ButtonHover
	}
	okStyle := m.styles.Button
	if m.confirmOn {
		okStyle = m.styles.ButtonActive
	} else if m.hovered == "confirm.ok" {
		okStyle = m.styles.ButtonHover
	}

	cancelBtn := cancelStyle.Render(m.cancelLabel)
	okBtn := okStyle.Render(m.confirmLabel)
	buttons := lipgloss.JoinHorizontal(lipgloss.Center, cancelBtn, "  ", okBtn)

	titleLine := m.styles.ModalTitle.Render(m.title)
	bodyLine := lipgloss.NewStyle().Width(min(max(width-12, 32), 62)).Render(m.body)

	sections := []string{titleLine, bodyLine}
	// border(1) + top padding(1)
	relY := 2 + lipgloss.Height(titleLine) + lipgloss.Height(bodyLine)
	if m.linkURL != "" && m.linkLabel != "" {
		osc8 := fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", m.linkURL, m.styles.Link.Render(m.linkLabel))
		linkLine := m.styles.Muted.Render(m.linkPrefix) + osc8
		sections = append(sections, linkLine)
		relY += lipgloss.Height(linkLine)
	}
	sections = append(sections, "", buttons)
	relY++

	content := lipgloss.JoinVertical(lipgloss.Left, sections...)
	box := m.styles.Modal.Render(content)

	bw, bh := lipgloss.Size(box)
	ox := max((width-bw)/2, 0)
	oy := max((height-bh)/2, 0)

	if zones != nil {
		zones.Register("modal.confirm", layout.Rect{X: ox, Y: oy, W: bw, H: bh})
		btnY := oy + relY
		btnX := ox + 1 + 2
		cw := lipgloss.Width(cancelBtn)
		ow := lipgloss.Width(okBtn)
		zones.Register("confirm.cancel", layout.Rect{X: btnX, Y: btnY, W: cw, H: 1})
		zones.Register("confirm.ok", layout.Rect{X: btnX + cw + 2, Y: btnY, W: ow, H: 1})
	}

	return box
}
