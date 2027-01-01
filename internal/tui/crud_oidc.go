package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
)

func (m App) selectedOIDCClient() (authelia.OIDCClient, bool) {
	item, ok := m.dir.Selected()
	if !ok || m.activeTab != TabOIDC {
		return authelia.OIDCClient{}, false
	}
	for _, c := range m.snap.OIDCClients {
		if c.ClientID == item.ID {
			return c, true
		}
	}
	return authelia.OIDCClient{}, false
}

func oidcFormFields(c authelia.OIDCClient, isEdit bool) []form.FieldSpec {
	pub := "false"
	if c.Public {
		pub = "true"
	}
	pkce := "true"
	if isEdit && !c.RequirePKCE {
		pkce = "false"
	}
	return []form.FieldSpec{
		{Key: "client_id", Label: "Client ID", Placeholder: "nextcloud", Value: c.ClientID, Required: true, ReadOnly: isEdit},
		{Key: "client_name", Label: "Client Name", Placeholder: "Nextcloud", Value: c.ClientName, Required: true},
		{Key: "public", Label: "Public Client", Checkbox: true, Value: pub},
		{Key: "authorization_policy", Label: "Auth Policy", Value: defaultStr(c.AuthorizationPolicy, "two_factor"), Options: []string{"one_factor", "two_factor", "deny"}},
		{Key: "consent_mode", Label: "Consent Mode", Value: defaultStr(c.ConsentMode, "pre-configured"), Options: []string{"auto", "explicit", "pre-configured", "implicit"}},
		{Key: "require_pkce", Label: "Require PKCE", Checkbox: true, Value: pkce},
		{Key: "redirect_uris", Label: "Redirect URIs", Placeholder: "https://app.example.com/callback", Value: strings.Join(c.RedirectURIs, ", "), Required: true},
		{Key: "scopes", Label: "Scopes", Placeholder: "openid, profile, email, groups", Value: defaultStr(strings.Join(c.Scopes, ", "), "openid, profile, email, groups")},
	}
}

func parseOIDCForm(id string, vals map[string]string, hasSecret bool) authelia.OIDCClient {
	isPub := vals["public"] == "true"
	reqPKCE := vals["require_pkce"] == "true"
	method := ""
	if reqPKCE {
		method = "S256"
	}
	authMethod := "client_secret_basic"
	if isPub {
		authMethod = "none"
		hasSecret = false
	}
	return authelia.OIDCClient{
		ClientID:            id,
		ClientName:          vals["client_name"],
		Public:              isPub,
		HasSecret:           hasSecret,
		AuthorizationPolicy: vals["authorization_policy"],
		ConsentMode:         vals["consent_mode"],
		RequirePKCE:         reqPKCE,
		PKCEChallengeMethod: method,
		TokenAuthMethod:     authMethod,
		RedirectURIs:        splitCSV(vals["redirect_uris"]),
		Scopes:              splitCSV(vals["scopes"]),
		GrantTypes:          []string{"authorization_code"},
	}
}

func (m *App) openCreateOIDCForm() tea.Cmd {
	return m.openForm("oidc.create", "New OIDC Client", "Create", oidcFormFields(authelia.OIDCClient{}, false), func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		client := parseOIDCForm(vals["client_id"], vals, vals["public"] != "true")
		return func() tea.Msg {
			err := b.CreateOIDCClient(context.Background(), client)
			return MutationResultMsg{Gen: gen, Summary: "Created OIDC client " + client.ClientID, Err: err, Select: client.ClientID}
		}
	})
}

func (m *App) openEditOIDCForm() tea.Cmd {
	c, ok := m.selectedOIDCClient()
	if !ok {
		return nil
	}
	id := c.ClientID
	hasSecret := c.HasSecret
	return m.openForm("oidc.edit", "Edit OIDC Client: "+id, "Save", oidcFormFields(c, true), func(a *App, vals map[string]string) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		client := parseOIDCForm(id, vals, hasSecret)
		client.GrantTypes = c.GrantTypes
		return func() tea.Msg {
			err := b.UpdateOIDCClient(context.Background(), client)
			return MutationResultMsg{Gen: gen, Summary: "Updated OIDC client " + id, Err: err, Select: id}
		}
	})
}

func (m *App) openDeleteOIDCConfirm() tea.Cmd {
	c, ok := m.selectedOIDCClient()
	if !ok {
		return nil
	}
	id := c.ClientID
	m.openConfirm("oidc.delete", "Delete OIDC client "+id+"?", "Relying parties using "+id+" will no longer be able to sign in.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			err := b.DeleteOIDCClient(context.Background(), id)
			return MutationResultMsg{Gen: gen, Summary: "Deleted OIDC client " + id, Err: err}
		}
	})
	return nil
}
