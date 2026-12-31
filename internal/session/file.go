package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const sessionsFileName = "sessions.json"

// FileStore persists [Session] records in a private 0600 JSON file inside the
// cache directory (separate from config.json so dotfiles remain safe).
type FileStore struct {
	mu   sync.Mutex
	path string
}

// NewFileStore constructs a [FileStore] storing sessions inside cacheDir.
func NewFileStore(cacheDir string) (*FileStore, error) {
	if cacheDir == "" {
		return nil, errors.New("session cache dir must not be empty")
	}
	return &FileStore{
		path: filepath.Join(cacheDir, sessionsFileName),
	}, nil
}

// Policy returns [PolicyFile].
func (*FileStore) Policy() Policy {
	return PolicyFile
}

// Load reads the matching [Session] from disk.
func (s *FileStore) Load(_ context.Context, url, username string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := s.readAllLocked()
	if err != nil {
		return Session{}, err
	}
	sess, ok := entries[accountKey(url, username)]
	if !ok {
		return Session{}, ErrNotFound
	}
	return sess, nil
}

// Save writes sess atomically to the 0600 session cache file.
func (s *FileStore) Save(_ context.Context, sess Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := s.readAllLocked()
	if err != nil {
		return err
	}
	entries[accountKey(sess.URL, sess.Username)] = sess
	return s.writeAllLocked(entries)
}

// Delete removes the matching [Session] entry from disk.
func (s *FileStore) Delete(_ context.Context, url, username string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := s.readAllLocked()
	if err != nil {
		return err
	}
	key := accountKey(url, username)
	if _, ok := entries[key]; !ok {
		return nil
	}
	delete(entries, key)
	return s.writeAllLocked(entries)
}

func (s *FileStore) readAllLocked() (map[string]Session, error) {
	// #nosec G304 -- path is built from cache dir + constant filename.
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make(map[string]Session), nil
		}
		return nil, fmt.Errorf("read session file %q: %w", s.path, err)
	}
	if len(data) == 0 {
		return make(map[string]Session), nil
	}
	var entries map[string]Session
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse session file %q: %w", s.path, err)
	}
	if entries == nil {
		entries = make(map[string]Session)
	}
	return entries, nil
}

func (s *FileStore) writeAllLocked(entries map[string]Session) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create session dir %q: %w", dir, err)
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal sessions: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".sessions-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp session file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp session file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp session file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp session file: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("replace session file %q: %w", s.path, err)
	}
	cleanup = false
	return nil
}
