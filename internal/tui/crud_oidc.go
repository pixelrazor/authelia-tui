package tui

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/form"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/multiselect"
	"github.com/pixelrazor/authelia-tui/internal/tui/components/toast"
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

func (m *App) openRotateOIDCSecretConfirm() tea.Cmd {
	c, ok := m.selectedOIDCClient()
	if !ok {
		return nil
	}
	if c.Public {
		return m.toast.Show("Public client "+c.ClientID+" cannot have a secret", toast.KindWarn, 0)
	}
	id := c.ClientID
	m.openConfirm("oidc.rotate_secret", "Rotate secret for "+id+"?", "Existing client secret digest will be replaced with a new PBKDF2-SHA512 hash.", func(a *App, confirmed bool) tea.Cmd {
		if !confirmed {
			return nil
		}
		gen := a.sessionGen
		b := a.backend
		return func() tea.Msg {
			secret, err := b.RotateOIDCClientSecret(context.Background(), id)
			return OIDCSecretRotatedMsg{Gen: gen, ClientID: id, Secret: secret, Err: err}
		}
	})
	return nil
}

func (m *App) openOIDCScopesMulti() tea.Cmd {
	c, ok := m.selectedOIDCClient()
	if !ok {
		return nil
	}
	allScopes := []string{"openid", "profile", "email", "groups", "address", "phone", "offline_access", "authelia.bearer.authz"}
	opts := make([]multiselect.Option, 0, len(allScopes))
	for _, sc := range allScopes {
		opts = append(opts, multiselect.Option{
			ID:       sc,
			Label:    sc,
			Selected: slices.Contains(c.Scopes, sc),
		})
	}
	id := c.ClientID
	m.openMulti("oidc.scopes", "Scopes for "+id, "Space to toggle, Enter to save scopes", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		selected := slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.SetOIDCClientScopes(context.Background(), id, selected)
			return MutationResultMsg{Gen: gen, Summary: "Updated scopes for " + id, Err: err, Select: id}
		}
	})
	return nil
}

func (m *App) openOIDCGrantsMulti() tea.Cmd {
	c, ok := m.selectedOIDCClient()
	if !ok {
		return nil
	}
	allGrants := []string{
		"authorization_code",
		"refresh_token",
		"client_credentials",
		"urn:ietf:params:oauth:grant-type:device_code",
	}
	opts := make([]multiselect.Option, 0, len(allGrants))
	for _, gr := range allGrants {
		opts = append(opts, multiselect.Option{
			ID:       gr,
			Label:    gr,
			Selected: slices.Contains(c.GrantTypes, gr),
		})
	}
	id := c.ClientID
	m.openMulti("oidc.grants", "Grant types for "+id, "Space to toggle, Enter to save grant_types", opts, func(a *App, res multiselect.SubmitMsg) tea.Cmd {
		gen := a.sessionGen
		b := a.backend
		selected := slices.Clone(res.Selected)
		return func() tea.Msg {
			err := b.SetOIDCClientGrants(context.Background(), id, selected)
			return MutationResultMsg{Gen: gen, Summary: "Updated grant types for " + id, Err: err, Select: id}
		}
	})
	return nil
}
