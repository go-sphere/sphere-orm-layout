package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewEmptyConfigProvidesUsableDefaults(t *testing.T) {
	config := NewEmptyConfig()
	if config.API.JWT == "" {
		t.Fatal("generated API JWT secret must be non-empty")
	}
	if config.Database.Location == "" {
		t.Fatal("default database location must be non-empty")
	}
}

func TestNewConfigValidatesAPISecret(t *testing.T) {
	_, err := NewConfig(writeConfig(t, `{}`))
	if err == nil {
		t.Fatal("NewConfig() error = nil, want missing JWT error")
	}
	if got, want := err.Error(), "api jwt must be non-empty"; got != want {
		t.Errorf("NewConfig() error = %q, want %q", got, want)
	}
}

func TestNewConfigAppliesLogLevelDefault(t *testing.T) {
	config, err := NewConfig(writeConfig(t, `{"api":{"jwt":"api-secret"}}`))
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}
	if got, want := config.Log.Level, "info"; got != want {
		t.Errorf("Log.Level = %q, want %q", got, want)
	}
}

func TestNewConfigReadsDatabaseLocation(t *testing.T) {
	config, err := NewConfig(writeConfig(t, `{"api":{"jwt":"api-secret"},"database":{"location":"./var/test.sqlite3"}}`))
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}
	if got, want := config.Database.Location, "./var/test.sqlite3"; got != want {
		t.Errorf("Database.Location = %q, want %q", got, want)
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestNewConfigLoadsHTTPServerOptions(t *testing.T) {
	config, err := NewConfig(writeConfig(t, `{"api":{"jwt":"api-secret","http":{
		"trusted_proxies":["10.0.0.0/8"],"max_body_bytes":1024,"read_timeout_seconds":5,"idle_timeout_seconds":-1}}}`))
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}
	got := config.API.HTTP.Options
	if len(got.TrustedProxies) != 1 || got.TrustedProxies[0] != "10.0.0.0/8" ||
		got.MaxBodyBytes != 1024 || got.ReadTimeoutSeconds != 5 || got.IdleTimeoutSeconds != -1 {
		t.Errorf("API.HTTP options = %+v", got)
	}
}

func TestNewConfigRejectsInvalidTrustedProxy(t *testing.T) {
	_, err := NewConfig(writeConfig(t, `{"api":{"jwt":"api-secret","http":{"trusted_proxies":["proxy.internal"]}}}`))
	if err == nil || !strings.Contains(err.Error(), "api http: trusted_proxies") {
		t.Fatalf("NewConfig() error = %v, want a api http trusted_proxies error", err)
	}
}

func TestNewConfigExpandsEnvironmentVariables(t *testing.T) {
	path := writeConfig(t, `{"api":{"jwt":"${TEST_API_JWT}"}}`)
	if _, err := NewConfig(path); err == nil || !strings.Contains(err.Error(), "TEST_API_JWT") {
		t.Fatalf("NewConfig() error = %v, want one that names the unset variable", err)
	}
	t.Setenv("TEST_API_JWT", "from-env")
	config, err := NewConfig(path)
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}
	if got, want := config.API.JWT, "from-env"; got != want {
		t.Errorf("API.JWT = %q, want %q", got, want)
	}
}

func TestCheckUnknownFields(t *testing.T) {
	if err := CheckUnknownFields(writeConfig(t, `{"api":{"jwt":"api-secret","http":{"address":":1"}}}`)); err != nil {
		t.Fatalf("CheckUnknownFields() error = %v", err)
	}
	path := writeConfig(t, `{"api":{"jwt":"api-secret","http":{"adress":":1"}}}`)
	if err := CheckUnknownFields(path); err == nil || !strings.Contains(err.Error(), "adress") {
		t.Fatalf("CheckUnknownFields() error = %v, want one that names the key", err)
	}
	if _, err := NewConfig(path); err != nil {
		t.Fatalf("NewConfig() error = %v, want the key ignored", err)
	}
}
