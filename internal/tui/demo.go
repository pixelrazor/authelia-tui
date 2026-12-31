package tui

import (
	"time"

	"github.com/pixelrazor/authelia-tui/internal/authelia"
)

func demoSnapshot() authelia.Snapshot {
	now := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	return authelia.Snapshot{
		Server: authelia.ServerInfo{
			URL:                 "https://auth.example.com",
			AdminURL:            "https://auth-admin.example.com",
			DefaultPolicy:       "deny",
			AuthBackend:         "file (users_database.yml)",
			StorageBackend:      "postgres (schema v12)",
			Version:             "4.39.28 (demo)",
			AdminAPIEnabled:     true,
			UserMgmtEnabled:     true,
			GroupMgmtEnabled:    true,
			SchemaVersion:       "12",
			AuthLogEntriesCount: 1428,
		},
		CurrentUser: authelia.UserProfile{
			Username:          "alice",
			DisplayName:       "Alice Chen",
			Email:             "alice@example.com",
			Preferred2FA:      "webauthn",
			Locale:            "en-US",
			PasswordPolicy:    "standard (min 12 chars, zxcvbn >= 3)",
			DuoDeviceSelected: "Pixel 9 Pro",
		},
		Users: []authelia.User{
			{
				Username: "alice", DisplayName: "Alice Chen", Email: "alice@example.com",
				Groups: []string{"authelia-admin", "admins", "engineering"}, HasTOTP: true, WebAuthnCount: 2,
				Preferred2FA: "webauthn", Locale: "en-US", PasswordSet: true, PasswordScheme: "argon2id",
				LastLogin: "2026-12-31 17:42 UTC",
			},
			{
				Username: "bob", DisplayName: "Bob Martinez", Email: "bob@example.com",
				Groups: []string{"engineering", "homelab"}, HasTOTP: true, WebAuthnCount: 1,
				Preferred2FA: "totp", Locale: "en-US", PasswordSet: true, PasswordScheme: "argon2id",
				LastLogin: "2026-12-31 15:10 UTC",
			},
			{
				Username: "diana", DisplayName: "Diana Okafor", Email: "diana@example.com",
				Groups: []string{"admins", "sre"}, HasTOTP: true, WebAuthnCount: 2,
				Preferred2FA: "webauthn", Locale: "en-GB", PasswordSet: true, PasswordScheme: "argon2id",
				LastLogin: "2026-12-31 16:58 UTC",
			},
			{
				Username: "evan", DisplayName: "Evan Brooks", Email: "evan@example.com",
				Groups: []string{"media", "homelab"}, HasTOTP: false, WebAuthnCount: 1,
				Preferred2FA: "webauthn", Locale: "en-US", PasswordSet: true, PasswordScheme: "bcrypt",
				LastLogin: "2026-12-30 22:14 UTC",
			},
			{
				Username: "hana", DisplayName: "Hana Sato", Email: "hana@example.com",
				Groups: []string{"engineering", "sre"}, HasTOTP: true, WebAuthnCount: 0,
				Preferred2FA: "totp", Locale: "ja-JP", PasswordSet: true, PasswordScheme: "argon2id",
				LastLogin: "2026-12-31 09:05 UTC",
			},
			{
				Username: "service-ci", DisplayName: "CI Automation", Email: "ci@example.com",
				Groups: []string{"automation"}, Disabled: true, PasswordSet: true, PasswordScheme: "argon2id",
				LastLogin: "2026-12-18 03:30 UTC",
			},
		},
		Groups: []authelia.Group{
			{Name: "authelia-admin", Description: "Authelia Admin API & control panel operators", Members: []string{"alice"}, Builtin: true},
			{Name: "admins", Description: "Infrastructure & SSO administrators", Members: []string{"alice", "diana"}},
			{Name: "engineering", Description: "Software engineering team", Members: []string{"alice", "bob", "hana"}},
			{Name: "sre", Description: "Site reliability & incident response", Members: []string{"diana", "hana"}},
			{Name: "homelab", Description: "Self-hosted apps & media users", Members: []string{"bob", "evan"}},
			{Name: "media", Description: "Streaming & library access", Members: []string{"evan"}},
			{Name: "automation", Description: "Non-interactive service accounts", Members: []string{"service-ci"}},
		},
		Rules: []authelia.AccessRule{
			{
				ID: "rule-1", Domains: []string{"public.example.com", "status.example.com"},
				Policy: "bypass", Note: "Public status & marketing pages",
			},
			{
				ID: "rule-2", Domains: []string{"*.example.com"},
				Networks: []string{"10.0.0.0/8", "192.168.10.0/24"}, Resources: []string{"^/api/health$"},
				Methods: []string{"GET"}, Policy: "bypass", Note: "Internal health probes",
			},
			{
				ID: "rule-3", Domains: []string{"auth-admin.example.com"},
				Subjects: []string{"group:authelia-admin"}, Policy: "two_factor",
				Note: "Segregated Authelia admin listener",
			},
			{
				ID: "rule-4", Domains: []string{"grafana.example.com", "prometheus.example.com"},
				Subjects: []string{"group:admins", "group:sre"}, Policy: "two_factor",
				Note: "Observability stack",
			},
			{
				ID: "rule-5", Domains: []string{"git.example.com"},
				Subjects: []string{"group:engineering"}, Policy: "two_factor",
				Note: "Source control",
			},
			{
				ID: "rule-6", Domains: []string{"jellyfin.example.com"},
				Subjects: []string{"group:media", "group:homelab"}, Policy: "one_factor",
				Note: "TV & living-room media access",
			},
			{
				ID: "rule-7", Domains: []string{"*.internal.example.com"},
				Subjects: []string{"group:admins"}, Policy: "two_factor",
				Note: "Catch-all admin services",
			},
			{
				ID: "rule-8", Domains: []string{"legacy.example.com"},
				Policy: "deny", Note: "Decommissioned app blocked explicitly",
			},
		},
		OIDCClients: []authelia.OIDCClient{
			{
				ClientID: "grafana", ClientName: "Grafana", Public: false, HasSecret: true,
				AuthorizationPolicy: "two_factor", ConsentMode: "pre-configured", RequirePKCE: true,
				PKCEChallengeMethod: "S256", TokenAuthMethod: "client_secret_basic",
				RedirectURIs: []string{"https://grafana.example.com/login/generic_oauth"},
				Scopes:       []string{"openid", "profile", "email", "groups"},
				GrantTypes:   []string{"authorization_code", "refresh_token"},
			},
			{
				ClientID: "forgejo", ClientName: "Forgejo", Public: false, HasSecret: true,
				AuthorizationPolicy: "two_factor", ConsentMode: "explicit", RequirePKCE: true,
				PKCEChallengeMethod: "S256", TokenAuthMethod: "client_secret_post",
				RedirectURIs: []string{"https://git.example.com/user/oauth2/authelia/callback"},
				Scopes:       []string{"openid", "profile", "email", "groups"},
				GrantTypes:   []string{"authorization_code"},
			},
			{
				ClientID: "argocd", ClientName: "Argo CD", Public: false, HasSecret: true,
				AuthorizationPolicy: "two_factor", ConsentMode: "pre-configured", RequirePKCE: true,
				PKCEChallengeMethod: "S256", TokenAuthMethod: "client_secret_basic",
				RedirectURIs: []string{"https://argo.example.com/auth/callback"},
				Scopes:       []string{"openid", "profile", "email", "groups"},
				GrantTypes:   []string{"authorization_code"},
			},
			{
				ClientID: "immich", ClientName: "Immich", Public: false, HasSecret: true,
				AuthorizationPolicy: "one_factor", ConsentMode: "pre-configured", RequirePKCE: false,
				TokenAuthMethod: "client_secret_post",
				RedirectURIs:    []string{"https://photos.example.com/auth/login", "app.immich:///oauth-callback"},
				Scopes:          []string{"openid", "profile", "email"},
				GrantTypes:      []string{"authorization_code"},
			},
			{
				ClientID: "authelia-cli", ClientName: "Authelia CLI", Public: true, HasSecret: false,
				AuthorizationPolicy: "two_factor", ConsentMode: "explicit", RequirePKCE: true,
				PKCEChallengeMethod: "S256", TokenAuthMethod: "none",
				RedirectURIs: []string{"http://127.0.0.1:49215/callback"},
				Scopes:       []string{"openid", "profile", "offline_access"},
				GrantTypes:   []string{"authorization_code", "refresh_token"},
			},
			{
				ClientID: "paperless", ClientName: "Paperless-ngx", Public: false, HasSecret: true,
				AuthorizationPolicy: "two_factor", ConsentMode: "pre-configured", RequirePKCE: true,
				PKCEChallengeMethod: "S256", TokenAuthMethod: "client_secret_basic",
				RedirectURIs: []string{"https://docs.example.com/accounts/oidc/authelia/login/callback/"},
				Scopes:       []string{"openid", "profile", "email", "groups"},
				GrantTypes:   []string{"authorization_code"},
			},
		},
		Sessions: []authelia.SessionRecord{
			{ID: "sess-a1f9", Username: "alice", IP: "10.0.4.12", UserAgent: "Firefox 136 / Linux", AuthLevel: "two_factor", CreatedAt: now.Add(-3 * time.Hour), LastActivity: now.Add(-2 * time.Minute), Current: true},
			{ID: "sess-b402", Username: "alice", IP: "198.51.100.24", UserAgent: "Safari 19 / iOS", AuthLevel: "two_factor", CreatedAt: now.Add(-14 * time.Hour), LastActivity: now.Add(-28 * time.Minute)},
			{ID: "sess-c7e1", Username: "bob", IP: "10.0.4.44", UserAgent: "Chrome 134 / macOS", AuthLevel: "two_factor", CreatedAt: now.Add(-6 * time.Hour), LastActivity: now.Add(-11 * time.Minute)},
			{ID: "sess-d918", Username: "diana", IP: "203.0.113.8", UserAgent: "Firefox 136 / Linux", AuthLevel: "two_factor", CreatedAt: now.Add(-1 * time.Hour), LastActivity: now.Add(-4 * time.Minute)},
			{ID: "sess-e33c", Username: "evan", IP: "192.168.10.55", UserAgent: "Jellyfin TV / Android", AuthLevel: "one_factor", CreatedAt: now.Add(-26 * time.Hour), LastActivity: now.Add(-5 * time.Hour)},
		},
		TOTPConfigs: []authelia.TOTPConfig{
			{Username: "alice", Issuer: "auth.example.com", Algorithm: "SHA256", Digits: 6, Period: 30, CreatedAt: now.Add(-180 * 24 * time.Hour)},
			{Username: "bob", Issuer: "auth.example.com", Algorithm: "SHA1", Digits: 6, Period: 30, CreatedAt: now.Add(-90 * 24 * time.Hour)},
			{Username: "diana", Issuer: "auth.example.com", Algorithm: "SHA256", Digits: 6, Period: 30, CreatedAt: now.Add(-120 * 24 * time.Hour)},
			{Username: "hana", Issuer: "auth.example.com", Algorithm: "SHA1", Digits: 6, Period: 30, CreatedAt: now.Add(-45 * 24 * time.Hour)},
		},
		WebAuthn: []authelia.WebAuthnCredential{
			{ID: "wa-yubi-1", Username: "alice", Description: "YubiKey 5C NFC", Attachment: "cross-platform", Discoverable: true, SignCount: 412, Authenticator: "Yubico FIDO2", CreatedAt: now.Add(-200 * 24 * time.Hour), LastUsedAt: now.Add(-20 * time.Minute)},
			{ID: "wa-touch-2", Username: "alice", Description: "Workstation Passkey", Attachment: "platform", Discoverable: true, SignCount: 98, Authenticator: "Bitwarden / OS", CreatedAt: now.Add(-60 * 24 * time.Hour), LastUsedAt: now.Add(-2 * time.Hour)},
			{ID: "wa-bob-1", Username: "bob", Description: "YubiKey Bio", Attachment: "cross-platform", Discoverable: true, SignCount: 155, Authenticator: "Yubico FIDO2", CreatedAt: now.Add(-80 * 24 * time.Hour), LastUsedAt: now.Add(-1 * time.Hour)},
			{ID: "wa-diana-1", Username: "diana", Description: "Titan Security Key", Attachment: "cross-platform", Discoverable: true, SignCount: 221, Authenticator: "Google Titan", CreatedAt: now.Add(-150 * 24 * time.Hour), LastUsedAt: now.Add(-35 * time.Minute)},
		},
		RecoveryCodes: []authelia.RecoveryCodesStatus{
			{Username: "alice", Total: 8, Remaining: 7, GeneratedAt: now.Add(-150 * 24 * time.Hour)},
			{Username: "bob", Total: 8, Remaining: 2, GeneratedAt: now.Add(-90 * 24 * time.Hour)},
			{Username: "diana", Total: 8, Remaining: 8, GeneratedAt: now.Add(-60 * 24 * time.Hour)},
		},
		ExternalLinks: []authelia.ExternalIdentityLink{
			{ID: "link-1", Username: "alice", Provider: "github", Subject: "gh:pixelrazor", Email: "alice@example.com", LinkedAt: now.Add(-40 * 24 * time.Hour)},
			{ID: "link-2", Username: "diana", Provider: "google", Subject: "google:104982", Email: "diana@example.com", LinkedAt: now.Add(-12 * 24 * time.Hour), PendingLink: false},
		},
		RegulationBans: []authelia.RegulationBan{
			{ID: "ban-ip-1", Kind: "ip", Target: "198.51.100.77", Reason: "5 failed logins in 2m", Source: "regulation", CreatedAt: now.Add(-14 * time.Minute), ExpiresAt: now.Add(46 * time.Minute)},
			{ID: "ban-u-1", Kind: "user", Target: "service-ci", Reason: "Manual lockout after key rotation", Source: "admin", CreatedAt: now.Add(-3 * time.Hour)},
		},
		ConfigSections: []authelia.ConfigSection{
			{Name: "server", Summary: "tcp://:9091 (verbose health on)", Status: "OK", Fields: []authelia.KeyValue{{Key: "address", Value: "tcp://:9091/"}, {Key: "health.verbose", Value: "true"}, {Key: "timeouts.read", Value: "6s"}}},
			{Name: "administration", Summary: "enabled on tcp://:9092", Status: "OK", Fields: []authelia.KeyValue{{Key: "enabled", Value: "true"}, {Key: "admin_group", Value: "authelia-admin"}, {Key: "enable_user_management", Value: "true"}, {Key: "elevation_lifespan", Value: "30m"}}},
			{Name: "authentication_backend", Summary: "file (argon2id)", Status: "OK", Fields: []authelia.KeyValue{{Key: "backend", Value: "file"}, {Key: "path", Value: "/config/users_database.yml"}, {Key: "password_algorithm", Value: "argon2id"}, {Key: "refresh_interval", Value: "5m"}}},
			{Name: "session", Summary: "redis sentinel (1h / 1m remember)", Status: "OK", Fields: []authelia.KeyValue{{Key: "provider", Value: "redis"}, {Key: "expiration", Value: "1h"}, {Key: "inactivity", Value: "15m"}, {Key: "remember_me", Value: "1M"}}},
			{Name: "storage", Summary: "postgres schema v12", Status: "OK", Fields: []authelia.KeyValue{{Key: "backend", Value: "postgres"}, {Key: "schema_version", Value: "12"}, {Key: "encryption_check", Value: "passed"}}},
			{Name: "regulation", Summary: "max 5 retries / 5m ban", Status: "OK", Fields: []authelia.KeyValue{{Key: "max_retries", Value: "5"}, {Key: "find_time", Value: "2m"}, {Key: "ban_time", Value: "5m"}}},
			{Name: "totp_webauthn", Summary: "TOTP + Passkey 2FA enabled", Status: "OK", Fields: []authelia.KeyValue{{Key: "totp.issuer", Value: "auth.example.com"}, {Key: "webauthn.enable_passkey_2fa", Value: "true"}, {Key: "webauthn.attestation_conveyance_preference", Value: "indirect"}}},
			{Name: "notifier", Summary: "SMTP TLS configured", Status: "OK", Fields: []authelia.KeyValue{{Key: "type", Value: "smtp"}, {Key: "sender", Value: "auth@example.com"}, {Key: "disable_require_tls", Value: "false"}}},
		},
		Health: authelia.HealthStatus{
			Status:    "OK",
			CheckedAt: now,
			Cached:    false,
			Providers: []authelia.ProviderHealth{
				{Name: "storage", Status: "ok", Took: "2ms"},
				{Name: "session", Status: "ok", Took: "1ms"},
				{Name: "user", Status: "ok", Took: "1ms"},
				{Name: "notification", Status: "ok", Took: "18ms"},
			},
		},
	}
}
