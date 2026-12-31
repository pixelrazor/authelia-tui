package authelia

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCLIRunnerValidateAndCheckPolicy(t *testing.T) {
	var captured []string
	runner := &CLIRunner{
		bin: "authelia",
		lookFn: func(string) (string, error) {
			return "/usr/bin/authelia", nil
		},
		execFn: func(_ context.Context, _ string, args ...string) ([]byte, error) {
			captured = args
			if args[0] == "config" {
				return []byte("invalid yaml at line 4"), errors.New("exit status 1")
			}
			return []byte("Performing policy check: matched rule #2 -> two_factor"), nil
		},
	}

	if !runner.Available() {
		t.Fatalf("expected runner available")
	}
	issues, err := runner.ValidateConfig(context.Background(), "/etc/authelia/configuration.yml")
	if err != nil || len(issues) != 1 || issues[0].Severity != "error" {
		t.Fatalf("unexpected ValidateConfig: %+v err=%v", issues, err)
	}
	res, err := runner.CheckPolicy(context.Background(), "/etc/authelia/configuration.yml", PolicyCheckRequest{
		URL: "https://grafana.example.com", Method: "GET", Username: "alice", Groups: []string{"admins"},
	})
	if err != nil || res.Policy != "two_factor" || !res.Matched {
		t.Fatalf("unexpected CheckPolicy: %+v err=%v", res, err)
	}
	if !strings.Contains(strings.Join(captured, " "), "--groups admins") {
		t.Fatalf("expected --groups flag, got %v", captured)
	}
}
