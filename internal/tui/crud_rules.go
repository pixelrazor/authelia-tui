package tui

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
)

func (m App) selectedRule() (authelia.AccessRule, bool) {
	item, ok := m.dir.Selected()
	if !ok || m.activeTab != TabRules {
		return authelia.AccessRule{}, false
	}
	for _, r := range m.snap.Rules {
		if r.ID == item.ID {
			return r, true
		}
	}
	return authelia.AccessRule{}, false
}

func ruleFormFields(r authelia.AccessRule) []form.FieldSpec {
	return []form.FieldSpec{
		{Key: "domains", Label: "Domains", Placeholder: "app.example.com, *.internal", Value: strings.Join(r.Domains, ", "), Required: true},
		{Key: "policy", Label: "Policy", Value: defaultStr(r.Policy, "two_factor"), Options: []string{"bypass", "one_factor", "two_factor", "deny"}},
		{Key: "subjects", Label: "Subjects", Placeholder: "group:admins, user:alice", Value: strings.Join(r.Subjects, ", ")},
		{Key: "networks", Label: "Networks", Placeholder: "10.0.0.0/8", Value: strings.Join(r.Networks, ", ")},
		{Key: "resources", Label: "Resources", Placeholder: "^/api/.*", Value: strings.Join(r.Resources, ", ")},
		{Key: "methods", Label: "Methods", Placeholder: "GET, POST", Value: strings.Join(r.Methods, ", ")},
		{Key: "note", Label: "Note", Placeholder: "Optional description", Value: r.Note},
	}
}

func parseRuleForm(id string, vals map[string]string) authelia.AccessRule {
	return authelia.AccessRule{
		ID:        id,
		Domains:   splitCSV(vals["domains"]),
		Policy:    vals["policy"],
		Subjects:  splitCSV(vals["subjects"]),
		Networks:  splitCSV(vals["networks"]),
		Resources: splitCSV(vals["resources"]),
		Methods:   splitCSV(vals["methods"]),
		Note:      vals["note"],
	}
}

func (m *App) openCreateRuleForm() tea.Cmd {
	return m.openForm("rule.create", "New Access Rule", "Create", ruleFormFields(authelia.AccessRule{}), func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		rule := parseRuleForm("", vals)
		return func() tea.Msg {
			err := b.CreateRule(context.Background(), rule)
			return MutationResultMsg{Gen: gen, Summary: "Created rule for " + strings.Join(rule.Domains, ", "), Err: err}
		}
	})
}

func (m *App) openEditRuleForm() tea.Cmd {
	r, ok := m.selectedRule()
	if !ok {
		return nil
	}
	id := r.ID
	return m.openForm("rule.edit", "Edit Access Rule", "Save", ruleFormFields(r), func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		rule := parseRuleForm(id, vals)
		return func() tea.Msg {
			err := b.UpdateRule(context.Background(), rule)
			return MutationResultMsg{Gen: gen, Summary: "Updated rule " + id, Err: err, Select: id}
		}
	})
}

func (m *App) openDeleteRuleConfirm() tea.Cmd {
	r, ok := m.selectedRule()
	if !ok {
		return nil
	}
	id := r.ID
	m.openConfirm("rule.delete", "Delete rule?", "Remove rule matching "+strings.Join(r.Domains, ", ")+".", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.DeleteRule(context.Background(), id)
			return MutationResultMsg{Gen: gen, Summary: "Deleted rule " + id, Err: err}
		}
	})
	return nil
}

func (m *App) moveSelectedRule(delta int) tea.Cmd {
	r, ok := m.selectedRule()
	if !ok {
		return nil
	}
	gen := m.sessionGen
	b := m.backend
	id := r.ID
	label := "Moved rule down"
	if delta < 0 {
		label = "Moved rule up"
	}
	return func() tea.Msg {
		err := b.MoveRule(context.Background(), id, delta)
		return MutationResultMsg{Gen: gen, Summary: label, Err: err, Select: id}
	}
}

func (m *App) openCheckPolicyForm() tea.Cmd {
	fields := []form.FieldSpec{
		{Key: "url", Label: "Request URL", Placeholder: "https://grafana.example.com/", Value: "https://grafana.example.com/", Required: true, Validate: authelia.ValidateURL},
		{Key: "method", Label: "HTTP Method", Value: "GET", Options: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD"}},
		{Key: "username", Label: "Username", Placeholder: "alice", Value: "alice"},
		{Key: "ip", Label: "Client IP", Placeholder: "10.0.4.12", Value: "10.0.4.12"},
	}
	return m.openForm("rule.check", "Check Access Policy", "Evaluate", fields, func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		req := authelia.PolicyCheckRequest{
			URL:      vals["url"],
			Method:   vals["method"],
			Username: vals["username"],
			IP:       vals["ip"],
		}
		return func() tea.Msg {
			res, err := b.CheckPolicy(context.Background(), req)
			return PolicyCheckDoneMsg{Gen: gen, Result: res, Err: err}
		}
	})
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func defaultStr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func (m *App) openRuleSubjectsMulti() tea.Cmd {
	r, ok := m.selectedRule()
	if !ok {
		return nil
	}
	var opts []multiselect.Option
	for _, g := range m.snap.Groups {
		subj := "group:" + g.Name
		opts = append(opts, multiselect.Option{
			ID:       subj,
			Label:    subj,
			Detail:   "group",
			Selected: slices.Contains(r.Subjects, subj),
		})
	}
	for _, u := range m.snap.Users {
		subj := "user:" + u.Username
		opts = append(opts, multiselect.Option{
			ID:       subj,
			Label:    subj,
			Detail:   u.DisplayName,
			Selected: slices.Contains(r.Subjects, subj),
		})
	}
	ruleCopy := r
	m.openMulti("rule.subjects", "Subjects for "+r.ID, "Space to toggle, Enter to update rule", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		ruleCopy.Subjects = slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.UpdateRule(context.Background(), ruleCopy)
			return MutationResultMsg{Gen: gen, Summary: "Updated subjects for " + ruleCopy.ID, Err: err, Select: ruleCopy.ID}
		}
	})
	return nil
}

func (m *App) openRuleMethodsMulti() tea.Cmd {
	r, ok := m.selectedRule()
	if !ok {
		return nil
	}
	methods := []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	opts := make([]multiselect.Option, 0, len(methods))
	for _, meth := range methods {
		opts = append(opts, multiselect.Option{
			ID:       meth,
			Label:    meth,
			Selected: slices.Contains(r.Methods, meth),
		})
	}
	ruleCopy := r
	m.openMulti("rule.methods", "HTTP Methods for "+r.ID, "Leave empty to match all methods", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		ruleCopy.Methods = slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.UpdateRule(context.Background(), ruleCopy)
			return MutationResultMsg{Gen: gen, Summary: "Updated methods for " + ruleCopy.ID, Err: err, Select: ruleCopy.ID}
		}
	})
	return nil
}
