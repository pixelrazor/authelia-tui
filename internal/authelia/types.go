// Package authelia provides typed domain models, configuration/rule validators,
// an ordered access-control policy evaluator, a read-only YAML loader, and a
// hardened HTTP portal client for Authelia.
package authelia

import "time"

// User represents an Authelia user account from users_database.yml or the
// v4.40+ Admin API. Password digests are never exposed in plaintext.
type User struct {
	Username       string   `json:"username" yaml:"-"`
	DisplayName    string   `json:"display_name" yaml:"displayname"`
	Email          string   `json:"email" yaml:"email"`
	Groups         []string `json:"groups" yaml:"groups"`
	Disabled       bool     `json:"disabled" yaml:"disabled"`
	HasTOTP        bool     `json:"has_totp" yaml:"-"`
	WebAuthnCount  int      `json:"webauthn_count" yaml:"-"`
	Preferred2FA   string   `json:"preferred_2fa,omitempty" yaml:"-"`
	Locale         string   `json:"locale,omitempty" yaml:"locale,omitempty"`
	PasswordSet    bool     `json:"password_set" yaml:"-"`
	PasswordScheme string   `json:"password_scheme,omitempty" yaml:"-"`
	LastLogin      string   `json:"last_login,omitempty" yaml:"-"`
}

// Group represents a named user group synchronized with [User.Groups] and
// [AccessRule.Subjects].
type Group struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Members     []string `json:"members"`
	Builtin     bool     `json:"builtin,omitempty"`
}

// AccessRuleQuery models a single query-parameter match condition in an
// [AccessRule].
type AccessRuleQuery struct {
	Operator string `json:"operator,omitempty" yaml:"operator,omitempty"`
	Key      string `json:"key" yaml:"key"`
	Value    string `json:"value,omitempty" yaml:"value,omitempty"`
}

// AccessRule represents one ordered rule under access_control.rules.
type AccessRule struct {
	ID        string            `json:"id" yaml:"-"`
	Domains   []string          `json:"domain" yaml:"domain,omitempty"`
	Policy    string            `json:"policy" yaml:"policy"`
	Subjects  []string          `json:"subject,omitempty" yaml:"subject,omitempty"`
	Networks  []string          `json:"networks,omitempty" yaml:"networks,omitempty"`
	Resources []string          `json:"resources,omitempty" yaml:"resources,omitempty"`
	Methods   []string          `json:"methods,omitempty" yaml:"methods,omitempty"`
	Query     []AccessRuleQuery `json:"query,omitempty" yaml:"query,omitempty"`
	Note      string            `json:"note,omitempty" yaml:"-"`
}

// OIDCClient represents a registered OpenID Connect 1.0 client under
// identity_providers.oidc.clients.
type OIDCClient struct {
	ClientID            string   `json:"client_id" yaml:"client_id"`
	ClientName          string   `json:"client_name" yaml:"client_name"`
	Public              bool     `json:"public" yaml:"public"`
	HasSecret           bool     `json:"has_secret" yaml:"-"`
	AuthorizationPolicy string   `json:"authorization_policy" yaml:"authorization_policy"`
	ConsentMode         string   `json:"consent_mode" yaml:"consent_mode"`
	RequirePKCE         bool     `json:"require_pkce" yaml:"require_pkce"`
	PKCEChallengeMethod string   `json:"pkce_challenge_method,omitempty" yaml:"pkce_challenge_method,omitempty"`
	RedirectURIs        []string `json:"redirect_uris" yaml:"redirect_uris"`
	Scopes              []string `json:"scopes" yaml:"scopes"`
	GrantTypes          []string `json:"grant_types" yaml:"grant_types"`
	TokenAuthMethod     string   `json:"token_endpoint_auth_method,omitempty" yaml:"token_endpoint_auth_method,omitempty"`
}

// SessionRecord describes an active authenticated session.
type SessionRecord struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	IP           string    `json:"ip"`
	UserAgent    string    `json:"user_agent"`
	AuthLevel    string    `json:"auth_level"`
	CreatedAt    time.Time `json:"created_at"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current,omitempty"`
}

// TOTPConfig summarizes a user's registered TOTP authenticator without
// exposing its shared secret.
type TOTPConfig struct {
	Username  string    `json:"username"`
	Issuer    string    `json:"issuer"`
	Algorithm string    `json:"algorithm"`
	Digits    int       `json:"digits"`
	Period    int       `json:"period"`
	CreatedAt time.Time `json:"created_at"`
}

// WebAuthnCredential describes a registered security key or passkey.
type WebAuthnCredential struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Description   string    `json:"description"`
	Attachment    string    `json:"attachment"`
	Discoverable  bool      `json:"discoverable"`
	SignCount     uint32    `json:"sign_count"`
	CreatedAt     time.Time `json:"created_at"`
	LastUsedAt    time.Time `json:"last_used_at,omitempty"`
	Authenticator string    `json:"authenticator,omitempty"`
}

