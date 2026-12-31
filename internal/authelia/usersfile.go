package authelia

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v4"
)

type usersFileDoc struct {
	Users map[string]usersFileEntry `yaml:"users"`
}

type usersFileEntry struct {
	DisplayName string   `yaml:"displayname"`
	Email       string   `yaml:"email"`
	Password    string   `yaml:"password"`
	Groups      []string `yaml:"groups,omitempty"`
	Disabled    bool     `yaml:"disabled"`
	Locale      string   `yaml:"locale,omitempty"`
}

// UsersFileStore manages atomic read/write updates to an Authelia
// users_database.yml file while preserving existing password digests during
// metadata and group updates.
type UsersFileStore struct {
	mu   sync.Mutex
	path string
}

// NewUsersFileStore creates a [UsersFileStore] operating on path.
func NewUsersFileStore(path string) *UsersFileStore {
	return &UsersFileStore{path: path}
}

// Path returns the configured users_database.yml path.
func (s *UsersFileStore) Path() string {
	return s.path
}

// ListUsers returns sorted [User] records without exposing stored digests.
func (s *UsersFileStore) ListUsers(ctx context.Context) ([]User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	out := make([]User, 0, len(doc.Users))
	for uname, entry := range doc.Users {
		out = append(out, User{
			Username:       uname,
			DisplayName:    entry.DisplayName,
			Email:          entry.Email,
			Groups:         slices.Clone(entry.Groups),
			Disabled:       entry.Disabled,
			Locale:         entry.Locale,
			PasswordSet:    entry.Password != "",
			PasswordScheme: PasswordScheme(entry.Password),
		})
	}
	slices.SortFunc(out, func(a, b User) int {
		return strings.Compare(a.Username, b.Username)
	})
	return out, nil
}

// ListGroups derives sorted [Group] entries and their member lists from
// users_database.yml.
func (s *UsersFileStore) ListGroups(ctx context.Context) ([]Group, error) {
	users, err := s.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	byGroup := make(map[string][]string)
	for _, u := range users {
		for _, g := range u.Groups {
			byGroup[g] = append(byGroup[g], u.Username)
		}
	}
	out := make([]Group, 0, len(byGroup))
	for name, members := range byGroup {
		slices.Sort(members)
		out = append(out, Group{
			Name:    name,
			Members: members,
			Builtin: name == "authelia-admin",
		})
	}
	slices.SortFunc(out, func(a, b Group) int {
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

// CreateUser adds a new user entry to users_database.yml.
func (s *UsersFileStore) CreateUser(ctx context.Context, user User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateUsername(user.Username); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	if _, exists := doc.Users[user.Username]; exists {
		return fmt.Errorf("user %q already exists", user.Username)
	}
	doc.Users[user.Username] = usersFileEntry{
		DisplayName: user.DisplayName,
		Email:       user.Email,
		Groups:      slices.Clone(user.Groups),
		Disabled:    user.Disabled,
		Locale:      user.Locale,
	}
	return s.writeLocked(doc)
}

// UpdateUser updates metadata fields for an existing user while preserving the
// stored password digest.
func (s *UsersFileStore) UpdateUser(ctx context.Context, user User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	entry, exists := doc.Users[user.Username]
	if !exists {
		return fmt.Errorf("user %q not found", user.Username)
	}
	entry.DisplayName = user.DisplayName
	entry.Email = user.Email
	entry.Disabled = user.Disabled
	if user.Locale != "" {
		entry.Locale = user.Locale
	}
	doc.Users[user.Username] = entry
	return s.writeLocked(doc)
}

// SetPassword hashes newPassword with scheme and updates only the user's
// password digest atomically.
func (s *UsersFileStore) SetPassword(ctx context.Context, username, newPassword, scheme string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	digest, err := HashPassword(newPassword, scheme)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	entry, exists := doc.Users[username]
	if !exists {
		return fmt.Errorf("user %q not found", username)
	}
	entry.Password = digest
	doc.Users[username] = entry
	return s.writeLocked(doc)
}

// DeleteUser removes a user entry from users_database.yml.
func (s *UsersFileStore) DeleteUser(ctx context.Context, username string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	if _, exists := doc.Users[username]; !exists {
		return fmt.Errorf("user %q not found", username)
	}
	delete(doc.Users, username)
	return s.writeLocked(doc)
}

// SetUserGroups replaces the groups slice for username.
func (s *UsersFileStore) SetUserGroups(ctx context.Context, username string, groups []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	entry, exists := doc.Users[username]
	if !exists {
		return fmt.Errorf("user %q not found", username)
	}
	clean := slices.Clone(groups)
	slices.Sort(clean)
	entry.Groups = clean
	doc.Users[username] = entry
	return s.writeLocked(doc)
}

// DeleteGroup strips name from every user's groups list.
func (s *UsersFileStore) DeleteGroup(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if name == "authelia-admin" {
		return fmt.Errorf("cannot delete built-in group %q", name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	for uname, entry := range doc.Users {
		entry.Groups = slices.DeleteFunc(entry.Groups, func(g string) bool { return g == name })
		doc.Users[uname] = entry
	}
	return s.writeLocked(doc)
}

// SetGroupMembers updates every user's membership in group name.
func (s *UsersFileStore) SetGroupMembers(ctx context.Context, name string, members []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateGroupName(name); err != nil {
		return err
	}
	want := make(map[string]bool, len(members))
	for _, m := range members {
		want[m] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.readLocked()
	if err != nil {
		return err
	}
	for uname, entry := range doc.Users {
		has := slices.Contains(entry.Groups, name)
		if want[uname] && !has {
			entry.Groups = append(entry.Groups, name)
			slices.Sort(entry.Groups)
		} else if !want[uname] && has {
			entry.Groups = slices.DeleteFunc(entry.Groups, func(g string) bool { return g == name })
		}
		doc.Users[uname] = entry
	}
	return s.writeLocked(doc)
}

func (s *UsersFileStore) readLocked() (usersFileDoc, error) {
	if s.path == "" {
		return usersFileDoc{}, errors.New("users file path must not be empty")
	}
	// #nosec G304 -- path is explicitly configured by the user.
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return usersFileDoc{Users: make(map[string]usersFileEntry)}, nil
		}
		return usersFileDoc{}, fmt.Errorf("read users file %q: %w", s.path, err)
	}
	var doc usersFileDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return usersFileDoc{}, fmt.Errorf("parse users file %q: %w", s.path, err)
	}
	if doc.Users == nil {
		doc.Users = make(map[string]usersFileEntry)
	}
	return doc, nil
}

func (s *UsersFileStore) writeLocked(doc usersFileDoc) error {
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal users file: %w", err)
	}
	return writeFileAtomic0600(s.path, data)
}

func writeFileAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create dir %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".authelia-tui-yaml-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in %q: %w", dir, err)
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
		return fmt.Errorf("chmod temp file %q: %w", tmpPath, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file %q: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace file %q: %w", path, err)
	}
	cleanup = false
	return nil
}
