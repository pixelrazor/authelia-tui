// Package contextmenu provides a floating right-click popover menu with
// keyboard navigation, mouse hover/click, separators, and destructive styling.
package contextmenu

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

// Item represents one clickable entry or visual separator in a [Model].
type Item struct {
	ID          string
	Label       string
	Shortcut    string
	Destructive bool
	Separator   bool
}

// SelectMsg is emitted when the user activates a menu entry.
type SelectMsg struct {
	ID string
}

// DismissMsg is emitted when the menu closes without selecting an entry.
// When RetargetRightClick is true, the caller may immediately re-open the menu
// at (X, Y) for the newly right-clicked item.
type DismissMsg struct {
	RetargetRightClick bool
	X                  int
	Y                  int
}

// Model holds state for a floating context menu popover.
type Model struct {
	open    bool
	anchorX int
	anchorY int
	items   []Item
	cursor  int
	styles  theme.Styles
}

// New constructs a closed [Model] styled with styles.
func New(styles theme.Styles) Model {
	return Model{styles: styles}
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
}

// IsOpen reports whether the menu is currently displayed.
func (m Model) IsOpen() bool {
	return m.open
}

// Open positions and displays the menu with items at (x, y).
func (m *Model) Open(x, y int, items []Item) {
	if len(items) == 0 {
		m.open = false
		return
	}
	m.open = true
	m.anchorX = x
	m.anchorY = y
	m.items = append([]Item(nil), items...)
	m.cursor = -1
	m.move(1)
}

// Close hides the menu without emitting a message.
func (m *Model) Close() {
	m.open = false
	m.items = nil
	m.cursor = -1
}

func (m *Model) move(delta int) {
	if len(m.items) == 0 {
		return
	}
	n := len(m.items)
	cur := m.cursor
	if cur < 0 || cur >= n {
		if delta >= 0 {
			cur = -1
		} else {
			cur = 0
		}
	}
	for range n {
		cur = (cur + delta + n) % n
		if !m.items[cur].Separator {
			m.cursor = cur
			return
		}
	}
}

// Update handles keyboard and pointer events while the menu is open.
func (m Model) Update(msg tea.Msg, zones *layout.Registry) (Model, tea.Cmd) {
	if !m.open {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.MouseMotionMsg:
		if zones == nil {
			return m, nil
		}
		if id, ok := zones.Hit(msg.X, msg.Y); ok && strings.HasPrefix(id, "contextmenu.item.") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "contextmenu.item.")); err == nil && idx >= 0 && idx < len(m.items) && !m.items[idx].Separator {
				m.cursor = idx
			}
		}
		return m, nil

	case tea.MouseClickMsg:
		if zones == nil {
			return m.dismiss(false, 0, 0)
		}
		id, ok := zones.Hit(msg.X, msg.Y)
		if msg.Button == tea.MouseLeft {
			if ok && strings.HasPrefix(id, "contextmenu.item.") {
				if idx, err := strconv.Atoi(strings.TrimPrefix(id, "contextmenu.item.")); err == nil && idx >= 0 && idx < len(m.items) && !m.items[idx].Separator {
					return m.selectAt(idx)
				}
			}
			if !ok || (id != "modal.contextmenu" && !strings.HasPrefix(id, "contextmenu.")) {
				return m.dismiss(false, 0, 0)
			}
			return m, nil
		}
		if msg.Button == tea.MouseRight {
			if !ok || (id != "modal.contextmenu" && !strings.HasPrefix(id, "contextmenu.")) {
				return m.dismiss(true, msg.X, msg.Y)
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			return m.dismiss(false, 0, 0)
		case "j", "down":
			m.move(1)
			return m, nil
		case "k", "up":
			m.move(-1)
			return m, nil
		case "enter", " ", "space":
			return m.selectAt(m.cursor)
		}
	}

	return m, nil
}

func (m Model) selectAt(idx int) (Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.items) || m.items[idx].Separator {
		return m, nil
	}
	id := m.items[idx].ID
	m.Close()
	return m, func() tea.Msg { return SelectMsg{ID: id} }
}

func (m Model) dismiss(retarget bool, x, y int) (Model, tea.Cmd) {
	m.Close()
	return m, func() tea.Msg {
		return DismissMsg{
			RetargetRightClick: retarget,
			X:                  x,
			Y:                  y,
		}
	}
}

// View renders the popover box clamped inside width x height, registers its
// hit-zones in reverse z-order, and returns its top-left coordinates.
func (m Model) View(width, height int, zones *layout.Registry) (box string, ox, oy int, ok bool) {
	if !m.open || len(m.items) == 0 {
		return "", 0, 0, false
	}

	maxLabelW := 0
	maxShortcutW := 0
	for _, it := range m.items {
		if it.Separator {
			continue
		}
		if lw := lipgloss.Width(it.Label); lw > maxLabelW {
			maxLabelW = lw
		}
		if sw := lipgloss.Width(it.Shortcut); sw > maxShortcutW {
			maxShortcutW = sw
		}
	}
	innerW := max(maxLabelW+3+maxShortcutW, 20)
	rowW := innerW + 2

	lines := make([]string, len(m.items))
	for i, it := range m.items {
		if it.Separator {
			lines[i] = m.styles.ContextMenuSep.Render(strings.Repeat("─", rowW))
			continue
		}
		gap := max(innerW-lipgloss.Width(it.Label)-lipgloss.Width(it.Shortcut), 1)
		if i == m.cursor {
			text := it.Label + strings.Repeat(" ", gap) + it.Shortcut
			if it.Destructive {
				lines[i] = m.styles.ContextMenuDangerSelected.Width(rowW).Render(text)
			} else {
				lines[i] = m.styles.ListSelected.Width(rowW).Render(text)
			}
			continue
		}
		lblStyle := m.styles.ContextMenuText
		if it.Destructive {
			lblStyle = m.styles.ContextMenuDanger
		}
		inner := lblStyle.Render(it.Label+strings.Repeat(" ", gap)) + m.styles.ContextMenuKey.Render(it.Shortcut)
		lines[i] = m.styles.ModalListItem.Width(rowW).Render(inner)
	}

	box = m.styles.ContextMenu.Render(strings.Join(lines, "\n"))
	bw, bh := lipgloss.Size(box)
	ox = min(max(m.anchorX, 0), max(width-bw, 0))
	oy = min(max(m.anchorY, 0), max(height-bh, 0))

	if zones != nil {
		zones.Register("modal.contextmenu", layout.Rect{X: ox, Y: oy, W: bw, H: bh})
		for i, it := range m.items {
			if it.Separator {
				continue
			}
			zones.Register(fmt.Sprintf("contextmenu.item.%d", i), layout.Rect{
				X: ox + 2,
				Y: oy + 1 + i,
				W: rowW,
				H: 1,
			})
		}
	}

	return box, ox, oy, true
}