// RecoveryCodesStatus reports a user's one-time recovery code inventory.
type RecoveryCodesStatus struct {
	Username    string    `json:"username"`
	Total       int       `json:"total"`
	Remaining   int       `json:"remaining"`
	GeneratedAt time.Time `json:"generated_at,omitempty"`
}

// ExternalIdentityLink represents a linked external OIDC identity provider
// account for a user.
type ExternalIdentityLink struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Provider    string    `json:"provider"`
	Subject     string    `json:"subject"`
	Email       string    `json:"email"`
	LinkedAt    time.Time `json:"linked_at"`
	PendingLink bool      `json:"pending_link,omitempty"`
}

// RegulationBan represents a temporary or persistent ban record for a user or IP.
type RegulationBan struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // "user" or "ip"
	Target    string    `json:"target"`
	Reason    string    `json:"reason"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// KeyValue represents a single display field in a [ConfigSection].
type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ConfigSection summarizes one top-level section of configuration.yml.
type ConfigSection struct {
	Name        string     `json:"name"`
	Summary     string     `json:"summary"`
	Status      string     `json:"status"`
	Description string     `json:"description,omitempty"`
	Fields      []KeyValue `json:"fields"`
}

// ProviderHealth reports the readiness probe outcome of one Authelia provider.
type ProviderHealth struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Took   string `json:"took,omitempty"`
	Error  string `json:"error,omitempty"`
}

// HealthStatus summarizes /api/health and /api/health/verbose responses.
type HealthStatus struct {
	Status    string           `json:"status"`
	CheckedAt time.Time        `json:"checked_at"`
	Cached    bool             `json:"cached,omitempty"`
	Providers []ProviderHealth `json:"providers,omitempty"`
}

// ValidationIssue describes a single error or warning found during config
// validation.
type ValidationIssue struct {
	Severity string `json:"severity"` // "error" or "warning"
	Section  string `json:"section"`
	Message  string `json:"message"`
}

// PolicyCheckRequest supplies attributes for evaluating access_control.rules.
type PolicyCheckRequest struct {
	URL      string
	Method   string
	Username string
	Groups   []string
	IP       string
}

// PolicyCheckResult reports the matching rule and effective policy for a
// [PolicyCheckRequest].
type PolicyCheckResult struct {
	Policy     string
	Matched    bool
	RuleIndex  int // -1 when default_policy applies
	RuleID     string
	RuleDomain string
	Reason     string
}

// ServerInfo describes the connected Authelia instance and detected features.
type ServerInfo struct {
	URL                 string `json:"url"`
	AdminURL            string `json:"admin_url,omitempty"`
	DefaultPolicy       string `json:"default_policy"`
	AuthBackend         string `json:"auth_backend"`
	StorageBackend      string `json:"storage_backend"`
	Version             string `json:"version,omitempty"`
	AdminAPIEnabled     bool   `json:"admin_api_enabled"`
	UserMgmtEnabled     bool   `json:"user_mgmt_enabled"`
	GroupMgmtEnabled    bool   `json:"group_mgmt_enabled"`
	SelfServicePreview  bool   `json:"self_service_preview,omitempty"`
	PasswordChangeOff   bool   `json:"password_change_disabled,omitempty"`
	PasswordResetOff    bool   `json:"password_reset_disabled,omitempty"`
	RecoveryCodesOff    bool   `json:"recovery_codes_disabled,omitempty"`
	ElevationRequired   bool   `json:"elevation_required,omitempty"`
	ElevationActive     bool   `json:"elevation_active,omitempty"`
	SchemaVersion       string `json:"schema_version,omitempty"`
	AuthLogEntriesCount int    `json:"auth_log_entries_count,omitempty"`
}

// UserProfile describes the active self-service user settings.
type UserProfile struct {
	Username          string `json:"username"`
	DisplayName       string `json:"display_name"`
	Email             string `json:"email"`
	Preferred2FA      string `json:"preferred_2fa"`
	Locale            string `json:"locale"`
	PasswordPolicy    string `json:"password_policy,omitempty"`
	DuoDeviceSelected string `json:"duo_device_selected,omitempty"`
}

// StateResponse models GET /api/state.
type StateResponse struct {
	Username               string `json:"username"`
	AuthenticationLevel    int    `json:"authentication_level"`
	FactorKnowledge        bool   `json:"factor_knowledge"`
	PasswordChangeRequired bool   `json:"password_change_required"`
	DefaultRedirectionURL  string `json:"default_redirection_url,omitempty"`
}

// Snapshot aggregates all domain records displayed across Admin and
// Self-Service tabs so [tui.Backend] reads remain atomic and consistent.
type Snapshot struct {
	Server         ServerInfo
	CurrentUser    UserProfile
	Users          []User
	Groups         []Group
	Rules          []AccessRule
	OIDCClients    []OIDCClient
	Sessions       []SessionRecord
	TOTPConfigs    []TOTPConfig
	WebAuthn       []WebAuthnCredential
	RecoveryCodes  []RecoveryCodesStatus
	ExternalLinks  []ExternalIdentityLink
	RegulationBans []RegulationBan
	ConfigSections []ConfigSection
	Health         HealthStatus
	LastValidation []ValidationIssue
}
