package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

type fakeKeyring struct {
	mu    sync.Mutex
	items map[string]string
	delay time.Duration
	err   error
}

func (f *fakeKeyring) Get(service, user string) (string, error) {
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return "", f.err
	}
	val, ok := f.items[service+":"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return val, nil
}

func (f *fakeKeyring) Set(service, user, secret string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.items[service+":"+user] = secret
	return nil
}

func (f *fakeKeyring) Delete(service, user string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	delete(f.items, service+":"+user)
	return nil
}

func TestParsePolicyAndOpen(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Policy
	}{
		{"", PolicyKeyring},
		{"KEYRING", PolicyKeyring},
		{"file", PolicyFile},
		{"none", PolicyNone},
	} {
		got, err := ParsePolicy(tc.in)
		if err != nil || got != tc.want {
			t.Fatalf("ParsePolicy(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}
	if _, err := ParsePolicy("bogus"); err == nil {
		t.Fatalf("expected error for invalid policy")
	}
	store, err := Open(PolicyNone, "")
	if err != nil || store.Policy() != PolicyNone {
		t.Fatalf("Open(PolicyNone) = (%v, %v)", store, err)
	}
}

func TestMemoryStoreLifecycle(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore()
	if _, err := s.Load(ctx, "https://auth.example.com", "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	want := Session{URL: "https://auth.example.com", Username: "alice", Cookie: "tok"}
	if err := s.Save(ctx, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := s.Load(ctx, "https://auth.example.com/", "alice")
	if err != nil || got.Cookie != "tok" {
		t.Fatalf("Load = (%+v, %v)", got, err)
	}
	if err := s.Delete(ctx, want.URL, want.Username); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Load(ctx, want.URL, want.Username); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestFileStoreAtomicPermissions(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "cache")
	s, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	want := Session{
		URL:       "https://auth.example.com",
		Username:  "alice",
		Cookie:    "opaque-session",
		CSRFToken: "csrf-val",
	}
	if err := s.Save(ctx, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	path := filepath.Join(dir, sessionsFileName)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("file perm = %o, want 600", got)
	}
	got, err := s.Load(ctx, want.URL, want.Username)
	if err != nil || got.Cookie != want.Cookie || got.CSRFToken != want.CSRFToken {
		t.Fatalf("Load = (%+v, %v)", got, err)
	}
	if err := s.Delete(ctx, want.URL, want.Username); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Load(ctx, want.URL, want.Username); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestKeyringStoreAndTimeout(t *testing.T) {
	ctx := context.Background()
	fk := &fakeKeyring{items: make(map[string]string)}
	ks := &KeyringStore{backend: fk, timeout: 100 * time.Millisecond}

	if err := ks.Probe(ctx); err != nil {
		t.Fatalf("Probe should succeed when ErrNotFound: %v", err)
	}
	want := Session{URL: "https://auth.example.com", Username: "bob", Cookie: "c1"}
	if err := ks.Save(ctx, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := ks.Load(ctx, want.URL, want.Username)
	if err != nil || got.Cookie != "c1" {
		t.Fatalf("Load = (%+v, %v)", got, err)
	}
	if err := ks.Delete(ctx, want.URL, want.Username); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	slow := &KeyringStore{
		backend: &fakeKeyring{items: make(map[string]string), delay: 200 * time.Millisecond},
		timeout: 25 * time.Millisecond,
	}
	if err := slow.Probe(ctx); !errors.Is(err, ErrKeyringUnavailable) {
		t.Fatalf("expected ErrKeyringUnavailable on timeout, got %v", err)
	}
}
