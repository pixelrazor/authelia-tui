package authelia

import (
	"crypto/rand"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

const (
	pbkdf2Iterations = 310000
	pbkdf2SaltLen    = 16
	pbkdf2KeyLen     = 64
	defaultSecretLen = 32
	secretAlphabet   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// GenerateClientSecret returns a random plaintext OIDC client secret and its
// Authelia-compatible PBKDF2-SHA512 digest. Callers must show plaintext once
// and never persist or log it.
func GenerateClientSecret(length int) (plaintext, digest string, err error) {
	if length <= 0 {
		length = defaultSecretLen
	}
	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate random secret: %w", err)
	}
	buf := make([]byte, length)
	for i, b := range raw {
		buf[i] = secretAlphabet[int(b)%len(secretAlphabet)]
	}
	plaintext = string(buf)

	salt := make([]byte, pbkdf2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", "", fmt.Errorf("generate pbkdf2 salt: %w", err)
	}
	dk := pbkdf2.Key([]byte(plaintext), salt, pbkdf2Iterations, pbkdf2KeyLen, sha512.New)
	digest = fmt.Sprintf("$pbkdf2-sha512$%d$%s$%s",
		pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(dk))
	return plaintext, digest, nil
}

// VerifyClientSecret verifies plaintext against an Authelia PBKDF2-SHA512 digest.
func VerifyClientSecret(digest, plaintext string) error {
	parts := strings.Split(digest, "$")
	if len(parts) != 5 || parts[1] != "pbkdf2-sha512" {
		return errors.New("invalid pbkdf2-sha512 digest format")
	}
	iters, err := strconv.Atoi(parts[2])
	if err != nil || iters <= 0 {
		return errors.New("invalid pbkdf2 iteration count")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return fmt.Errorf("decode pbkdf2 salt: %w", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return fmt.Errorf("decode pbkdf2 key: %w", err)
	}
	got := pbkdf2.Key([]byte(plaintext), salt, iters, len(want), sha512.New)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return errors.New("client secret mismatch")
	}
	return nil
}
