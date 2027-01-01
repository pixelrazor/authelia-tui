package authelia

import (
	"strings"
	"testing"
)

func TestGenerateAndVerifyClientSecret(t *testing.T) {
	plain, digest, err := GenerateClientSecret(36)
	if err != nil {
		t.Fatalf("GenerateClientSecret failed: %v", err)
	}
	if len(plain) != 36 {
		t.Fatalf("len(plain) = %d, want 36", len(plain))
	}
	if !strings.HasPrefix(digest, "$pbkdf2-sha512$310000$") {
		t.Fatalf("unexpected digest format: %q", digest)
	}
	if err := VerifyClientSecret(digest, plain); err != nil {
		t.Fatalf("VerifyClientSecret failed: %v", err)
	}
	if err := VerifyClientSecret(digest, "wrong-secret"); err == nil {
		t.Fatalf("expected mismatch error")
	}
}
