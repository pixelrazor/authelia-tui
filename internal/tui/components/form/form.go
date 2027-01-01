// Package form provides a reusable keyboard- and mouse-friendly modal form
// backed by Bubbles v2 text inputs with inline validation, dirty-state cancel
// warnings, and click-outside dismiss.
package form

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui/layout"
)

const inputWidth = 38

// FieldSpec describes a single input, read-only, select, or checkbox field in a [Model].
type FieldSpec struct {
	Key         string
	Label       string
	Placeholder string
	Value       string
	Options     []string
	Checkbox    bool
	Required    bool
	ReadOnly    bool
	Password    bool
	Validate    func(string) error
}

// SubmitMsg is emitted when the user submits a valid form.
type SubmitMsg struct {
	ID     string
	Values map[string]string
}

// CancelledMsg is emitted when the user cancels a pristine (unchanged) form.
type CancelledMsg struct {
	ID string
}

// DirtyCancelMsg is emitted when the user tries to dismiss a form that has
// unsaved modifications. The form stays open until the caller explicitly calls
// [Model.Close].
type DirtyCancelMsg struct {
	ID string
}

type fieldState struct {
	spec       FieldSpec
	input      textinput.Model
	optIdx     int
	checked    bool
	initialVal string
}

func (f fieldState) isTextInput() bool {
	return !f.spec.Checkbox && len(f.spec.Options) == 0
}

func (f fieldState) currentValue() string {
	switch {
	case f.spec.Checkbox:
		if f.checked {
			return "true"
		}
		return "false"
	case len(f.spec.Options) > 0:
		return f.spec.Options[f.optIdx]
	default:
		return f.input.Value()
	}
}

// Model holds state for a modal form with editable and read-only fields.
type Model struct {
	open        bool
	id          string
	title       string
	submitLabel string
	errMsg      string
	fields      []fieldState
	focusOrder  []int
	focusPos    int // [0..len-1] editable fields, len = Cancel, len+1 = Submit
	hovered     string
	validator   func(map[string]string) error
	styles      theme.Styles
}

// New constructs a closed [Model] styled with styles.
func New(styles theme.Styles) Model {
	return Model{styles: styles}
}

// SetStyles updates the active [theme.Styles] and refreshes all field inputs.
func (m *Model) SetStyles(styles theme.Styles) {
	m.styles = styles
	for i := range m.fields {
		m.fields[i].input.SetStyles(styles.TextInput)
	}
}

// SetFormValidator registers an optional cross-field validator run on submit
// after individual field validators pass.
func (m *Model) SetFormValidator(fn func(map[string]string) error) {
	m.validator = fn
}

// IsOpen reports whether the form modal is currently displayed.
func (m Model) IsOpen() bool {
	return m.open
}

// ID returns the identifier of the currently open form.
func (m Model) ID() string {
	return m.id
}

// Dirty reports whether any editable field differs from its initial value.
func (m Model) Dirty() bool {
	for _, f := range m.fields {
		if f.spec.ReadOnly {
			continue
		}
		if f.currentValue() != f.initialVal {
			return true
		}
	}
	return false
}

// Open initializes and displays the form modal for id with fields.
func (m *Model) Open(id, title, submitLabel string, fields []FieldSpec) tea.Cmd {
	m.open = true
	m.id = id
	m.title = title
	m.submitLabel = cmp.Or(submitLabel, "Save")
	m.errMsg = ""
	m.hovered = ""
	m.validator = nil
	m.fields = make([]fieldState, len(fields))
	m.focusOrder = m.focusOrder[:0]

	for i, spec := range fields {
		fs := fieldState{spec: spec}
		switch {
		case spec.Checkbox:
			fs.checked = strings.EqualFold(strings.TrimSpace(spec.Value), "true")
			fs.initialVal = fs.currentValue()
		case len(spec.Options) > 0:
			fs.optIdx = 0
			for oi, opt := range spec.Options {
				if opt == spec.Value {
					fs.optIdx = oi
					break
				}
			}
			fs.initialVal = fs.currentValue()
		default:
			in := textinput.New()
			in.Prompt = ""
			in.Placeholder = spec.Placeholder
			if spec.Password {
				in.EchoMode = textinput.EchoPassword
				in.EchoCharacter = '•'
			}
			in.SetValue(spec.Value)
			in.SetWidth(inputWidth)
			in.SetStyles(m.styles.TextInput)
			fs.input = in
			fs.initialVal = spec.Value
		}
		m.fields[i] = fs
		if !spec.ReadOnly {
			m.focusOrder = append(m.focusOrder, i)
		}
	}

	if len(m.focusOrder) > 0 {
		m.focusPos = 0
	} else {
		m.focusPos = len(m.focusOrder) + 1
	}
	return m.applyFocus()
}

