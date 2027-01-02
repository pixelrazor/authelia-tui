package authelia

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// flexBool unmarshals standard YAML booleans, "true"/"false" strings, and
// tolerates Authelia template placeholders as false.
type flexBool bool

func (b *flexBool) UnmarshalYAML(value *yaml.Node) error {
	var raw string
	if err := value.Decode(&raw); err != nil {
		var bv bool
		if value.Decode(&bv) == nil {
			*b = flexBool(bv)
			return nil
		}
		*b = false
		return nil //nolint:nilerr // tolerate template placeholders as false
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "yes", "on", "1":
		*b = true
	default:
		*b = false
	}
	return nil
}

// flexStringList unmarshals a YAML scalar string, sequence of strings, or
// nested sequence of strings (joining inner AND groups with " & ").
type flexStringList []string

func (f *flexStringList) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var s string
		if err := value.Decode(&s); err != nil {
			return err
		}
		if s = strings.TrimSpace(s); s != "" {
			*f = []string{s}
		}
		return nil
	case yaml.SequenceNode:
		out := make([]string, 0, len(value.Content))
		for _, elem := range value.Content {
			switch elem.Kind {
			case yaml.ScalarNode:
				var s string
				if err := elem.Decode(&s); err != nil {
					return err
				}
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			case yaml.SequenceNode:
				var nested []string
				if err := elem.Decode(&nested); err != nil {
					return err
				}
				parts := make([]string, 0, len(nested))
				for _, p := range nested {
					if p = strings.TrimSpace(p); p != "" {
						parts = append(parts, p)
					}
				}
				if len(parts) > 0 {
					out = append(out, strings.Join(parts, " & "))
				}
			}
		}
		*f = out
		return nil
	default:
		return nil
	}
}

type rawAccessRuleQuery struct {
	Operator string         `yaml:"operator"`
	Key      string         `yaml:"key"`
	Value    flexStringList `yaml:"value"`
}

func (q rawAccessRuleQuery) toAccessRuleQuery() AccessRuleQuery {
	return AccessRuleQuery{
		Operator: q.Operator,
		Key:      q.Key,
		Value:    strings.Join([]string(q.Value), ", "),
	}
}

// flexQueryList unmarshals a sequence or nested sequence of [AccessRuleQuery].
type flexQueryList []AccessRuleQuery

func (f *flexQueryList) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.SequenceNode {
		return nil
	}
	var out []AccessRuleQuery
	for _, elem := range value.Content {
		switch elem.Kind {
		case yaml.MappingNode:
			var q rawAccessRuleQuery
			if err := elem.Decode(&q); err != nil {
				return err
			}
			out = append(out, q.toAccessRuleQuery())
		case yaml.SequenceNode:
			var nested []rawAccessRuleQuery
			if err := elem.Decode(&nested); err != nil {
				return err
			}
			for _, q := range nested {
				out = append(out, q.toAccessRuleQuery())
			}
		}
	}
	*f = out
	return nil
}

type rawAccessRule struct {
	Domain      flexStringList `yaml:"domain"`
	DomainRegex flexStringList `yaml:"domain_regex"`
	Policy      string         `yaml:"policy"`
	Subject     flexStringList `yaml:"subject"`
	Networks    flexStringList `yaml:"networks"`
	Resources   flexStringList `yaml:"resources"`
	Methods     flexStringList `yaml:"methods"`
	Query       flexQueryList  `yaml:"query"`
}

func (r rawAccessRule) toAccessRule(idx int) AccessRule {
	domains := slices.Clone([]string(r.Domain))
	if len(r.DomainRegex) > 0 {
		domains = append(domains, r.DomainRegex...)
	}
	return AccessRule{
		ID:        fmt.Sprintf("rule-%d", idx+1),
		Domains:   domains,
		Policy:    r.Policy,
		Subjects:  slices.Clone([]string(r.Subject)),
		Networks:  slices.Clone([]string(r.Networks)),
		Resources: slices.Clone([]string(r.Resources)),
		Methods:   slices.Clone([]string(r.Methods)),
		Query:     slices.Clone([]AccessRuleQuery(r.Query)),
	}
}

