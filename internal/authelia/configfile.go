package authelia

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

type rawUsersFile struct {
	Users map[string]struct {
		DisplayName string   `yaml:"displayname"`
		Email       string   `yaml:"email"`
		Groups      []string `yaml:"groups"`
		Disabled    bool     `yaml:"disabled"`
		Password    string   `yaml:"password"`
	} `yaml:"users"`
}

type rawConfigFile struct {
	Theme         string `yaml:"theme"`
	Default2FA    string `yaml:"default_2fa_method"`
	AccessControl struct {
		DefaultPolicy string       `yaml:"default_policy"`
		Rules         []AccessRule `yaml:"rules"`
	} `yaml:"access_control"`
	IdentityProviders struct {
		OIDC struct {
			Clients []struct {
				OIDCClient   `yaml:",inline"`
				ClientSecret string `yaml:"client_secret"`
			} `yaml:"clients"`
		} `yaml:"oidc"`
	} `yaml:"identity_providers"`
}

// LoadUsersFile reads an Authelia users_database.yml file and returns sorted
// [User] records without exposing stored password hashes.
func LoadUsersFile(ctx context.Context, path string) ([]User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// #nosec G304 -- users_database.yml path is explicitly configured by the user.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read users file %q: %w", path, err)
	}
	var raw rawUsersFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse users file %q: %w", path, err)
	}
	users := make([]User, 0, len(raw.Users))
	for uname, entry := range raw.Users {
		scheme := PasswordScheme(entry.Password)
		users = append(users, User{
			Username:       uname,
			DisplayName:    entry.DisplayName,
			Email:          entry.Email,
			Groups:         slices.Clone(entry.Groups),
			Disabled:       entry.Disabled,
			PasswordSet:    entry.Password != "",
			PasswordScheme: scheme,
		})
	}
	slices.SortFunc(users, func(a, b User) int {
		return strings.Compare(a.Username, b.Username)
	})
	return users, nil
}

// ConfigSummary captures key sections read from configuration.yml.
type ConfigSummary struct {
	DefaultPolicy string
	Rules         []AccessRule
	OIDCClients   []OIDCClient
	Sections      []ConfigSection
}

// LoadConfigSummary reads configuration.yml into a structured [ConfigSummary]
// for inspection and validation.
func LoadConfigSummary(ctx context.Context, path string) (ConfigSummary, error) {
	if err := ctx.Err(); err != nil {
		return ConfigSummary{}, err
	}
	// #nosec G304 -- configuration.yml path is explicitly configured by the user.
	data, err := os.ReadFile(path)
	if err != nil {
		return ConfigSummary{}, fmt.Errorf("read config file %q: %w", path, err)
	}
	var raw rawConfigFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return ConfigSummary{}, fmt.Errorf("parse config file %q: %w", path, err)
	}
	defPolicy := raw.AccessControl.DefaultPolicy
	if defPolicy == "" {
		defPolicy = "deny"
	}
	for i := range raw.AccessControl.Rules {
		if raw.AccessControl.Rules[i].ID == "" {
			raw.AccessControl.Rules[i].ID = fmt.Sprintf("rule-%d", i+1)
		}
	}
	clients := make([]OIDCClient, 0, len(raw.IdentityProviders.OIDC.Clients))
	for _, entry := range raw.IdentityProviders.OIDC.Clients {
		c := entry.OIDCClient
		c.HasSecret = strings.TrimSpace(entry.ClientSecret) != ""
		clients = append(clients, c)
	}
	sections := []ConfigSection{
		{
			Name:    "access_control",
			Summary: fmt.Sprintf("default: %s (%d rules)", defPolicy, len(raw.AccessControl.Rules)),
			Status:  "OK",
			Fields: []KeyValue{
				{Key: "default_policy", Value: defPolicy},
				{Key: "rules_count", Value: fmt.Sprintf("%d", len(raw.AccessControl.Rules))},
			},
		},
		{
			Name:    "identity_providers.oidc",
			Summary: fmt.Sprintf("%d registered clients", len(raw.IdentityProviders.OIDC.Clients)),
			Status:  "OK",
			Fields: []KeyValue{
				{Key: "clients_count", Value: fmt.Sprintf("%d", len(raw.IdentityProviders.OIDC.Clients))},
			},
		},
		{
			Name:    "general",
			Summary: fmt.Sprintf("theme: %s", raw.Theme),
			Status:  "OK",
			Fields: []KeyValue{
				{Key: "theme", Value: raw.Theme},
				{Key: "default_2fa_method", Value: raw.Default2FA},
			},
		},
	}
	return ConfigSummary{
		DefaultPolicy: defPolicy,
		Rules:         raw.AccessControl.Rules,
		OIDCClients:   clients,
		Sections:      sections,
	}, nil
}
