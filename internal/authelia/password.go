package authelia

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

const (
	argon2Memory      uint32 = 65536
	argon2Iterations  uint32 = 3
	argon2Parallelism uint8  = 4
	argon2SaltLen            = 16
	argon2KeyLen      uint32 = 32

	// DefaultBcryptCost is the default work factor used by [HashBcrypt].
	DefaultBcryptCost = 12
)

// HashArgon2id hashes password using Authelia-compatible Argon2id PHC encoding.
func HashArgon2id(password string) (string, error) {
	if password == "" {
		return "", errors.New("password must not be empty")
	}
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate argon2id salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argon2Iterations, argon2Memory, argon2Parallelism, argon2KeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argon2Memory, argon2Iterations, argon2Parallelism, b64Salt, b64Key), nil
}

// HashBcrypt hashes password using bcrypt with the supplied cost (or
// [DefaultBcryptCost] when cost <= 0).
func HashBcrypt(password string, cost int) (string, error) {
	if password == "" {
		return "", errors.New("password must not be empty")
	}
	if cost <= 0 {
		cost = DefaultBcryptCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("generate bcrypt hash: %w", err)
	}
	return string(hash), nil
}

// HashPassword hashes password with scheme ("argon2id" or "bcrypt").
func HashPassword(password, scheme string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(scheme)) {
	case "", "argon2id":
		return HashArgon2id(password)
	case "bcrypt":
		return HashBcrypt(password, DefaultBcryptCost)
	default:
		return "", fmt.Errorf("unsupported password scheme %q (expected argon2id or bcrypt)", scheme)
	}
}

// PasswordScheme identifies the digest scheme stored in hash without exposing
// the digest itself.
func PasswordScheme(hash string) string {
	switch {
	case strings.HasPrefix(hash, "$argon2id$"):
		return "argon2id"
	case strings.HasPrefix(hash, "$2"):
		return "bcrypt"
	case strings.HasPrefix(hash, "$pbkdf2"):
		return "pbkdf2"
	case hash != "":
		return "hashed"
	default:
		return ""
	}
}

// VerifyPasswordHash verifies password against an Argon2id PHC or bcrypt digest.
func VerifyPasswordHash(hash, password string) error {
	switch PasswordScheme(hash) {
	case "argon2id":
		return verifyArgon2id(hash, password)
	case "bcrypt":
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
			return errors.New("password mismatch")
		}
		return nil
	default:
		return fmt.Errorf("unsupported hash scheme %q", PasswordScheme(hash))
	}
}

func verifyArgon2id(encoded, password string) error {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return errors.New("invalid argon2id hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return fmt.Errorf("parse argon2id version: %w", err)
	}
	if version != argon2.Version {
		return fmt.Errorf("unsupported argon2id version %d", version)
	}
	var mem uint32
	var iter uint32
	var par uint8
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return errors.New("invalid argon2id parameter entry")
		}
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return fmt.Errorf("parse argon2id param %q: %w", k, err)
		}
		switch k {
		case "m":
			mem = uint32(n)
		case "t":
			iter = uint32(n)
		case "p":
			par = uint8(n)
		}
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return fmt.Errorf("decode argon2id salt: %w", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return fmt.Errorf("decode argon2id key: %w", err)
	}
	got := argon2.IDKey([]byte(password), salt, iter, mem, par, uint32(len(want)))
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return errors.New("password mismatch")
	}
	return nil
}
