// Package filter provides a live inline search/filter bar backed by Bubbles v2
// textinput.
package filter

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
)

// ChangedMsg is emitted whenever the filter text changes.
type ChangedMsg struct {
	Value string
}

// Model holds state for the inline filter input bar.
type Model struct {
	input  textinput.Model
	active bool
	styles theme.Styles
}

// New constructs an inactive [Model] styled with styles.
func New(styles theme.Styles) Model {
	in := textinput.New()
	in.Prompt = "/ "
	in.Placeholder = "filter..."
	in.SetWidth(40)
	in.SetStyles(styles.TextInput)
	return Model{input: in, styles: styles}
}

// SetStyles updates the active [theme.Styles].
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
	m.input.SetStyles(styles.TextInput)
}

// Active reports whether the filter input currently has keyboard focus.
func (m Model) Active() bool {
	return m.active
}

// Value returns the current trimmed filter query.
func (m Model) Value() string {
	return strings.TrimSpace(m.input.Value())
}

// Activate focuses the filter input and returns its blink command.
func (m *Model) Activate() tea.Cmd {
	m.active = true
	return m.input.Focus()
}

// Deactivate blurs the filter input while preserving its query text.
func (m *Model) Deactivate() {
	m.active = false
	m.input.Blur()
}

// Clear empties the filter query and blurs the input.
func (m *Model) Clear() tea.Cmd {
	m.active = false
	m.input.SetValue("")
	m.input.Blur()
	return func() tea.Msg { return ChangedMsg{Value: ""} }
}

// Matches reports whether text contains the current filter query (case-insensitive).
func (m Model) Matches(fields ...string) bool {
	q := strings.ToLower(m.Value())
	if q == "" {
		return true
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

// Update handles key events while the filter bar is focused.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.active {
		return m, nil
	}
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "esc":
			return m, m.Clear()
		case "enter":
			m.Deactivate()
			return m, nil
		}
	}
	prev := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		val := strings.TrimSpace(m.input.Value())
		return m, tea.Batch(cmd, func() tea.Msg { return ChangedMsg{Value: val} })
	}
	return m, cmd
}

// View renders the filter input bar.
func (m Model) View() string {
	if !m.active && m.Value() == "" {
		return ""
	}
	return m.styles.Header.Render(m.input.View())
}