type rawOIDCClient struct {
	ClientID            string         `yaml:"client_id"`
	ClientName          string         `yaml:"client_name"`
	ClientSecret        string         `yaml:"client_secret"`
	Public              flexBool       `yaml:"public"`
	AuthorizationPolicy string         `yaml:"authorization_policy"`
	ConsentMode         string         `yaml:"consent_mode"`
	RequirePKCE         flexBool       `yaml:"require_pkce"`
	PKCEChallengeMethod string         `yaml:"pkce_challenge_method"`
	RedirectURIs        flexStringList `yaml:"redirect_uris"`
	Scopes              flexStringList `yaml:"scopes"`
	GrantTypes          flexStringList `yaml:"grant_types"`
	TokenAuthMethod     string         `yaml:"token_endpoint_auth_method"`
}

func (r rawOIDCClient) toOIDCClient() OIDCClient {
	return OIDCClient{
		ClientID:            r.ClientID,
		ClientName:          r.ClientName,
		Public:              bool(r.Public),
		HasSecret:           strings.TrimSpace(r.ClientSecret) != "",
		AuthorizationPolicy: r.AuthorizationPolicy,
		ConsentMode:         r.ConsentMode,
		RequirePKCE:         bool(r.RequirePKCE),
		PKCEChallengeMethod: r.PKCEChallengeMethod,
		RedirectURIs:        slices.Clone([]string(r.RedirectURIs)),
		Scopes:              slices.Clone([]string(r.Scopes)),
		GrantTypes:          slices.Clone([]string(r.GrantTypes)),
		TokenAuthMethod:     r.TokenAuthMethod,
	}
}

type rawUsersFile struct {
	Users map[string]struct {
		DisplayName string         `yaml:"displayname"`
		Email       string         `yaml:"email"`
		Groups      flexStringList `yaml:"groups"`
		Disabled    bool           `yaml:"disabled"`
		Password    string         `yaml:"password"`
	} `yaml:"users"`
}

type rawConfigFile struct {
	Theme                 string `yaml:"theme"`
	Default2FA            string `yaml:"default_2fa_method"`
	AuthenticationBackend struct {
		File struct {
			Path string `yaml:"path"`
		} `yaml:"file"`
	} `yaml:"authentication_backend"`
	AccessControl struct {
		DefaultPolicy string          `yaml:"default_policy"`
		Rules         []rawAccessRule `yaml:"rules"`
	} `yaml:"access_control"`
	IdentityProviders struct {
		OIDC struct {
			Clients []rawOIDCClient `yaml:"clients"`
		} `yaml:"oidc"`
	} `yaml:"identity_providers"`
}

func resolveUsersFilePath(configPath, rawPath string) string {
	rawPath = strings.TrimSpace(rawPath)
	if rawPath == "" {
		return ""
	}
	cfgDir := filepath.Dir(configPath)
	candidates := []string{rawPath}
	if !filepath.IsAbs(rawPath) {
		candidates = append(candidates, filepath.Join(cfgDir, rawPath))
	}
	candidates = append(candidates, filepath.Join(cfgDir, filepath.Base(rawPath)))
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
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
			Groups:         slices.Clone([]string(entry.Groups)),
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
	UsersFilePath string
	Templated     bool
	Rules         []AccessRule
	OIDCClients   []OIDCClient
	Sections      []ConfigSection
}

func leadingSpaces(line string) int {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}
	return n
}

func startsYAMLBlockScalar(line string) bool {
	trimmed := strings.TrimSpace(stripUnquotedComment(line))
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return false
	}
	// Look for block scalar indicator after ':' or '-' list marker.
	idx := strings.LastIndexAny(trimmed, ":-")
	if idx < 0 || idx+1 >= len(trimmed) {
		return false
	}
	val := strings.TrimSpace(trimmed[idx+1:])
	if val == "" {
		return false
	}
	if val[0] != '|' && val[0] != '>' {
		return false
	}
	for _, ch := range val[1:] {
		if ch != '-' && ch != '+' && (ch < '0' || ch > '9') {
			return false
		}
	}
	return true
}

