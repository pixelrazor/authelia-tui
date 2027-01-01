// Package session persists opaque Authelia session cookies and CSRF tokens
// using the OS keyring by default, an opt-in 0600 cache file, or an in-memory
// store. Passwords are never stored by any [Store].
package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Policy identifies how session state is persisted across launches.
type Policy string

const (
	// PolicyKeyring stores sessions in the OS keyring with a short timeout.
	PolicyKeyring Policy = "keyring"
	// PolicyFile persists sessions in a private 0600 file inside the cache dir.
	PolicyFile Policy = "file"
	// PolicyNone keeps sessions in memory only for the current process.
	PolicyNone Policy = "none"
)

// ErrNotFound is returned when no session exists for the requested account.
var ErrNotFound = errors.New("session not found")

// ErrKeyringUnavailable indicates the OS keyring cannot be reached or timed out.
var ErrKeyringUnavailable = errors.New("os keyring unavailable")

// Session stores opaque authentication state for a connected Authelia server.
// Passwords are never stored here.
type Session struct {
	URL       string    `json:"url"`
	AdminURL  string    `json:"admin_url,omitempty"`
	Username  string    `json:"username"`
	Cookie    string    `json:"cookie"`
	CSRFToken string    `json:"csrf_token,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// Store defines persistence operations for [Session] records.
type Store interface {
	Load(ctx context.Context, url, username string) (Session, error)
	Save(ctx context.Context, sess Session) error
	Delete(ctx context.Context, url, username string) error
	Policy() Policy
}

// ParsePolicy normalizes and validates a raw storage policy string.
func ParsePolicy(raw string) (Policy, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(PolicyKeyring):
		return PolicyKeyring, nil
	case string(PolicyFile):
		return PolicyFile, nil
	case string(PolicyNone):
		return PolicyNone, nil
	default:
		return "", fmt.Errorf("unknown token storage policy %q (expected keyring, file, or none)", raw)
	}
}

// Open constructs a [Store] for policy using cacheDir for [PolicyFile].
func Open(policy Policy, cacheDir string) (Store, error) {
	switch policy {
	case PolicyKeyring:
		return NewKeyringStore(), nil
	case PolicyFile:
		return NewFileStore(cacheDir)
	case PolicyNone:
		return NewMemoryStore(), nil
	default:
		return nil, fmt.Errorf("unsupported session policy %q", policy)
	}
}

func accountKey(url, username string) string {
	return strings.TrimRight(strings.TrimSpace(url), "/") + "|" + strings.TrimSpace(username)
}
