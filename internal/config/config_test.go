package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/config"
)

func TestDefaultsValidate(t *testing.T) {
	cfg := config.Defaults()
	warnings, err := cfg.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
}

func TestEnvOverridesYAMLAndFlagsWin(t *testing.T) {
	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "gatedock.yaml")
	if err := os.WriteFile(yamlPath, []byte(`
listen: ":9000"
db: "from-yaml.db"
public_url: "http://yaml.example"
local_auth: true
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GATEDOCK_LISTEN", ":9100")
	t.Setenv("GATEDOCK_DB", "from-env.db")
	t.Setenv("GATEDOCK_PUBLIC_URL", "http://env.example")
	t.Setenv("GATEDOCK_COOKIE_SECURE", "true")
	t.Setenv("GATEDOCK_SESSION_IDLE", "1h")

	cfg, err := config.ParseFlags([]string{"--config", yamlPath})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":9100" || cfg.DBPath != "from-env.db" || cfg.PublicURL != "http://env.example" {
		t.Fatalf("env should override yaml: %+v", cfg)
	}
	if !cfg.CookieSecure || cfg.SessionIdle != time.Hour {
		t.Fatalf("bool/duration env: %+v", cfg)
	}

	cfg, err = config.ParseFlags([]string{
		"--config", yamlPath,
		"--listen", ":9200",
		"--db", "from-flag.db",
		"--public-url", "http://flag.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":9200" || cfg.DBPath != "from-flag.db" || cfg.PublicURL != "http://flag.example" {
		t.Fatalf("flags should override env: %+v", cfg)
	}
}

func TestGATEDOCK_CONFIGPath(t *testing.T) {
	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "from-env-config.yaml")
	if err := os.WriteFile(yamlPath, []byte("db: env-config.db\nlocal_auth: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GATEDOCK_CONFIG", yamlPath)
	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBPath != "env-config.db" {
		t.Fatalf("db=%q", cfg.DBPath)
	}
}

func TestOIDCClientSecretFile(t *testing.T) {
	dir := t.TempDir()
	secretPath := filepath.Join(dir, "oidc-secret")
	if err := os.WriteFile(secretPath, []byte("  super-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GATEDOCK_OIDC_CLIENT_SECRET_FILE", secretPath)
	t.Setenv("GATEDOCK_OIDC_CLIENT_SECRET", "ignored-when-file-set")
	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OIDC.ClientSecret != "super-secret" {
		t.Fatalf("secret=%q", cfg.OIDC.ClientSecret)
	}
}

func TestValidateOIDCRequiresIssuer(t *testing.T) {
	cfg := config.Defaults()
	cfg.OIDC.Enabled = true
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "issuer") {
		t.Fatalf("expected issuer error, got %v", err)
	}
	cfg.OIDC.Issuer = "https://login.example"
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "client_id") {
		t.Fatalf("expected client_id error, got %v", err)
	}
	cfg.OIDC.ClientID = "gatedock"
	if _, err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRequiresAuthMethod(t *testing.T) {
	cfg := config.Defaults()
	cfg.LocalAuth = false
	cfg.OIDC.Enabled = false
	cfg.SAML.Enabled = false
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "authentication") {
		t.Fatalf("expected auth error, got %v", err)
	}
}

func TestValidateHTTPSCookieWarning(t *testing.T) {
	cfg := config.Defaults()
	cfg.PublicURL = "https://gatedock.example"
	cfg.CookieSecure = false
	warnings, err := cfg.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "cookie_secure") {
		t.Fatalf("warnings=%v", warnings)
	}
}
