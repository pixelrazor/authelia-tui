package logging

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewCLI(t *testing.T) {
	var buf bytes.Buffer
	logger := NewCLI(&buf)
	logger.Error("boom", "code", 500)
	out := buf.String()
	if !strings.Contains(out, "authelia-tui") || !strings.Contains(out, "boom") {
		t.Fatalf("unexpected CLI output: %q", out)
	}
}

func TestNewTUIWithFileAndRing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	ring := NewRingBuffer(10)
	logger, closeFn, err := NewTUI(Options{
		FilePath: path,
		Level:    "debug",
		Ring:     ring,
	})
	if err != nil {
		t.Fatalf("NewTUI failed: %v", err)
	}
	logger.Debug("hello", "k", "v")
	if err := closeFn(); err != nil {
		t.Fatalf("closeFn failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat log file failed: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("log file mode = %o, want 600", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log file failed: %v", err)
	}
	if !strings.Contains(string(data), "hello") {
		t.Fatalf("log file missing entry: %q", string(data))
	}
	if ring.Len() != 1 {
		t.Fatalf("ring.Len() = %d, want 1", ring.Len())
	}
}

func TestNewTUIInvalidLevelAndDiscard(t *testing.T) {
	if _, _, err := NewTUI(Options{Level: "bogus"}); err == nil {
		t.Fatalf("expected error for invalid log level")
	}
	logger, closeFn, err := NewTUI(Options{})
	if err != nil {
		t.Fatalf("NewTUI discard failed: %v", err)
	}
	logger.Info("ignored")
	if err := closeFn(); err != nil {
		t.Fatalf("closeFn failed: %v", err)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("AUTHELIA_TUI_LOG", "/tmp/a.log")
	t.Setenv("AUTHELIA_TUI_LOG_LEVEL", "debug")
	opts := FromEnv()
	if opts.FilePath != "/tmp/a.log" || opts.Level != "debug" {
		t.Fatalf("unexpected FromEnv: %+v", opts)
	}
}
