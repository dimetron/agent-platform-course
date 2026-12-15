package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `# A comment that must stay.
realm: platform
# The list.
realmConfig:
  roles:
    - { name: mcp-user, description: "May call the read-only MCP tools" }
    - { name: mcp-admin, description: "May call every MCP tool" }
  users:
    - { username: alice, firstName: Alice, lastName: Admin, roles: [mcp-user, mcp-admin] }
    - { username: bob, firstName: Bob, lastName: User, roles: [mcp-user] }
# After the list.
publicUrl: http://keycloak.localhost:8080
`

func tempValues(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "values.yaml")
	if err := os.WriteFile(f, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

func do(t *testing.T, f string, args ...string) error {
	t.Helper()
	return run(append([]string{"--file", f}, args...))
}

func TestGrantAndRevokeLeaveTheRestOfTheFileAlone(t *testing.T) {
	f := tempValues(t)
	if err := do(t, f, "grant", "bob", "mcp-admin"); err != nil {
		t.Fatal(err)
	}
	cfg, err := load(f)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Users[1].Roles, ","); got != "mcp-user,mcp-admin" {
		t.Errorf("bob's roles = %s", got)
	}
	if err := do(t, f, "revoke", "bob", "mcp-admin"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if string(b) != sample {
		t.Errorf("a grant and a revoke must give the file back unchanged:\n%s", b)
	}
}

func TestAddUserRoleAndRemove(t *testing.T) {
	f := tempValues(t)
	if err := do(t, f, "add", "carol", "--roles", "mcp-auditor"); err == nil {
		t.Error("a user must not get a role that is not in Git")
	}
	for _, step := range [][]string{
		{"role", "add", "mcp-auditor", "--description", "May read: the audit log"},
		{"add", "carol", "--roles", "mcp-auditor", "--first", "Carol"},
	} {
		if err := do(t, f, step...); err != nil {
			t.Fatalf("%v: %v", step, err)
		}
	}
	cfg, _ := load(f)
	if len(cfg.Users) != 3 || cfg.Users[2].Username != "carol" || cfg.Users[2].FirstName != "Carol" {
		t.Errorf("users = %+v", cfg.Users)
	}
	if cfg.Roles[2].Description != "May read: the audit log" {
		t.Errorf("a description with a colon must survive: %q", cfg.Roles[2].Description)
	}
	if err := do(t, f, "role", "remove", "mcp-auditor"); err == nil {
		t.Error("a role that a user still has must not be removed")
	}
	for _, step := range [][]string{{"remove", "carol"}, {"role", "remove", "mcp-auditor"}} {
		if err := do(t, f, step...); err != nil {
			t.Fatalf("%v: %v", step, err)
		}
	}
	b, _ := os.ReadFile(f)
	if string(b) != sample {
		t.Errorf("the file must be back to the start:\n%s", b)
	}
}

func TestRefusals(t *testing.T) {
	f := tempValues(t)
	for _, bad := range [][]string{
		{"grant", "nobody", "mcp-user"},
		{"grant", "bob", "mcp-user"},
		{"grant", "bob", "no-such-role"},
		{"revoke", "bob", "mcp-admin"},
		{"add", "alice"},
		{"add", "Bad Name"},
		{"remove", "nobody"},
		{"role", "add", "mcp-user"},
		{"frobnicate"},
	} {
		if err := do(t, f, bad...); err == nil {
			t.Errorf("%v must be refused", bad)
		}
	}
	b, _ := os.ReadFile(f)
	if string(b) != sample {
		t.Error("a refused command must not change the file")
	}
}
