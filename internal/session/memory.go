package session

import (
	"context"
	"sync"
)

// MemoryStore keeps [Session] records in memory for the current process only.
type MemoryStore struct {
	mu      sync.RWMutex
	entries map[string]Session
}

// NewMemoryStore creates an empty [MemoryStore].
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries: make(map[string]Session),
	}
}

// Policy returns [PolicyNone].
func (*MemoryStore) Policy() Policy {
	return PolicyNone
}

// Load retrieves a [Session] from memory.
func (s *MemoryStore) Load(_ context.Context, url, username string) (Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sess, ok := s.entries[accountKey(url, username)]
	if !ok {
		return Session{}, ErrNotFound
	}
	return sess, nil
}

// Save stores sess in memory.
func (s *MemoryStore) Save(_ context.Context, sess Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries[accountKey(sess.URL, sess.Username)] = sess
	return nil
}

// Delete removes a [Session] from memory.
func (s *MemoryStore) Delete(_ context.Context, url, username string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.entries, accountKey(url, username))
	return nil
}
