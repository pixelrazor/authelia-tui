package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/pixelrazor/authelia-tui/internal/session"
)

func TestProbeStorageNonKeyring(t *testing.T) {
	ctx := context.Background()
	st, ok, hint := ProbeStorage(ctx, session.PolicyNone, "")
	if !ok || st.Policy() != session.PolicyNone || hint == "" {
		t.Fatalf("unexpected PolicyNone probe: ok=%v policy=%v hint=%q", ok, st.Policy(), hint)
	}
	st, ok, _ = ProbeStorage(ctx, session.PolicyFile, t.TempDir())
	if !ok || st.Policy() != session.PolicyFile {
		t.Fatalf("unexpected PolicyFile probe: ok=%v policy=%v", ok, st.Policy())
	}
}

func TestSaveAndClearSession(t *testing.T) {
	ctx := context.Background()
	st := session.NewMemoryStore()
	sess := session.Session{URL: "https://auth.example.com", Username: "alice", Cookie: "tok"}
	if err := SaveSession(ctx, st, sess); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if err := ClearSession(ctx, st, sess.URL, sess.Username); err != nil {
		t.Fatalf("ClearSession failed: %v", err)
	}
	if _, err := st.Load(ctx, sess.URL, sess.Username); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after ClearSession, got %v", err)
	}
}

func TestFormatError(t *testing.T) {
	if got := FormatError(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
	if got := FormatError(errors.New("dial tcp: connection refused")); !strings.Contains(got, "connection refused") {
		t.Fatalf("unexpected format: %q", got)
	}
	if got := FormatError(errors.New("server returned status 401")); !strings.Contains(got, "authentication failed") {
		t.Fatalf("unexpected 401 format: %q", got)
	}
}
