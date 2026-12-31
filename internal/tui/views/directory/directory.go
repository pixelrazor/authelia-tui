// Package directory provides a reusable split-pane list + detail view with
// dynamic key column sizing, single-click selection, 400ms double-click
// activation, right-click context menus, hover highlights, and
// scroll-under-cursor without requiring focus.
package directory

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

const (
	doubleClickWindow = 400 * time.Millisecond
	detailMinKeyWidth = 14
	detailMaxKeyWidth = 30
	detailMinValWidth = 18
	detailKeyGap      = 2
	minSplitWidth     = 64
)

// Field represents one key/value row in the detail pane.
type Field struct {
	Key   string
	Value string
}

// Item represents one selectable record in the list and detail panes.
type Item struct {
	ID     string
	Label  string
	Title  string
	Fields []Field
}

// ActivateMsg is emitted on double-click or enter over an item.
type ActivateMsg struct {
	Item Item
}

// ContextMenuMsg is emitted on right-click inside the list pane.
type ContextMenuMsg struct {
	X       int
	Y       int
	HasItem bool
	Item    Item
}

// Model holds state for a split-pane list + detail directory view.
type Model struct {
	title        string
	emptyMsg     string
	items        []Item
	cursor       int
	listOffset   int
	detailOffset int
	hoveredRow   int
	lastClickIdx int
	lastClickAt  time.Time
	nowFn        func() time.Time
	styles       theme.Styles
}

// New constructs an empty [Model].
func New(title, emptyMsg string, styles theme.Styles) Model {
	return Model{
		title:        title,
		emptyMsg:     emptyMsg,
		hoveredRow:   -1,
		lastClickIdx: -1,
		nowFn:        time.Now,
		styles:       styles,
	}
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
}

// SetTitle updates the list pane heading.
func (m *Model) SetTitle(title string) {
	m.title = title
}

// SetEmptyMessage updates the message displayed when no items match.
func (m *Model) SetEmptyMessage(msg string) {
	m.emptyMsg = msg
}

// SetItems replaces the displayed item list, preserving the selected ID when possible.
func (m *Model) SetItems(items []Item) {
	prevID := ""
	if sel, ok := m.Selected(); ok {
		prevID = sel.ID
	}
	m.items = items
	m.hoveredRow = -1
	if len(items) == 0 {
		m.cursor = 0
		m.listOffset = 0
		m.detailOffset = 0
		return
	}
	newCursor := min(m.cursor, len(items)-1)
	if prevID != "" {
		for i, it := range items {
			if it.ID == prevID {
				newCursor = i
				break
			}
		}
	}
	if newCursor != m.cursor {
		m.detailOffset = 0
	}
	m.cursor = newCursor
	if m.listOffset > m.cursor {
		m.listOffset = m.cursor
	}
}

// Selected returns the currently selected [Item].
func (m Model) Selected() (Item, bool) {
	if len(m.items) == 0 || m.cursor < 0 || m.cursor >= len(m.items) {
		return Item{}, false
	}
	return m.items[m.cursor], true
}

// Cursor returns the zero-based selected index.
func (m Model) Cursor() int {
	return m.cursor
}

// Len returns the number of items currently held.
func (m Model) Len() int {
	return len(m.items)
}

// SelectByID selects the item matching id if present.
func (m *Model) SelectByID(id string) bool {
	for i, it := range m.items {
		if it.ID == id {
			m.cursor = i
			m.detailOffset = 0
			return true
		}
	}
	return false
}

