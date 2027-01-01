package tui

import (
	"context"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/toast"
)

func (m App) selectedGroup() (authelia.Group, bool) {
	item, ok := m.dir.Selected()
	if !ok || m.activeTab != TabGroups {
		return authelia.Group{}, false
	}
	for _, g := range m.snap.Groups {
		if g.Name == item.ID {
			return g, true
		}
	}
	return authelia.Group{}, false
}

func (m *App) openCreateGroupForm() tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "name", Label: "Group Name", Placeholder: "devops", Required: true, Validate: authelia.ValidateGroupName},
		{Key: "description", Label: "Description", Placeholder: "Platform operators"},
	}
	return m.openForm("group.create", "New Group", "Create", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		grp := authelia.Group{
			Name:        vals["name"],
			Description: vals["description"],
		}
		return func() tea.Msg {
			err := b.CreateGroup(context.Background(), grp)
			return MutationResultMsg{Gen: gen, Summary: "Created group " + grp.Name, Err: err, Select: grp.Name}
		}
	})
}

func (m *App) openGroupMembersMulti() tea.Cmd {
	g, ok := m.selectedGroup()
	if !ok {
		return nil
	}
	opts := make([]multiselect.Option, 0, len(m.snap.Users))
	for _, u := range m.snap.Users {
		opts = append(opts, multiselect.Option{
			ID:       u.Username,
			Label:    u.Username,
			Detail:   u.DisplayName,
			Selected: slices.Contains(g.Members, u.Username),
		})
	}
	target := g.Name
	m.openMulti("group.members", "Members of "+target, "Space to toggle, Enter to sync across Users & Groups", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		selected := slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.SetGroupMembers(context.Background(), target, selected)
			return MutationResultMsg{Gen: gen, Summary: "Updated members of " + target, Err: err, Select: target}
		}
	})
	return nil
}

func (m *App) openDeleteGroupConfirm() tea.Cmd {
	g, ok := m.selectedGroup()
	if !ok {
		return nil
	}
	if g.Builtin {
		return m.toast.Show("Built-in group "+g.Name+" is protected", toast.KindWarn, 0)
	}
	target := g.Name
	m.openConfirm("group.delete", "Delete group "+target+"?", "Remove this group from all users.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.DeleteGroup(context.Background(), target)
			return MutationResultMsg{Gen: gen, Summary: "Deleted group " + target, Err: err}
		}
	})
	return nil
}