// Close hides the modal without emitting a message.
func (m *Model) Close() {
	m.open = false
	m.hovered = ""
	m.errMsg = ""
	for i := range m.fields {
		m.fields[i].input.Blur()
	}
}

func (m *Model) applyFocus() tea.Cmd {
	var cmd tea.Cmd
	for i := range m.fields {
		m.fields[i].input.Blur()
	}
	if m.focusPos >= 0 && m.focusPos < len(m.focusOrder) {
		idx := m.focusOrder[m.focusPos]
		if m.fields[idx].isTextInput() && !m.fields[idx].spec.ReadOnly {
			cmd = m.fields[idx].input.Focus()
		}
	}
	return cmd
}

func (m Model) totalStops() int {
	return len(m.focusOrder) + 2
}

func (m *Model) moveFocus(delta int) tea.Cmd {
	n := m.totalStops()
	m.focusPos = (m.focusPos + delta + n) % n
	return m.applyFocus()
}

func (m Model) requestCancel() (Model, tea.Cmd) {
	id := m.id
	if m.Dirty() {
		return m, func() tea.Msg { return DirtyCancelMsg{ID: id} }
	}
	m.Close()
	return m, func() tea.Msg { return CancelledMsg{ID: id} }
}

func (m Model) submit() (Model, tea.Cmd) {
	values := make(map[string]string, len(m.fields))
	for _, f := range m.fields {
		val := f.currentValue()
		if f.isTextInput() && !f.spec.Password {
			val = strings.TrimSpace(val)
		}
		if f.spec.Required && !f.spec.ReadOnly && val == "" {
			m.errMsg = fmt.Sprintf("%s is required", f.spec.Label)
			return m, nil
		}
		if f.spec.Validate != nil && !f.spec.ReadOnly {
			if err := f.spec.Validate(val); err != nil {
				m.errMsg = fmt.Sprintf("%s: %s", f.spec.Label, err.Error())
				return m, nil
			}
		}
		values[f.spec.Key] = val
	}
	if m.validator != nil {
		if err := m.validator(values); err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
	}
	id := m.id
	m.Close()
	return m, func() tea.Msg { return SubmitMsg{ID: id, Values: values} }
}

// Update handles keyboard and mouse events while the form modal is open.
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
		case ok && id == "form.cancel":
			return m.requestCancel()
		case ok && id == "form.submit":
			return m.submit()
		case ok && strings.HasPrefix(id, "form.field."):
			if idx, err := strconv.Atoi(strings.TrimPrefix(id, "form.field.")); err == nil && idx >= 0 && idx < len(m.fields) {
				if m.fields[idx].spec.ReadOnly {
					return m, nil
				}
				for pos, fi := range m.focusOrder {
					if fi == idx {
						m.focusPos = pos
						break
					}
				}
				if m.fields[idx].spec.Checkbox {
					m.fields[idx].checked = !m.fields[idx].checked
				} else if len(m.fields[idx].spec.Options) > 0 {
					m.fields[idx].optIdx = (m.fields[idx].optIdx + 1) % len(m.fields[idx].spec.Options)
				}
				return m, m.applyFocus()
			}
		case !ok || (id != "modal.form" && !strings.HasPrefix(id, "form.")):
			return m.requestCancel()
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m.requestCancel()
		case "tab", "down":
			return m, m.moveFocus(1)
		case "shift+tab", "up":
			return m, m.moveFocus(-1)
		case "enter":
			if m.focusPos == len(m.focusOrder) {
				return m.requestCancel()
			}
			return m.submit()
		}

		if m.focusPos >= 0 && m.focusPos < len(m.focusOrder) {
			idx := m.focusOrder[m.focusPos]
			f := &m.fields[idx]
			if f.spec.Checkbox {
				if msg.String() == " " || msg.String() == "space" || msg.String() == "left" || msg.String() == "right" {
					f.checked = !f.checked
				}
				return m, nil
			}
			if len(f.spec.Options) > 0 {
				switch msg.String() {
				case "left", "h":
					f.optIdx = (f.optIdx - 1 + len(f.spec.Options)) % len(f.spec.Options)
				case "right", "l", " ", "space":
					f.optIdx = (f.optIdx + 1) % len(f.spec.Options)
				}
				return m, nil
			}
			var cmd tea.Cmd
			f.input, cmd = f.input.Update(msg)
			m.errMsg = ""
			return m, cmd
		}
		return m, nil

	default:
		if m.focusPos >= 0 && m.focusPos < len(m.focusOrder) {
			idx := m.focusOrder[m.focusPos]
			if m.fields[idx].isTextInput() {
				var cmd tea.Cmd
				m.fields[idx].input, cmd = m.fields[idx].input.Update(msg)
				return m, cmd
			}
		}
		return m, nil
	}
}

