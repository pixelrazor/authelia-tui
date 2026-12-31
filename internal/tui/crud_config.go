package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

func (m *App) validateConfigCmd() tea.Cmd {
	gen := m.sessionGen
	b := m.backend
	return func() tea.Msg {
		issues, err := b.ValidateConfig(context.Background())
		return ConfigValidatedMsg{Gen: gen, Issues: issues, Err: err}
	}
}

func (m *App) checkHealthCmd() tea.Cmd {
	gen := m.sessionGen
	b := m.backend
	return func() tea.Msg {
		h, err := b.CheckHealth(context.Background())
		return HealthCheckedMsg{Gen: gen, Health: h, Err: err}
	}
}
