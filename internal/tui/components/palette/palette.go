// Package palette provides a searchable Command Palette modal overlay with
// keyboard navigation, mouse hover/click/wheel, and click-outside dismiss.
package palette

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

const (
	paletteWidth    = 66
	paletteMaxShown = 10
)

// Command describes one searchable entry in the command palette.
type Command struct {
	ID          string
	Title       string
	Description string
	Shortcut    string
}

// ExecuteMsg is emitted when the user selects a command.
type ExecuteMsg struct {
	ID string
}

// CancelledMsg is emitted when the user dismisses the palette.
type CancelledMsg struct{}

// Model holds state for the command palette overlay.
type Model struct {
	open     bool
	input    textinput.Model
	commands []Command
	filtered []Command
	cursor   int
	scroll   int
	hovered  int
	styles   theme.Styles
}

// New constructs a closed [Model] styled with styles.
func New(styles theme.Styles) Model {
	in := textinput.New()
	in.Prompt = "› "
	in.Placeholder = "Type a command..."
	in.SetWidth(paletteWidth - 8)
	in.SetStyles(styles.TextInput)
	return Model{
		input:   in,
		hovered: -1,
		styles:  styles,
	}
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
	m.input.SetStyles(styles.TextInput)
}

// IsOpen reports whether the palette is currently displayed.
func (m Model) IsOpen() bool {
	return m.open
}

// Open displays the palette seeded with commands.
func (m *Model) Open(commands []Command) tea.Cmd {
	m.open = true
	m.commands = append([]Command(nil), commands...)
	m.cursor = 0
	m.scroll = 0
	m.hovered = -1
	m.input.SetValue("")
	m.refilter()
	return m.input.Focus()
}

// Close hides the palette without emitting a message.
func (m *Model) Close() {
	m.open = false
	m.commands = nil
	m.filtered = nil
	m.cursor = 0
	m.scroll = 0
	m.hovered = -1
	m.input.SetValue("")
	m.input.Blur()
}

func (m *Model) refilter() {
	q := strings.ToLower(strings.TrimSpace(m.input.Value()))
	if q == "" {
		m.filtered = append(m.filtered[:0], m.commands...)
	} else {
		m.filtered = m.filtered[:0]
		for _, c := range m.commands {
			hay := strings.ToLower(c.Title + " " + c.Description + " " + c.Shortcut)
			if strings.Contains(hay, q) {
				m.filtered = append(m.filtered, c)
			}
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(len(m.filtered)-1, 0)
	}
	m.clampScroll()
}

func (m *Model) clampScroll() {
	if m.cursor < m.scroll {
		m.scroll = m.cursor
	}
	if m.cursor >= m.scroll+paletteMaxShown {
		m.scroll = m.cursor - paletteMaxShown + 1
	}
	maxScroll := max(len(m.filtered)-paletteMaxShown, 0)
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m *Model) move(delta int) {
	if len(m.filtered) == 0 {
		return
	}
	m.cursor = (m.cursor + delta + len(m.filtered)) % len(m.filtered)
	m.clampScroll()
}

func (m Model) executeAt(idx int) (Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.filtered) {
		return m, nil
	}
	id := m.filtered[idx].ID
	m.Close()
	return m, func() tea.Msg { return ExecuteMsg{ID: id} }
}

func (m Model) cancel() (Model, tea.Cmd) {
	m.Close()
	return m, func() tea.Msg { return CancelledMsg{} }
}

// Update handles keyboard and mouse events while the palette is open.
func (m Model) Update(msg tea.Msg, zones *layout.Registry) (Model, tea.Cmd) {
	if !m.open {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.MouseMotionMsg:
		if zones == nil {
			return m, nil
		}
		if id, ok := zones.Hit(msg.X, msg.Y); ok && strings.HasPrefix(id, "palette.item.") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "palette.item.")); err == nil && idx >= 0 && idx < len(m.filtered) {
				m.hovered = idx
				m.cursor = idx
			}
		} else {
			m.hovered = -1
		}
		return m, nil

	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelDown:
			m.move(1)
		case tea.MouseWheelUp:
			m.move(-1)
		}
		return m, nil

	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft || zones == nil {
			return m, nil
		}
		id, ok := zones.Hit(msg.X, msg.Y)
		if ok && strings.HasPrefix(id, "palette.item.") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "palette.item.")); err == nil {
				return m.executeAt(idx)
			}
		}
		if !ok || (id != "modal.palette" && !strings.HasPrefix(id, "palette.")) {
			return m.cancel()
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m.cancel()
		case "enter":
			return m.executeAt(m.cursor)
		case "up", "ctrl+p", "ctrl+k":
			m.move(-1)
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			m.move(1)
			return m, nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.refilter()
		return m, cmd

	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
}

// View renders the centered command palette modal and registers hit-zones.
func (m Model) View(width, height int, zones *layout.Registry) string {
	if !m.open {
		return ""
	}
	innerW := paletteWidth - 6
	titleLine := m.styles.ModalTitle.Render("◈ Command Palette")
	inputLine := m.input.View()

	lines := []string{titleLine, inputLine, ""}
	relY := 2 + lipgloss.Height(titleLine) + lipgloss.Height(inputLine) + 1

	type pendingZone struct {
		id string
		y  int
	}
	var itemZones []pendingZone

	if len(m.filtered) == 0 {
		lines = append(lines, m.styles.Muted.Render("No matching commands."))
	} else {
		end := min(m.scroll+paletteMaxShown, len(m.filtered))
		for i := m.scroll; i < end; i++ {
			c := m.filtered[i]
			left := c.Title
			if c.Description != "" {
				left += "  " + c.Description
			}
			right := c.Shortcut
			maxLeft := max(innerW-lipgloss.Width(right)-3, 12)
			if len(left) > maxLeft {
				left = left[:maxLeft-1] + "…"
			}
			gap := max(innerW-lipgloss.Width(left)-lipgloss.Width(right)-2, 1)
			rowText := left + strings.Repeat(" ", gap) + right

			style := m.styles.ModalListItem
			switch i {
			case m.cursor:
				style = m.styles.ListSelected
			case m.hovered:
				style = m.styles.ListHover
			}
			rendered := style.Width(innerW).Render(rowText)
			lines = append(lines, rendered)
			itemZones = append(itemZones, pendingZone{
				id: "palette.item." + strconv.Itoa(i),
				y:  relY,
			})
			relY += lipgloss.Height(rendered)
		}
	}

	box := m.styles.Modal.Width(paletteWidth).Render(strings.Join(lines, "\n"))
	bw, bh := lipgloss.Size(box)
	ox := max((width-bw)/2, 0)
	oy := max((height-bh)/2, 0)

	if zones != nil {
		zones.Register("modal.palette", layout.Rect{X: ox, Y: oy, W: bw, H: bh})
		contentX := ox + 3
		for _, iz := range itemZones {
			zones.Register(iz.id, layout.Rect{X: contentX, Y: oy + iz.y, W: innerW, H: 1})
		}
	}
	return box
}