// View renders the modal form centered within width x height and registers
// hit-zones for the container, each field, Cancel, and Submit.
func (m Model) View(width, height int, zones *layout.Registry) string {
	if !m.open {
		return ""
	}
	titleLine := m.styles.ModalTitle.Render(m.title)
	labelW := 16
	for _, f := range m.fields {
		if w := lipgloss.Width(f.spec.Label) + 2; w > labelW && w <= 26 {
			labelW = w
		}
	}
	rowW := labelW + inputWidth + 2

	var rows []string
	rows = append(rows, titleLine)
	relY := 2 + lipgloss.Height(titleLine)

	type fieldZone struct {
		id string
		y  int
	}
	var fzones []fieldZone

	for i, f := range m.fields {
		focused := m.focusPos >= 0 && m.focusPos < len(m.focusOrder) && m.focusOrder[m.focusPos] == i
		lblStyle := m.styles.DetailKey
		if focused {
			lblStyle = m.styles.SectionTitle
		}
		lbl := lblStyle.Width(labelW).Render(f.spec.Label)

		var ctrl string
		switch {
		case f.spec.Checkbox:
			mark := "[ ]"
			if f.checked {
				mark = "[x]"
			}
			ctrl = m.styles.Checkbox.Render(mark)
		case len(f.spec.Options) > 0:
			opt := f.spec.Options[f.optIdx]
			if focused {
				ctrl = m.styles.ButtonActive.Render("◂ " + opt + " ▸")
			} else {
				ctrl = m.styles.Button.Render("  " + opt + "  ")
			}
		case f.spec.ReadOnly:
			ctrl = m.styles.Muted.Render(f.input.Value())
		default:
			ctrl = f.input.View()
		}

		line := lipgloss.JoinHorizontal(lipgloss.Center, lbl, ctrl)
		rows = append(rows, line)
		fzones = append(fzones, fieldZone{id: fmt.Sprintf("form.field.%d", i), y: relY})
		relY += lipgloss.Height(line)
	}

	if m.errMsg != "" {
		errLine := m.styles.BadgeErr.Render(m.errMsg)
		rows = append(rows, "", errLine)
		relY += 1 + lipgloss.Height(errLine)
	}

	cancelStyle := m.styles.Button
	if m.focusPos == len(m.focusOrder) {
		cancelStyle = m.styles.ButtonActive
	} else if m.hovered == "form.cancel" {
		cancelStyle = m.styles.ButtonHover
	}
	submitStyle := m.styles.Button
	if m.focusPos == len(m.focusOrder)+1 {
		submitStyle = m.styles.ButtonActive
	} else if m.hovered == "form.submit" {
		submitStyle = m.styles.ButtonHover
	}
	cancelBtn := cancelStyle.Render("Cancel")
	submitBtn := submitStyle.Render(m.submitLabel)
	buttons := lipgloss.JoinHorizontal(lipgloss.Center, cancelBtn, "  ", submitBtn)

	hint := m.styles.Muted.Render("tab next • ←/→ option • enter submit • esc cancel")
	rows = append(rows, "", buttons, hint)
	btnRelY := relY + 1

	box := m.styles.Modal.Render(strings.Join(rows, "\n"))
	bw, bh := lipgloss.Size(box)
	ox := max((width-bw)/2, 0)
	oy := max((height-bh)/2, 0)

	if zones != nil {
		zones.Register("modal.form", layout.Rect{X: ox, Y: oy, W: bw, H: bh})
		contentX := ox + 3 // border(1) + padding(2)
		for _, fz := range fzones {
			zones.Register(fz.id, layout.Rect{X: contentX, Y: oy + fz.y, W: rowW, H: 1})
		}
		cw := lipgloss.Width(cancelBtn)
		sw := lipgloss.Width(submitBtn)
		zones.Register("form.cancel", layout.Rect{X: contentX, Y: oy + btnRelY, W: cw, H: 1})
		zones.Register("form.submit", layout.Rect{X: contentX + cw + 2, Y: oy + btnRelY, W: sw, H: 1})
	}
	return box
}
