package tui

import "charm.land/bubbles/v2/key"

// KeyMap defines global and contextual keybindings implementing
// bubbles/v2/help.KeyMap.
type KeyMap struct {
	Tabs    key.Binding
	Up      key.Binding
	Down    key.Binding
	Filter  key.Binding
	New     key.Binding
	Edit    key.Binding
	Delete  key.Binding
	Groups  key.Binding
	Check   key.Binding
	Palette key.Binding
	Theme   key.Binding
	Logs    key.Binding
	Help    key.Binding
	Quit    key.Binding
}

// DefaultKeyMap returns the default workspace [KeyMap].
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Tabs:    key.NewBinding(key.WithKeys("left", "right", "h", "l"), key.WithHelp("←/→", "tabs")),
		Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Filter:  key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		New:     key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
		Edit:    key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Delete:  key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Groups:  key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "groups/members")),
		Check:   key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "check policy")),
		Palette: key.NewBinding(key.WithKeys("ctrl+p", ":"), key.WithHelp("ctrl+p", "palette")),
		Theme:   key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "themes")),
		Logs:    key.NewBinding(key.WithKeys("~"), key.WithHelp("~", "logs")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp returns concise bindings shown in compact mode.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Filter, k.New, k.Edit, k.Delete, k.Palette, k.Theme, k.Help, k.Quit}
}

// FullHelp returns grouped bindings shown when help is expanded.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Tabs, k.Up, k.Down, k.Filter},
		{k.New, k.Edit, k.Delete, k.Groups},
		{k.Check, k.Palette, k.Theme, k.Logs},
		{k.Help, k.Quit},
	}
}
