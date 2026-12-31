// Package multiselect provides a reusable scrollable multi-select checklist
// modal with keyboard navigation, mouse toggle/scroll, and click-outside dismiss.
package multiselect

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

const (
	maxVisibleRows = 10
	rowWidth       = 42

	focusList = iota
	focusCancel
	focusApply
)

// Option describes a single toggleable entry inside a [Model].
type Option struct {
	ID       string
	Label    string
	Detail   string
	Selected bool
}

// SubmitMsg reports the user's confirmed selection along with Added and Removed
// diffs relative to the initial state passed to [Model.Open].
type SubmitMsg struct {
	ID       string
	Added    []string
	Removed  []string
	Selected []string
}

// CancelledMsg is emitted when the user cancels or clicks outside the modal.
type CancelledMsg struct {
	ID string
}

// Model holds state for a scrollable checkbox checklist modal.
type Model struct {
	open     bool
	id       string
	title    string
	subtitle string
	options  []Option
	initial  map[string]bool
	cursor   int
	offset   int
	focus    int
	hovered  string
	styles   theme.Styles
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

// Open displays the checklist modal populated with a copy of options.
func (m *Model) Open(id, title, subtitle string, options []Option) {
	m.open = true
	m.id = id
	m.title = title
	m.subtitle = subtitle
	m.options = make([]Option, len(options))
	m.initial = make(map[string]bool, len(options))
	for i, opt := range options {
		m.options[i] = opt
		m.initial[opt.ID] = opt.Selected
	}
	m.cursor = 0
	m.offset = 0
	m.focus = focusList
	m.hovered = ""
}

// Close hides the modal without emitting a message.
func (m *Model) Close() {
	m.open = false
	m.hovered = ""
}

func (m *Model) ensureVisible() {
	if len(m.options) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.options) {
		m.cursor = len(m.options) - 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+maxVisibleRows {
		m.offset = m.cursor - maxVisibleRows + 1
	}
}

func (m *Model) moveCursor(delta int) {
	if len(m.options) == 0 {
		return
	}
	m.cursor += delta
	m.ensureVisible()
}

// Update handles keyboard, wheel, hover, and click events while open.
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

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelDown:
			m.moveCursor(1)
		case tea.MouseWheelUp:
			m.moveCursor(-1)
		}
		return m, nil

	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft || zones == nil {
			return m, nil
		}
		id, ok := zones.Hit(msg.X, msg.Y)
		switch {
		case ok && id == "multi.apply":
			return m.submit()
		case ok && id == "multi.cancel":
			return m.cancel()
		case ok && strings.HasPrefix(id, "multi.item."):
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "multi.item.")); err == nil && idx >= 0 && idx < len(m.options) {
				m.cursor = idx
				m.focus = focusList
				m.options[idx].Selected = !m.options[idx].Selected
			}
			return m, nil
		case !ok || (id != "modal.multi" && !strings.HasPrefix(id, "multi.")):
			return m.cancel()
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m.cancel()
		case "tab":
			m.focus = (m.focus + 1) % 3
			return m, nil
		case "shift+tab":
			m.focus = (m.focus + 2) % 3
			return m, nil
		case "j", "down":
			m.focus = focusList
			m.moveCursor(1)
			return m, nil
		case "k", "up":
			m.focus = focusList
			m.moveCursor(-1)
			return m, nil
		case " ", "space":
			if m.focus == focusList && len(m.options) > 0 {
				m.options[m.cursor].Selected = !m.options[m.cursor].Selected
			} else if m.focus == focusCancel {
				return m.cancel()
			} else if m.focus == focusApply {
				return m.submit()
			}
			return m, nil
		case "enter":
			if m.focus == focusCancel {
				return m.cancel()
			}
			return m.submit()
		}
	}

	return m, nil
}

func (m Model) cancel() (Model, tea.Cmd) {
	id := m.id
	m.Close()
	return m, func() tea.Msg { return CancelledMsg{ID: id} }
}

