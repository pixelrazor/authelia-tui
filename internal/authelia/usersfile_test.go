package authelia

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestUsersFileStoreCRUDAndDigestPreservation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "users_database.yml")
	store := NewUsersFileStore(path)

	if err := store.CreateUser(ctx, User{
		Username: "alice", DisplayName: "Alice", Email: "alice@example.com", Groups: []string{"admins"},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if err := store.SetPassword(ctx, "alice", "my-strong-password", "argon2id"); err != nil {
		t.Fatalf("SetPassword failed: %v", err)
	}

	// Update metadata must preserve stored digest.
	if err := store.UpdateUser(ctx, User{
		Username: "alice", DisplayName: "Alice Updated", Email: "alice2@example.com", Disabled: true,
	}); err != nil {
		t.Fatalf("UpdateUser failed: %v", err)
	}
	users, err := store.ListUsers(ctx)
	if err != nil || len(users) != 1 || !users[0].PasswordSet || users[0].PasswordScheme != "argon2id" || !users[0].Disabled {
		t.Fatalf("unexpected users after update: %+v err=%v", users, err)
	}

	// Verify file permission 0600.
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got err=%v mode=%v", err, info.Mode())
	}

	// Group sync.
	if err := store.SetUserGroups(ctx, "alice", []string{"admins", "dev"}); err != nil {
		t.Fatalf("SetUserGroups failed: %v", err)
	}
	groups, err := store.ListGroups(ctx)
	if err != nil || len(groups) != 2 {
		t.Fatalf("ListGroups = (%+v, %v)", groups, err)
	}
	if err := store.DeleteGroup(ctx, "dev"); err != nil {
		t.Fatalf("DeleteGroup failed: %v", err)
	}
	users, _ = store.ListUsers(ctx)
	if slices.Contains(users[0].Groups, "dev") {
		t.Fatalf("expected dev removed from alice")
	}

	// Member sync & user deletion.
	if err := store.SetGroupMembers(ctx, "sre", []string{"alice"}); err != nil {
		t.Fatalf("SetGroupMembers failed: %v", err)
	}
	users, _ = store.ListUsers(ctx)
	if !slices.Contains(users[0].Groups, "sre") {
		t.Fatalf("expected sre added to alice")
	}
	if err := store.DeleteUser(ctx, "alice"); err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}
	users, _ = store.ListUsers(ctx)
	if len(users) != 0 {
		t.Fatalf("expected empty users list after delete")
	}
}
