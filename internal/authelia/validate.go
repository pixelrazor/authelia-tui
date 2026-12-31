package authelia

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var (
	validPolicies = []string{"bypass", "one_factor", "two_factor", "deny"}
	validConsent  = []string{"auto", "explicit", "implicit", "pre-configured"}
	namePattern   = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

// ValidateURL verifies that raw is an absolute http or https URL with a host.
func ValidateURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("url must not be empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid url %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported url scheme %q (expected http or https)", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("url %q is missing host", raw)
	}
	if u.User != nil {
		return errors.New("url must not contain embedded credentials")
	}
	return nil
}

// ValidateUsername checks that username is non-empty and contains safe characters.
func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return errors.New("username must not be empty")
	}
	if len(username) > 64 {
		return errors.New("username must be at most 64 characters")
	}
	if !namePattern.MatchString(username) {
		return errors.New("username may only contain letters, digits, '.', '_', and '-'")
	}
	return nil
}

// ValidateGroupName checks that name is non-empty and uses safe identifier characters.
func ValidateGroupName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("group name must not be empty")
	}
	if len(name) > 64 {
		return errors.New("group name must be at most 64 characters")
	}
	if !namePattern.MatchString(name) {
		return errors.New("group name may only contain letters, digits, '.', '_', and '-'")
	}
	return nil
}

// ValidateAccessRule validates policy, domains, CIDRs, resource regexes, and
// subject prefixes on rule.
func ValidateAccessRule(rule AccessRule) error {
	if len(rule.Domains) == 0 {
		return errors.New("access rule must specify at least one domain")
	}
	if !slices.Contains(validPolicies, rule.Policy) {
		return fmt.Errorf("invalid policy %q (expected bypass, one_factor, two_factor, or deny)", rule.Policy)
	}
	for _, subj := range rule.Subjects {
		subj = strings.TrimSpace(subj)
		if subj == "" {
			continue
		}
		if !strings.HasPrefix(subj, "user:") &&
			!strings.HasPrefix(subj, "group:") &&
			!strings.HasPrefix(subj, "oauth2:client:") {
			return fmt.Errorf("invalid subject %q (expected user:, group:, or oauth2:client: prefix)", subj)
		}
	}
	for _, n := range rule.Networks {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(n); err != nil {
			if net.ParseIP(n) == nil && !namePattern.MatchString(n) {
				return fmt.Errorf("invalid network entry %q", n)
			}
		}
	}
	for _, pat := range rule.Resources {
		if _, err := regexp.Compile(pat); err != nil {
			return fmt.Errorf("invalid resource regex %q: %w", pat, err)
		}
	}
	return nil
}

// ValidateOIDCClient validates required metadata, consent mode, and redirect URIs.
func ValidateOIDCClient(client OIDCClient) error {
	if strings.TrimSpace(client.ClientID) == "" {
		return errors.New("client_id must not be empty")
	}
	if !namePattern.MatchString(client.ClientID) {
		return errors.New("client_id may only contain letters, digits, '.', '_', and '-'")
	}
	if strings.TrimSpace(client.ClientName) == "" {
		return errors.New("client_name must not be empty")
	}
	if client.AuthorizationPolicy != "" && !slices.Contains(validPolicies, client.AuthorizationPolicy) {
		return fmt.Errorf("invalid authorization_policy %q", client.AuthorizationPolicy)
	}
	if client.ConsentMode != "" && !slices.Contains(validConsent, client.ConsentMode) {
		return fmt.Errorf("invalid consent_mode %q", client.ConsentMode)
	}
	if len(client.RedirectURIs) == 0 {
		return errors.New("at least one redirect_uri is required")
	}
	for _, ru := range client.RedirectURIs {
		if _, err := url.ParseRequestURI(strings.TrimSpace(ru)); err != nil {
			return fmt.Errorf("invalid redirect_uri %q: %w", ru, err)
		}
	}
	return nil
}

// ValidateSnapshot runs structural validation checks across an Authelia
// [Snapshot] and returns all discovered issues.
func ValidateSnapshot(snap Snapshot) []ValidationIssue {
	var issues []ValidationIssue

	if !slices.Contains(validPolicies, snap.Server.DefaultPolicy) {
		issues = append(issues, ValidationIssue{
			Severity: "error",
			Section:  "access_control.default_policy",
			Message:  fmt.Sprintf("unsupported default_policy %q", snap.Server.DefaultPolicy),
		})
	} else if snap.Server.DefaultPolicy == "bypass" {
		issues = append(issues, ValidationIssue{
			Severity: "warning",
			Section:  "access_control.default_policy",
			Message:  "default_policy is set to bypass; deny is recommended for production",
		})
	}

	for i, rule := range snap.Rules {
		if err := ValidateAccessRule(rule); err != nil {
			issues = append(issues, ValidationIssue{
				Severity: "error",
				Section:  fmt.Sprintf("access_control.rules[%d]", i),
				Message:  err.Error(),
			})
		}
	}

	seenClients := make(map[string]struct{}, len(snap.OIDCClients))
	for i, client := range snap.OIDCClients {
		if err := ValidateOIDCClient(client); err != nil {
			issues = append(issues, ValidationIssue{
				Severity: "error",
				Section:  fmt.Sprintf("identity_providers.oidc.clients[%d]", i),
				Message:  err.Error(),
			})
		}
		if _, dup := seenClients[client.ClientID]; dup {
			issues = append(issues, ValidationIssue{
				Severity: "error",
				Section:  fmt.Sprintf("identity_providers.oidc.clients[%d]", i),
				Message:  fmt.Sprintf("duplicate client_id %q", client.ClientID),
			})
		}
		seenClients[client.ClientID] = struct{}{}
		if client.Public && client.HasSecret {
			issues = append(issues, ValidationIssue{
				Severity: "error",
				Section:  "identity_providers.oidc.clients." + client.ClientID,
				Message:  "public clients must not define a client_secret",
			})
		}
		if client.ConsentMode == "implicit" {
			issues = append(issues, ValidationIssue{
				Severity: "warning",
				Section:  "identity_providers.oidc.clients." + client.ClientID,
				Message:  "implicit consent skips user consent confirmation",
			})
		}
	}

	return issues
}