// Update handles keyboard navigation, hover highlights, single/double click,
// right-click context menu intents, and scroll-under-cursor.
func (m Model) Update(msg tea.Msg, zones *layout.Registry) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMotionMsg:
		if zones == nil {
			m.hoveredRow = -1
			return m, nil
		}
		if id, ok := zones.Hit(msg.X, msg.Y); ok && strings.HasPrefix(id, "list.row.") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "list.row.")); err == nil && idx >= 0 && idx < len(m.items) {
				m.hoveredRow = idx
				return m, nil
			}
		}
		m.hoveredRow = -1
		return m, nil

	case tea.MouseWheelMsg:
		zone := ""
		if zones != nil {
			zone, _ = zones.Hit(msg.X, msg.Y)
		}
		delta := 0
		switch msg.Button {
		case tea.MouseWheelDown:
			delta = 1
		case tea.MouseWheelUp:
			delta = -1
		default:
			return m, nil
		}
		if zone == "pane.detail" {
			m.scrollDetail(delta)
			return m, nil
		}
		if zone == "pane.list" || strings.HasPrefix(zone, "list.row.") || zone == "" {
			m.moveCursor(delta)
			return m, nil
		}
		return m, nil

	case tea.MouseClickMsg:
		if zones == nil {
			return m, nil
		}
		id, ok := zones.Hit(msg.X, msg.Y)
		if !ok {
			return m, nil
		}
		if msg.Button == tea.MouseRight {
			if strings.HasPrefix(id, "list.row.") {
				if idx, err := strconv.Atoi(strings.TrimPrefix(id, "list.row.")); err == nil && idx >= 0 && idx < len(m.items) {
					m.cursor = idx
					m.detailOffset = 0
					item := m.items[idx]
					return m, func() tea.Msg {
						return ContextMenuMsg{X: msg.X, Y: msg.Y, HasItem: true, Item: item}
					}
				}
			}
			if id == "pane.list" {
				return m, func() tea.Msg {
					return ContextMenuMsg{X: msg.X, Y: msg.Y, HasItem: false}
				}
			}
			return m, nil
		}
		if msg.Button == tea.MouseLeft && strings.HasPrefix(id, "list.row.") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "list.row.")); err == nil && idx >= 0 && idx < len(m.items) {
				now := m.nowFn()
				isDouble := idx == m.lastClickIdx && !m.lastClickAt.IsZero() && now.Sub(m.lastClickAt) <= doubleClickWindow
				m.cursor = idx
				m.detailOffset = 0
				m.lastClickIdx = idx
				m.lastClickAt = now
				if isDouble {
					item := m.items[idx]
					m.lastClickIdx = -1
					return m, func() tea.Msg { return ActivateMsg{Item: item} }
				}
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			m.moveCursor(1)
			return m, nil
		case "k", "up":
			m.moveCursor(-1)
			return m, nil
		case "g", "home":
			m.cursor = 0
			m.listOffset = 0
			m.detailOffset = 0
			return m, nil
		case "G", "end":
			if len(m.items) > 0 {
				m.cursor = len(m.items) - 1
				m.detailOffset = 0
			}
			return m, nil
		case "J":
			m.scrollDetail(1)
			return m, nil
		case "K":
			m.scrollDetail(-1)
			return m, nil
		case "enter":
			if item, ok := m.Selected(); ok {
				return m, func() tea.Msg { return ActivateMsg{Item: item} }
			}
		}
	}

	return m, nil
}

func (m *Model) moveCursor(delta int) {
	if len(m.items) == 0 {
		return
	}
	next := m.cursor + delta
	if next < 0 {
		next = 0
	}
	if next >= len(m.items) {
		next = len(m.items) - 1
	}
	if next != m.cursor {
		m.cursor = next
		m.detailOffset = 0
	}
}

func (m *Model) scrollDetail(delta int) {
	sel, ok := m.Selected()
	if !ok || len(sel.Fields) == 0 {
		return
	}
	m.detailOffset += delta
	if m.detailOffset < 0 {
		m.detailOffset = 0
	}
	if m.detailOffset >= len(sel.Fields) {
		m.detailOffset = max(len(sel.Fields)-1, 0)
	}
}

// View renders the split-pane view at originY within width x height and
// registers pane containers before child row hit-zones for reverse z-order
// hit-testing.
func (m *Model) View(width, height, originY int, splitRatio float64, dividerHovered bool, zones *layout.Registry) string {
	innerMaxH := max(height-2, 1)
	innerRows := max(innerMaxH-2, 1)
	m.ensureVisible(innerRows)

	if width >= minSplitWidth {
		listWidth := int(float64(width-1) * splitRatio)
		listWidth = min(max(listWidth, 22), max(width-24, 22))
		detailWidth := max(width-1-listWidth, 20)

		if zones != nil {
			// Register containers first so list rows win in reverse z-order lookup.
			zones.Register("pane.list", layout.Rect{X: 0, Y: originY, W: listWidth, H: height})
			zones.Register("pane.divider", layout.Rect{X: listWidth, Y: originY, W: 1, H: height})
			zones.Register("pane.detail", layout.Rect{X: listWidth + 1, Y: originY, W: detailWidth, H: height})
		}

		listContent := lipgloss.NewStyle().MaxHeight(innerMaxH).Render(m.renderList(listWidth-4, innerRows, 2, originY+3, zones))
		detailInnerW := max(detailWidth-4, 10)
		detailContent := lipgloss.NewStyle().Width(detailInnerW).MaxHeight(innerMaxH).Render(m.renderDetail(detailInnerW, innerRows))

		listPane := m.styles.PanelFocused.Width(listWidth).Height(height).Render(listContent)
		detailPane := m.styles.Panel.Width(detailWidth).Height(height).Render(detailContent)

		divStyle := m.styles.Divider
		if dividerHovered {
			divStyle = m.styles.DividerHover
		}
		divLines := make([]string, height)
		for i := range divLines {
			divLines[i] = divStyle.Render("│")
		}
		divider := strings.Join(divLines, "\n")

		return lipgloss.JoinHorizontal(lipgloss.Top, listPane, divider, detailPane)
	}

	if zones != nil {
		zones.Register("pane.list", layout.Rect{X: 0, Y: originY, W: width, H: height})
	}
	listContent := lipgloss.NewStyle().MaxHeight(innerMaxH).Render(m.renderList(width-4, innerRows, 2, originY+3, zones))
	return m.styles.PanelFocused.Width(width).Height(height).Render(listContent)
}

