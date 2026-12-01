package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  mode: test\n"), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}
	return path
}

func TestLoadAdminEnvironment(t *testing.T) {
	path := writeTestConfig(t)
	t.Setenv("ADMIN_EMAIL", "  Admin@Example.COM  ")
	t.Setenv("ADMIN_INITIAL_PASSWORD", "config-unit-password")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load valid admin environment: %v", err)
	}
	if cfg.Admin.Email != "admin@example.com" {
		t.Fatalf("admin email was not normalized: %s", cfg.Admin.Email)
	}
}

func TestLoadRejectsMissingOrInvalidAdminEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		errorSubstr string
	}{
		{name: "missing email", email: "", password: "config-unit-password", errorSubstr: "ADMIN_EMAIL is required"},
		{name: "invalid email", email: "invalid", password: "config-unit-password", errorSubstr: "ADMIN_EMAIL is invalid"},
		{name: "missing password", email: "admin@example.com", password: "", errorSubstr: "ADMIN_INITIAL_PASSWORD is required"},
		{name: "short password", email: "admin@example.com", password: "short", errorSubstr: "ADMIN_INITIAL_PASSWORD must be 8-72 bytes"},
		{name: "long password", email: "admin@example.com", password: strings.Repeat("a", 73), errorSubstr: "ADMIN_INITIAL_PASSWORD must be 8-72 bytes"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestConfig(t)
			t.Setenv("ADMIN_EMAIL", test.email)
			t.Setenv("ADMIN_INITIAL_PASSWORD", test.password)
			if _, err := Load(path); err == nil || !strings.Contains(err.Error(), test.errorSubstr) {
				t.Fatalf("Load error = %v, want substring %q", err, test.errorSubstr)
			}
		})
	}
}
