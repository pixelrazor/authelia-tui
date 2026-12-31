package authelia

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// ExecFunc executes a subprocess with arguments and returns combined output.
type ExecFunc func(ctx context.Context, name string, args ...string) ([]byte, error)

// CLIRunner invokes the optional local authelia binary without ever passing
// passwords or secrets as command-line arguments.
type CLIRunner struct {
	bin    string
	execFn ExecFunc
	lookFn func(string) (string, error)
}

// NewCLIRunner returns a [CLIRunner] invoking bin (defaults to "authelia").
func NewCLIRunner(bin string) *CLIRunner {
	bin = strings.TrimSpace(bin)
	if bin == "" {
		bin = "authelia"
	}
	return &CLIRunner{
		bin:    bin,
		execFn: defaultExec,
		lookFn: exec.LookPath,
	}
}

func defaultExec(ctx context.Context, name string, args ...string) ([]byte, error) {
	// #nosec G204 -- binary path is configured by the user and args are structured flags.
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

// Available reports whether the configured authelia binary can be resolved.
func (r *CLIRunner) Available() bool {
	if r == nil || r.bin == "" {
		return false
	}
	_, err := r.lookFn(r.bin)
	return err == nil
}

// ValidateConfig executes `authelia config validate --config <path>`.
func (r *CLIRunner) ValidateConfig(ctx context.Context, configPath string) ([]ValidationIssue, error) {
	out, err := r.execFn(ctx, r.bin, "config", "validate", "--config", configPath)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return []ValidationIssue{{
			Severity: "error",
			Section:  "authelia config validate",
			Message:  msg,
		}}, nil
	}
	return nil, nil
}

// CheckPolicy executes `authelia access-control check-policy` and parses the
// matched policy line from verbose output.
func (r *CLIRunner) CheckPolicy(ctx context.Context, configPath string, req PolicyCheckRequest) (PolicyCheckResult, error) {
	args := []string{
		"access-control", "check-policy",
		"--config", configPath,
		"--url", req.URL,
		"--method", req.Method,
		"--verbose",
	}
	if req.Username != "" {
		args = append(args, "--username", req.Username)
	}
	if len(req.Groups) > 0 {
		args = append(args, "--groups", strings.Join(req.Groups, ","))
	}
	if req.IP != "" {
		args = append(args, "--ip", req.IP)
	}
	out, err := r.execFn(ctx, r.bin, args...)
	if err != nil {
		return PolicyCheckResult{}, fmt.Errorf("authelia check-policy failed: %w", err)
	}
	return parseCheckPolicyOutput(string(out)), nil
}

func parseCheckPolicyOutput(out string) PolicyCheckResult {
	lower := strings.ToLower(out)
	policy := "deny"
	for _, p := range []string{"two_factor", "one_factor", "bypass", "deny"} {
		if strings.Contains(lower, p) {
			policy = p
			break
		}
	}
	return PolicyCheckResult{
		Policy:    policy,
		Matched:   strings.Contains(lower, "matched") || strings.Contains(lower, "rule"),
		RuleIndex: -1,
		Reason:    strings.TrimSpace(out),
	}
}