func (m *Model) ensureVisible(visibleRows int) {
	if m.cursor < m.listOffset {
		m.listOffset = m.cursor
	}
	if m.cursor >= m.listOffset+visibleRows {
		m.listOffset = m.cursor - visibleRows + 1
	}
	if m.listOffset < 0 {
		m.listOffset = 0
	}
}

func truncateLabel(s string, maxWidth int) string {
	if maxWidth <= 1 || lipgloss.Width(s) <= maxWidth {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > maxWidth {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func (m Model) renderList(innerWidth, visibleRows, rowX, rowStartY int, zones *layout.Registry) string {
	var b strings.Builder
	b.WriteString(m.styles.SectionTitle.Render(m.title))
	b.WriteString("\n\n")

	if len(m.items) == 0 {
		b.WriteString(m.styles.Muted.Render(m.emptyMsg))
		return b.String()
	}

	rowW := max(innerWidth, 10)
	end := min(m.listOffset+visibleRows, len(m.items))
	for i := m.listOffset; i < end; i++ {
		style := m.styles.ListItem
		prefix := "  "
		switch i {
		case m.cursor:
			style = m.styles.ListSelected
			prefix = "▸ "
		case m.hoveredRow:
			style = m.styles.ListHover
		}
		text := truncateLabel(m.items[i].Label, rowW-4)
		b.WriteString(style.Width(rowW).Render(prefix + text))
		if i < end-1 {
			b.WriteByte('\n')
		}

		if zones != nil {
			y := rowStartY + (i - m.listOffset)
			zones.Register(fmt.Sprintf("list.row.%d", i), layout.Rect{X: rowX, Y: y, W: rowW, H: 1})
		}
	}
	return b.String()
}

func (m Model) renderDetail(innerWidth, visibleRows int) string {
	item, ok := m.Selected()
	if !ok {
		return m.styles.Muted.Render("Select an item to inspect details.")
	}

	maxInlineKeyW := min(detailMaxKeyWidth, innerWidth-detailMinValWidth)
	keyColW := 0
	if maxInlineKeyW >= detailMinKeyWidth {
		keyColW = detailMinKeyWidth
		// Scan all fields (not just visible slice) so scrolling never shifts column alignment.
		for _, f := range item.Fields {
			if needed := lipgloss.Width(f.Key) + detailKeyGap; needed <= maxInlineKeyW && needed > keyColW {
				keyColW = needed
			}
		}
	}

	var b strings.Builder
	b.WriteString(m.styles.SectionTitle.Render(item.Title))
	b.WriteString("\n\n")

	start := min(m.detailOffset, len(item.Fields))
	end := min(start+visibleRows, len(item.Fields))
	fields := item.Fields[start:end]
	for idx, f := range fields {
		if keyColW > 0 && lipgloss.Width(f.Key)+detailKeyGap <= keyColW {
			valColW := max(innerWidth-keyColW, 1)
			keyCell := m.styles.DetailKey.Width(keyColW).Render(f.Key)
			valCell := m.styles.DetailValue.Width(valColW).Render(f.Value)
			b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, keyCell, valCell))
		} else {
			keyLine := m.styles.DetailKey.Width(innerWidth).Render(f.Key)
			valLine := lipgloss.JoinHorizontal(lipgloss.Top, "  ", m.styles.DetailValue.Width(max(innerWidth-2, 1)).Render(f.Value))
			b.WriteString(keyLine)
			b.WriteByte('\n')
			b.WriteString(valLine)
		}
		if idx < len(fields)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
