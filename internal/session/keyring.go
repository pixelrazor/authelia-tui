package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "authelia-tui"
	probeUser      = "__authelia_tui_probe__"
	keyringTimeout = 2 * time.Second
)

// KeyringBackend abstracts OS keyring calls so [KeyringStore] can be tested
// without a live D-Bus or Secret Service daemon.
type KeyringBackend interface {
	Get(service, user string) (string, error)
	Set(service, user, secret string) error
	Delete(service, user string) error
}

type osKeyringBackend struct{}

func (osKeyringBackend) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (osKeyringBackend) Set(service, user, secret string) error {
	return keyring.Set(service, user, secret)
}

func (osKeyringBackend) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

// KeyringStore stores [Session] records in the OS keyring with a bounded timeout
// so headless Linux or SSH environments never block startup.
type KeyringStore struct {
	backend KeyringBackend
	timeout time.Duration
}

// NewKeyringStore creates a [KeyringStore] backed by the OS keyring.
func NewKeyringStore() *KeyringStore {
	return &KeyringStore{
		backend: osKeyringBackend{},
		timeout: keyringTimeout,
	}
}

// Policy returns [PolicyKeyring].
func (*KeyringStore) Policy() Policy {
	return PolicyKeyring
}

// ProbeKeyring checks whether the OS keyring responds within a short timeout.
func ProbeKeyring(ctx context.Context) error {
	return NewKeyringStore().Probe(ctx)
}

// Probe tests backend availability with the configured timeout.
func (s *KeyringStore) Probe(ctx context.Context) error {
	err := s.runWithTimeout(ctx, func() error {
		_, getErr := s.backend.Get(keyringService, probeUser)
		if errors.Is(getErr, keyring.ErrNotFound) {
			return nil
		}
		return getErr
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKeyringUnavailable, err)
	}
	return nil
}

// Load retrieves a [Session] from the OS keyring.
func (s *KeyringStore) Load(ctx context.Context, url, username string) (Session, error) {
	key := accountKey(url, username)
	var raw string
	err := s.runWithTimeout(ctx, func() error {
		var getErr error
		raw, getErr = s.backend.Get(keyringService, key)
		return getErr
	})
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return Session{}, ErrNotFound
		}
		return Session{}, fmt.Errorf("load session from keyring: %w", err)
	}
	var sess Session
	if err := json.Unmarshal([]byte(raw), &sess); err != nil {
		return Session{}, fmt.Errorf("decode keyring session: %w", err)
	}
	return sess, nil
}

// Save writes sess as JSON into the OS keyring.
func (s *KeyringStore) Save(ctx context.Context, sess Session) error {
	data, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("encode keyring session: %w", err)
	}
	key := accountKey(sess.URL, sess.Username)
	if err := s.runWithTimeout(ctx, func() error {
		return s.backend.Set(keyringService, key, string(data))
	}); err != nil {
		return fmt.Errorf("save session to keyring: %w", err)
	}
	return nil
}

// Delete removes a stored [Session] from the OS keyring.
func (s *KeyringStore) Delete(ctx context.Context, url, username string) error {
	key := accountKey(url, username)
	err := s.runWithTimeout(ctx, func() error {
		return s.backend.Delete(keyringService, key)
	})
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("delete session from keyring: %w", err)
	}
	return nil
}

func (s *KeyringStore) runWithTimeout(ctx context.Context, fn func() error) error {
	timeout := s.timeout
	if timeout <= 0 {
		timeout = keyringTimeout
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- fn()
	}()

	select {
	case err := <-done:
		return err
	case <-callCtx.Done():
		return callCtx.Err()
	}
}
