// Package oidc adapts [authelia.OIDCClient] records into [directory.Item] entries.
package oidc

import (
	"fmt"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
	"github.com/pixelrazor/authelia-tui/internal/tui/views/directory"
)

// BuildItems converts registered OIDC clients into [directory.Item] rows.
func BuildItems(clients []authelia.OIDCClient) []directory.Item {
	items := make([]directory.Item, 0, len(clients))
	for _, c := range clients {
		kind := "confidential"
		badge := "conf"
		if c.Public {
			kind = "public (no secret)"
			badge = "pub"
		}
		secret := "none"
		if c.HasSecret {
			secret = "hashed (hidden)"
		}
		pkce := "optional"
		if c.RequirePKCE {
			pkce = "required"
			if c.PKCEChallengeMethod != "" {
				pkce += " (" + c.PKCEChallengeMethod + ")"
			}
		}
		items = append(items, directory.Item{
			ID:    c.ClientID,
			Label: fmt.Sprintf("%s [%s]", c.ClientName, badge),
			Title: c.ClientName + " (" + c.ClientID + ")",
			Fields: []directory.Field{
				{Key: "client_id", Value: c.ClientID},
				{Key: "client_name", Value: c.ClientName},
				{Key: "client_type", Value: kind},
				{Key: "client_secret", Value: secret},
				{Key: "authorization_policy", Value: c.AuthorizationPolicy},
				{Key: "consent_mode", Value: c.ConsentMode},
				{Key: "pkce_enforcement", Value: pkce},
				{Key: "token_endpoint_auth_method", Value: valueOrDash(c.TokenAuthMethod)},
				{Key: "redirect_uris", Value: strings.Join(c.RedirectURIs, ", ")},
				{Key: "scopes", Value: strings.Join(c.Scopes, ", ")},
				{Key: "grant_types", Value: strings.Join(c.GrantTypes, ", ")},
			},
		})
	}
	return items
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
