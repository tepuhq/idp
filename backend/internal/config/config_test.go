package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// resetGlobals resets package-level state between tests.
//
// The config package uses singletons (sync.Once), so tests must
// clear shared state to remain independent.
func resetGlobals() {
	cfg = nil
	err = nil
	once = sync.Once{}
	validate = nil
	validateOnce = sync.Once{}
}

// unsetEnv removes a variable for the duration of the test. t.Setenv
// registers the cleanup that restores the original state.
func unsetEnv(t *testing.T, key string) {
	t.Helper()

	t.Setenv(key, "")
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("failed to unset %s: %v", key, err)
	}
}

// setValidEnv populates a valid environment used as a baseline by
// multiple tests. SERVER_PORT is left unset so the default applies, and
// CONFIG_DIR is an empty directory so a local .env cannot interfere.
func setValidEnv(t *testing.T) {
	t.Helper()

	t.Setenv("SERVER_ENV", "development")
	unsetEnv(t, "SERVER_PORT")
	unsetEnv(t, "TEPU_TARGET")
	t.Setenv("CONFIG_DIR", t.TempDir())
	t.Setenv("AWS_ENDPOINT_URL", "http://localhost:4566")
}

// Ensures the validator is initialized once.
func TestGetValidator_Singleton(t *testing.T) {
	resetGlobals()

	first := getValidator()
	second := getValidator()

	if first == nil || second == nil {
		t.Fatal("expected validator instance")
	}
	if first != second {
		t.Fatal("expected singleton validator instance")
	}
}

// Ensures loadEnvFile loads env vars from a file.
func TestLoadEnvFile_LoadsEnvFile(t *testing.T) {
	resetGlobals()

	configDir := t.TempDir()
	filePath := filepath.Join(configDir, ".env.test")

	if err := os.WriteFile(filePath, []byte("CONFIG_TEST_VAR=loaded\n"), 0644); err != nil {
		t.Fatalf("failed to write env file: %v", err)
	}

	if err := os.Unsetenv("CONFIG_TEST_VAR"); err != nil {
		t.Fatalf("failed to unset CONFIG_TEST_VAR: %v", err)
	}
	loadEnvFile(filePath)

	if got := os.Getenv("CONFIG_TEST_VAR"); got != "loaded" {
		t.Fatalf("expected CONFIG_TEST_VAR=loaded, got: %q", got)
	}
}

// Ensures missing env files do not mutate environment variables.
func TestLoadEnvFile_MissingFile(t *testing.T) {
	resetGlobals()

	configDir := t.TempDir()
	filePath := filepath.Join(configDir, ".env.missing")

	if err := os.Unsetenv("CONFIG_TEST_VAR"); err != nil {
		t.Fatalf("failed to unset CONFIG_TEST_VAR: %v", err)
	}
	loadEnvFile(filePath)

	if got := os.Getenv("CONFIG_TEST_VAR"); got != "" {
		t.Fatalf("expected CONFIG_TEST_VAR to be unset, got: %q", got)
	}
}

// Verifies that configuration is loaded only once and
// subsequent calls return the same cached instance.
func TestLoad_Singleton(t *testing.T) {
	resetGlobals()

	setValidEnv(t)

	cfg1, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("SERVER_PORT", "9999")

	cfg2, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg1 != cfg2 {
		t.Fatal("expected same config instance")
	}

	if cfg2.Server.Port != 8081 {
		t.Fatalf("singleton should not reload configuration: expected port 8081, got %d", cfg2.Server.Port)
	}
}

// Ensures that .env files are ignored when running in production
// and only system environment variables are used.
func TestLoadConfig_ProductionSkipsDotEnv(t *testing.T) {
	resetGlobals()

	configDir := t.TempDir()

	setValidEnv(t)

	t.Setenv("CONFIG_DIR", configDir)
	t.Setenv("SERVER_ENV", "production")

	err := os.WriteFile(
		filepath.Join(configDir, ".env"),
		[]byte("SERVER_PORT=9999"),
		0644,
	)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Server.Port != 8081 {
		t.Fatalf("expected default port 8081 (.env ignored in production), got %d", cfg.Server.Port)
	}
}

// Ensures that .env.<environment> wins over .env, and that system
// environment variables win over both.
func TestLoadConfig_DotEnvPrecedence(t *testing.T) {
	resetGlobals()
	setValidEnv(t)

	configDir := t.TempDir()
	t.Setenv("CONFIG_DIR", configDir)

	files := map[string]string{
		".env":             "SERVER_PORT=1111",
		".env.development": "SERVER_PORT=2222",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(configDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	c, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Port != 2222 {
		t.Fatalf("expected port 2222 from .env.development, got %d", c.Server.Port)
	}

	t.Setenv("SERVER_PORT", "3333")

	c, err = loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Port != 3333 {
		t.Fatalf("expected port 3333 from the system environment, got %d", c.Server.Port)
	}
}

// Ensures that only local endpoints are accepted.
func TestLoadConfig_AwsEndpointUrl(t *testing.T) {
	tests := []struct {
		name, url string
		wantErr   bool
	}{
		{"missing", "", true},
		{"localhost", "http://localhost:4566", false},
		{"loopback IPv4", "http://127.0.0.1:4566", false},
		{"loopback IPv6", "http://[::1]:4566", false},
		{"real AWS", "https://s3.amazonaws.com", true},
		{"misleading host", "http://localhost.example.com", true},
		{"unsupported scheme", "ftp://localhost:4566", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetGlobals()
			setValidEnv(t)
			t.Setenv("AWS_ENDPOINT_URL", tt.url)

			c, err := loadConfig()
			if (err != nil) != tt.wantErr {
				t.Fatalf("loadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && c.AWS.EndpointUrl != tt.url {
				t.Fatalf("expected endpoint %q, got %q", tt.url, c.AWS.EndpointUrl)
			}
		})
	}
}

// Ensures that real AWS is used only when it is requested, without a local endpoint.
func TestLoadConfig_Target(t *testing.T) {
	const local = "http://localhost:4566"

	tests := []struct {
		name, target, url string
		wantTarget        string // empty when an error is expected
	}{
		{"default", "", local, TargetFloci},
		{"floci without endpoint", "floci", "", ""},
		{"aws", "aws", "", TargetAWS},
		{"aws with a local endpoint", "aws", local, ""},
		{"unknown", "azure", local, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetGlobals()
			setValidEnv(t)
			if tt.target != "" {
				t.Setenv("TEPU_TARGET", tt.target)
			}
			t.Setenv("AWS_ENDPOINT_URL", tt.url)

			c, err := loadConfig()
			if (err != nil) != (tt.wantTarget == "") {
				t.Fatalf("unexpected result: %v", err)
			}
			if err == nil && c.Tepu.Target != tt.wantTarget {
				t.Errorf("got target %q, want %q", c.Tepu.Target, tt.wantTarget)
			}
		})
	}
}
