package auth

import (
	"context"
	"path/filepath"
	"testing"
)

// A directory search typed exactly as a non-ASCII name is stored finds it.
// SQLite's LOWER folds ASCII only, so the query must not be folded further.
func TestUserListSearchFindsNonASCIINameAsStored(t *testing.T) {
	t.Parallel()
	store, err := NewStore(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	for email, name := range map[string]string{"emile@example.com": "Émile Zola", "ops@example.com": "Ops"} {
		if _, err := store.CreateUser(ctx, email, name, "hash", RoleRead, "active"); err != nil {
			t.Fatalf("CreateUser(%q) error = %v", email, err)
		}
	}
	for _, query := range []string{"Émile", "Émile Zola", "ZOLA"} {
		options := UserListOptions{Query: query}
		users, err := store.ListUsers(ctx, options)
		if err != nil {
			t.Fatalf("ListUsers(%q) error = %v", query, err)
		}
		total, err := store.CountFilteredUsers(ctx, options)
		if err != nil || len(users) != 1 || total != 1 || users[0].Name != "Émile Zola" {
			t.Fatalf("search %q listed %d users (total %d, err %v), want Émile Zola", query, len(users), total, err)
		}
	}
}

// An audit search typed as a non-ASCII resource is stored finds its entry.
func TestAuditLogSearchFindsNonASCIITextAsStored(t *testing.T) {
	t.Parallel()
	store, err := NewStore(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	for _, resource := range []string{"recipe/Überblick", "recipe/other"} {
		if err := store.AddAuditLog(ctx, AuditLog{Action: "recipe.update", Resource: resource, Method: "PUT", Path: "/api/recipe", StatusCode: 200}); err != nil {
			t.Fatalf("AddAuditLog() error = %v", err)
		}
	}
	logs, total, err := store.QueryAuditLogs(ctx, AuditLogListOptions{Query: "Überblick"})
	if err != nil || total != 1 || len(logs) != 1 || logs[0].Resource != "recipe/Überblick" {
		t.Fatalf("search Überblick listed %d (total %d, err %v), want recipe/Überblick", len(logs), total, err)
	}
}
