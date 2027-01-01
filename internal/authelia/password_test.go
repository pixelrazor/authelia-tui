package authelia

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPasswords(t *testing.T) {
	aHash, err := HashArgon2id("correct-horse-battery")
	if err != nil {
		t.Fatalf("HashArgon2id failed: %v", err)
	}
	if !strings.HasPrefix(aHash, "$argon2id$v=19$") || PasswordScheme(aHash) != "argon2id" {
		t.Fatalf("unexpected argon2id format: %q", aHash)
	}
	if err := VerifyPasswordHash(aHash, "correct-horse-battery"); err != nil {
		t.Fatalf("VerifyPasswordHash argon2id failed: %v", err)
	}
	if err := VerifyPasswordHash(aHash, "wrong-password"); err == nil {
		t.Fatalf("expected mismatch error for argon2id")
	}

	bHash, err := HashBcrypt("super-secret", 4)
	if err != nil {
		t.Fatalf("HashBcrypt failed: %v", err)
	}
	if PasswordScheme(bHash) != "bcrypt" {
		t.Fatalf("PasswordScheme = %q, want bcrypt", PasswordScheme(bHash))
	}
	if err := VerifyPasswordHash(bHash, "super-secret"); err != nil {
		t.Fatalf("VerifyPasswordHash bcrypt failed: %v", err)
	}
	if err := VerifyPasswordHash(bHash, "nope"); err == nil {
		t.Fatalf("expected mismatch error for bcrypt")
	}

	if _, err := HashPassword("abc", "md5"); err == nil {
		t.Fatalf("expected error for unsupported scheme")
	}
}
