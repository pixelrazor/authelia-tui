// Package auth centralizes Authelia connection helpers, keyring probing,
// session persistence helpers, and user-friendly error formatting.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/pixelrazor/authelia-tui/internal/session"
)

// DocsTokenStorageURL points to the session token storage documentation.
const DocsTokenStorageURL = "https://github.com/pixelrazor/authelia-tui/blob/main/docs/configuration.md#token-storage"

// Credentials carries transient login input and must never be persisted or logged.
type Credentials struct {
	URL      string
	AdminURL string
	Username string
	Password string
	Remember bool
}

// ConnectResult reports the outcome of establishing an Authelia session.
type ConnectResult struct {
	URL         string
	AdminURL    string
	Username    string
	IsAdmin     bool
	Session     session.Session
	StorageHint string
}

// ProbeStorage opens the configured [session.Store] and reports whether the OS
// keyring is reachable when policy is [session.PolicyKeyring].
func ProbeStorage(ctx context.Context, policy session.Policy, cacheDir string) (store session.Store, keyringOK bool, hint string) {
	if policy == "" {
		policy = session.PolicyKeyring
	}
	if policy == session.PolicyKeyring {
		if err := session.ProbeKeyring(ctx); err != nil {
			return session.NewMemoryStore(), false, "OS keyring unavailable; using memory-only session"
		}
		st, err := session.Open(session.PolicyKeyring, cacheDir)
		if err != nil {
			return session.NewMemoryStore(), false, "OS keyring unavailable; using memory-only session"
		}
		return st, true, "Sessions stored in OS keyring"
	}
	st, err := session.Open(policy, cacheDir)
	if err != nil {
		return session.NewMemoryStore(), false, "Session store unavailable; using memory-only session"
	}
	if policy == session.PolicyFile {
		return st, true, "Sessions stored in private 0600 cache file"
	}
	return st, true, "Sessions are not persisted to disk"
}

// SaveSession persists sess using store when non-nil.
func SaveSession(ctx context.Context, store session.Store, sess session.Session) error {
	if store == nil {
		return nil
	}
	if err := store.Save(ctx, sess); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	return nil
}

// ClearSession removes any persisted session for url and username.
func ClearSession(ctx context.Context, store session.Store, url, username string) error {
	if store == nil {
		return nil
	}
	if err := store.Delete(ctx, url, username); err != nil {
		return fmt.Errorf("clear session: %w", err)
	}
	return nil
}

// FormatError translates low-level network or HTTP errors into concise,
// user-friendly messages without leaking secrets.
func FormatError(err error) string {
	if err == nil {
		return ""
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "connection timed out — check server URL and network access"
	}
	msg := err.Error()
	if strings.Contains(msg, "connection refused") {
		return "connection refused — verify Authelia is running and reachable"
	}
	if strings.Contains(msg, "status 401") || strings.Contains(msg, "status 403") {
		return "authentication failed — verify username, password, or 2FA status"
	}
	return msg
}