func stripUnquotedComment(line string) string {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inDouble {
			if escaped {
				escaped = false
				continue
			}
			switch c {
			case '\\':
				escaped = true
			case '"':
				inDouble = false
			}
			continue
		}
		if inSingle {
			if c == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '#':
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return line[:i]
			}
		}
	}
	return line
}

func sanitizeTemplateLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}") {
		return line[:leadingSpaces(line)] + "# authelia-template"
	}
	var out strings.Builder
	out.Grow(len(line))
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inDouble {
			out.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			switch c {
			case '\\':
				escaped = true
			case '"':
				inDouble = false
			}
			continue
		}
		if inSingle {
			out.WriteByte(c)
			if c == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					out.WriteByte('\'')
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			out.WriteString(line[i:])
			break
		}
		if c == '"' {
			inDouble = true
			out.WriteByte(c)
			continue
		}
		if c == '\'' {
			inSingle = true
			out.WriteByte(c)
			continue
		}
		if c == '{' && i+1 < len(line) && line[i+1] == '{' {
			end := strings.Index(line[i+2:], "}}")
			out.WriteString("authelia-template")
			if end < 0 {
				break
			}
			i += 2 + end + 1
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}

// preprocessAutheliaTemplateYAML replaces unquoted Go template expressions in
// memory only (never reading or evaluating secret files) so standard YAML
// parsing can inspect Authelia configs that use {{ secret ... }} / {{ env ... }}.
func preprocessAutheliaTemplateYAML(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	inBlock := false
	blockParentIndent := 0
	for i, line := range lines {
		if inBlock {
			if strings.TrimSpace(line) == "" || leadingSpaces(line) > blockParentIndent {
				continue
			}
			inBlock = false
		}
		if startsYAMLBlockScalar(line) {
			inBlock = true
			blockParentIndent = leadingSpaces(line)
			continue
		}
		if strings.Contains(line, "{{") {
			lines[i] = sanitizeTemplateLine(line)
		}
	}
	return []byte(strings.Join(lines, "\n"))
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
	templated := false
	if err := yaml.Unmarshal(data, &raw); err != nil {
		if !bytes.Contains(data, []byte("{{")) {
			return ConfigSummary{}, fmt.Errorf("parse config file %q: %w", path, err)
		}
		raw = rawConfigFile{}
		if retryErr := yaml.Unmarshal(preprocessAutheliaTemplateYAML(data), &raw); retryErr != nil {
			return ConfigSummary{}, fmt.Errorf("parse config file %q: %w", path, err)
		}
		templated = true
	}
	defPolicy := raw.AccessControl.DefaultPolicy
	if defPolicy == "" {
		defPolicy = "deny"
	}
	rules := make([]AccessRule, len(raw.AccessControl.Rules))
	for i, rr := range raw.AccessControl.Rules {
		rules[i] = rr.toAccessRule(i)
	}
	clients := make([]OIDCClient, 0, len(raw.IdentityProviders.OIDC.Clients))
	for _, entry := range raw.IdentityProviders.OIDC.Clients {
		clients = append(clients, entry.toOIDCClient())
	}
	usersFilePath := resolveUsersFilePath(path, raw.AuthenticationBackend.File.Path)
	generalFields := []KeyValue{
		{Key: "theme", Value: raw.Theme},
		{Key: "default_2fa_method", Value: raw.Default2FA},
	}
	if templated {
		generalFields = append(generalFields, KeyValue{
			Key:   "template_filters",
			Value: "detected (read-only write guard)",
		})
	}
	sections := []ConfigSection{
		{
			Name:    "access_control",
			Summary: fmt.Sprintf("default: %s (%d rules)", defPolicy, len(rules)),
			Status:  "OK",
			Fields: []KeyValue{
				{Key: "default_policy", Value: defPolicy},
				{Key: "rules_count", Value: fmt.Sprintf("%d", len(rules))},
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
			Fields:  generalFields,
		},
	}
	return ConfigSummary{
		DefaultPolicy: defPolicy,
		UsersFilePath: usersFilePath,
		Templated:     templated,
		Rules:         rules,
		OIDCClients:   clients,
		Sections:      sections,
	}, nil
}