func (m Model) submit() (Model, tea.Cmd) {
	var added, removed, selected []string
	for _, opt := range m.options {
		was := m.initial[opt.ID]
		if opt.Selected {
			selected = append(selected, opt.ID)
			if !was {
				added = append(added, opt.ID)
			}
		} else if was {
			removed = append(removed, opt.ID)
		}
	}
	id := m.id
	m.Close()
	return m, func() tea.Msg {
		return SubmitMsg{
			ID:       id,
			Added:    added,
			Removed:  removed,
			Selected: selected,
		}
	}
}

// View renders the checklist modal centered within width x height and registers hit-zones.
func (m Model) View(width, height int, zones *layout.Registry) string {
	if !m.open {
		return ""
	}
	titleLine := m.styles.ModalTitle.Render(m.title)
	rows := []string{titleLine}
	relY := 2 + lipgloss.Height(titleLine)
	if m.subtitle != "" {
		sub := m.styles.Muted.Render(m.subtitle)
		rows = append(rows, sub)
		relY += lipgloss.Height(sub)
	}

	type pendingZone struct {
		id string
		y  int
	}
	var itemZones []pendingZone

	if len(m.options) == 0 {
		rows = append(rows, m.styles.Muted.Render("No options available."))
		relY++
	} else {
		end := min(m.offset+maxVisibleRows, len(m.options))
		for i := m.offset; i < end; i++ {
			opt := m.options[i]
			mark := "[ ]"
			if opt.Selected {
				mark = "[x]"
			}
			label := fmt.Sprintf("%s %s", mark, opt.Label)
			if opt.Detail != "" {
				label += "  " + opt.Detail
			}
			zoneID := fmt.Sprintf("multi.item.%d", i)
			style := m.styles.ModalListItem
			if m.focus == focusList && i == m.cursor {
				style = m.styles.ListSelected
			} else if m.hovered == zoneID {
				style = m.styles.ListHover
			}
			rendered := style.Width(rowWidth).Render(label)
			rows = append(rows, rendered)
			itemZones = append(itemZones, pendingZone{id: zoneID, y: relY})
			relY += lipgloss.Height(rendered)
		}
	}

	cancelStyle := m.styles.Button
	if m.focus == focusCancel {
		cancelStyle = m.styles.ButtonActive
	} else if m.hovered == "multi.cancel" {
		cancelStyle = m.styles.ButtonHover
	}
	applyStyle := m.styles.Button
	if m.focus == focusApply {
		applyStyle = m.styles.ButtonActive
	} else if m.hovered == "multi.apply" {
		applyStyle = m.styles.ButtonHover
	}
	cancelBtn := cancelStyle.Render("Cancel")
	applyBtn := applyStyle.Render("Apply")
	buttons := lipgloss.JoinHorizontal(lipgloss.Center, cancelBtn, "  ", applyBtn)

	hint := m.styles.Muted.Render("space toggle • enter apply • esc cancel")
	rows = append(rows, "", buttons, hint)
	btnRelY := relY + 1

	box := m.styles.Modal.Render(strings.Join(rows, "\n"))
	bw, bh := lipgloss.Size(box)
	ox := max((width-bw)/2, 0)
	oy := max((height-bh)/2, 0)

	if zones != nil {
		zones.Register("modal.multi", layout.Rect{X: ox, Y: oy, W: bw, H: bh})
		contentX := ox + 3
		for _, iz := range itemZones {
			zones.Register(iz.id, layout.Rect{X: contentX, Y: oy + iz.y, W: rowWidth, H: 1})
		}
		cw := lipgloss.Width(cancelBtn)
		aw := lipgloss.Width(applyBtn)
		zones.Register("multi.cancel", layout.Rect{X: contentX, Y: oy + btnRelY, W: cw, H: 1})
		zones.Register("multi.apply", layout.Rect{X: contentX + cw + 2, Y: oy + btnRelY, W: aw, H: 1})
	}
	return box
}
