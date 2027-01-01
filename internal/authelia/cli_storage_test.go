package authelia

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestCLIStorageCommands(t *testing.T) {
	var calls []string
	runner := NewCLIRunner("authelia")
	runner.lookFn = func(s string) (string, error) { return "/usr/bin/" + s, nil }
	runner.execFn = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		calls = append(calls, joined)
		switch {
		case strings.Contains(joined, "totp generate"):
			return []byte("Generated: otpauth://totp/Authelia:alice?secret=ABCDEFGH&issuer=Authelia\n"), nil
		case strings.Contains(joined, "webauthn list"):
			return []byte("ID USERNAME DESCRIPTION\nkey-1 alice YubiKey 5C\n"), nil
		case strings.Contains(joined, "bans list"):
			return []byte("ID TYPE TARGET REASON\nban-1 ip 198.51.100.7 brute force\n"), nil
		case strings.Contains(joined, "schema-info"):
			return []byte("Schema Version: 1.0\nAuthentication Logs: 42\n"), nil
		default:
			return []byte("ok"), nil
		}
	}

	ctx := context.Background()
	uri, err := runner.TOTPGenerate(ctx, "/etc/configuration.yml", "alice")
	if err != nil || !strings.HasPrefix(uri, "otpauth://totp/Authelia:alice") {
		t.Fatalf("TOTPGenerate: uri=%q err=%v", uri, err)
	}
	if err := runner.TOTPDelete(ctx, "/etc/configuration.yml", "alice"); err != nil {
		t.Fatalf("TOTPDelete: %v", err)
	}
	creds, err := runner.WebAuthnList(ctx, "/etc/configuration.yml", "alice")
	if err != nil || len(creds) != 1 || creds[0].ID != "key-1" || creds[0].Description != "YubiKey 5C" {
		t.Fatalf("WebAuthnList: creds=%+v err=%v", creds, err)
	}
	if err := runner.WebAuthnDelete(ctx, "/etc/configuration.yml", "key-1"); err != nil {
		t.Fatalf("WebAuthnDelete: %v", err)
	}
	bans, err := runner.BansList(ctx, "/etc/configuration.yml")
	if err != nil || len(bans) != 1 || bans[0].Target != "198.51.100.7" || bans[0].Reason != "brute force" {
		t.Fatalf("BansList: bans=%+v err=%v", bans, err)
	}
	if err := runner.BanAdd(ctx, "/etc/configuration.yml", RegulationBan{Kind: "user", Target: "mallory", Reason: "abuse"}); err != nil {
		t.Fatalf("BanAdd: %v", err)
	}
	if err := runner.BanRevoke(ctx, "/etc/configuration.yml", "ban-1"); err != nil {
		t.Fatalf("BanRevoke: %v", err)
	}
	info, err := runner.SchemaInfo(ctx, "/etc/configuration.yml")
	if err != nil || !strings.Contains(info, "Schema Version: 1.0") {
		t.Fatalf("SchemaInfo: info=%q err=%v", info, err)
	}
	count, err := runner.AuthLogStats(ctx, "/etc/configuration.yml")
	if err != nil || count != 42 {
		t.Fatalf("AuthLogStats: count=%d err=%v", count, err)
	}
	if !slices.ContainsFunc(calls, func(c string) bool { return strings.Contains(c, "bans user add mallory") }) {
		t.Fatalf("expected user ban add call, got %v", calls)
	}
}
