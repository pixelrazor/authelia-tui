package authelia

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// TOTPGenerate executes `authelia storage user totp generate <username> --config <path> --force`
// and returns the generated otpauth:// URI or CLI output.
func (r *CLIRunner) TOTPGenerate(ctx context.Context, configPath, username string) (string, error) {
	if err := ValidateUsername(username); err != nil {
		return "", err
	}
	out, err := r.execFn(ctx, r.bin, "storage", "user", "totp", "generate", username, "--config", configPath, "--force")
	if err != nil {
		return "", fmt.Errorf("authelia storage totp generate: %w", err)
	}
	text := strings.TrimSpace(string(out))
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if idx := strings.Index(line, "otpauth://"); idx >= 0 {
			return line[idx:], nil
		}
	}
	return text, nil
}

// TOTPDelete executes `authelia storage user totp delete <username> --config <path>`.
func (r *CLIRunner) TOTPDelete(ctx context.Context, configPath, username string) error {
	if err := ValidateUsername(username); err != nil {
		return err
	}
	if _, err := r.execFn(ctx, r.bin, "storage", "user", "totp", "delete", username, "--config", configPath); err != nil {
		return fmt.Errorf("authelia storage totp delete: %w", err)
	}
	return nil
}

// WebAuthnList executes `authelia storage user webauthn list --config <path>`.
func (r *CLIRunner) WebAuthnList(ctx context.Context, configPath, username string) ([]WebAuthnCredential, error) {
	args := []string{"storage", "user", "webauthn", "list", "--config", configPath}
	if username = strings.TrimSpace(username); username != "" {
		args = append(args, username)
	}
	out, err := r.execFn(ctx, r.bin, args...)
	if err != nil {
		return nil, fmt.Errorf("authelia storage webauthn list: %w", err)
	}
	var creds []WebAuthnCredential
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.EqualFold(fields[0], "id") {
			continue
		}
		creds = append(creds, WebAuthnCredential{
			ID:          fields[0],
			Username:    fields[1],
			Description: strings.Join(fields[2:], " "),
		})
	}
	return creds, nil
}

// WebAuthnDelete executes `authelia storage user webauthn delete <id> --config <path>`.
func (r *CLIRunner) WebAuthnDelete(ctx context.Context, configPath, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("webauthn credential id must not be empty")
	}
	if _, err := r.execFn(ctx, r.bin, "storage", "user", "webauthn", "delete", id, "--config", configPath); err != nil {
		return fmt.Errorf("authelia storage webauthn delete: %w", err)
	}
	return nil
}

// BansList executes `authelia storage bans list --config <path>`.
func (r *CLIRunner) BansList(ctx context.Context, configPath string) ([]RegulationBan, error) {
	out, err := r.execFn(ctx, r.bin, "storage", "bans", "list", "--config", configPath)
	if err != nil {
		return nil, fmt.Errorf("authelia storage bans list: %w", err)
	}
	var bans []RegulationBan
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || strings.EqualFold(fields[0], "id") {
			continue
		}
		bans = append(bans, RegulationBan{
			ID:     fields[0],
			Kind:   strings.ToLower(fields[1]),
			Target: fields[2],
			Reason: strings.Join(fields[3:], " "),
			Source: "storage-cli",
		})
	}
	return bans, nil
}

// BanAdd executes `authelia storage bans {user|ip} add <target> --config <path>`.
func (r *CLIRunner) BanAdd(ctx context.Context, configPath string, ban RegulationBan) error {
	target := strings.TrimSpace(ban.Target)
	if target == "" {
		return fmt.Errorf("ban target must not be empty")
	}
	kind := "ip"
	if strings.EqualFold(ban.Kind, "user") {
		kind = "user"
	}
	args := []string{"storage", "bans", kind, "add", target, "--config", configPath}
	if reason := strings.TrimSpace(ban.Reason); reason != "" {
		args = append(args, "--reason", reason)
	}
	if _, err := r.execFn(ctx, r.bin, args...); err != nil {
		return fmt.Errorf("authelia storage ban add: %w", err)
	}
	return nil
}

// BanRevoke executes `authelia storage bans revoke --id <id> --config <path>`.
func (r *CLIRunner) BanRevoke(ctx context.Context, configPath, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("ban id must not be empty")
	}
	if _, err := r.execFn(ctx, r.bin, "storage", "bans", "revoke", "--id", id, "--config", configPath); err != nil {
		return fmt.Errorf("authelia storage ban revoke: %w", err)
	}
	return nil
}

// SchemaInfo executes `authelia storage schema-info --config <path>`.
func (r *CLIRunner) SchemaInfo(ctx context.Context, configPath string) (string, error) {
	out, err := r.execFn(ctx, r.bin, "storage", "schema-info", "--config", configPath)
	if err != nil {
		return "", fmt.Errorf("authelia storage schema-info: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// AuthLogStats reads authentication log entry count from `authelia storage schema-info --config <path>`.
func (r *CLIRunner) AuthLogStats(ctx context.Context, configPath string) (int, error) {
	out, err := r.execFn(ctx, r.bin, "storage", "schema-info", "--config", configPath)
	if err != nil {
		return 0, fmt.Errorf("authelia storage auth log stats: %w", err)
	}
	return ParseAuthLogCount(string(out)), nil
}

// ParseAuthLogCount extracts the authentication log entry count from
// `authelia storage schema-info` output.
func ParseAuthLogCount(out string) int {
	for _, line := range strings.Split(out, "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "authentication") && strings.Contains(lower, "log") {
			for _, f := range strings.Fields(line) {
				if n, parseErr := strconv.Atoi(strings.Trim(f, ",:;")); parseErr == nil {
					return n
				}
			}
		}
	}
	return 0
}
