package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/config"
)

func TestEffectiveDBURLPrefersDBURL(t *testing.T) {
	cfg := config.Defaults()
	if cfg.EffectiveDBURL() != "gatedock.db" {
		t.Fatalf("default db=%q", cfg.EffectiveDBURL())
	}
	t.Setenv("GATEDOCK_DB", "from-env.db")
	t.Setenv("GATEDOCK_DB_URL", "postgres://gatedock:gatedock@127.0.0.1:5432/gatedock?sslmode=disable")
	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EffectiveDBURL() != "postgres://gatedock:gatedock@127.0.0.1:5432/gatedock?sslmode=disable" {
		t.Fatalf("db url=%q", cfg.EffectiveDBURL())
	}
	if cfg.UsesSQLite() {
		t.Fatal("postgres URL should not report sqlite")
	}
}

func TestDefaultsValidate(t *testing.T) {
	cfg := config.Defaults()
	warnings, err := cfg.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if cfg.ConsoleAllowAnonymous("") {
		t.Fatal("console.allow_anonymous should default to false")
	}
}

func TestConsoleAllowAnonymousEnv(t *testing.T) {
	t.Setenv("GATEDOCK_CONSOLE_ALLOW_ANONYMOUS", "true")
	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ConsoleAllowAnonymous("console") {
		t.Fatal("expected console.allow_anonymous from env")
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
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "redirect_url") {
		t.Fatalf("expected redirect_url error, got %v", err)
	}
	cfg.OIDC.RedirectURL = "https://gatedock.example/auth/oidc/callback"
	if _, err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestOIDCClaimDefaults(t *testing.T) {
	eff := config.OIDCClaimMapping{}.Effective()
	if eff.UserID != "sub" || eff.Email != "email" || eff.Name != "name" || eff.Groups != "groups" || eff.Affiliation != "affiliation" {
		t.Fatalf("%+v", eff)
	}
}

func TestOIDCClaimEnvOverrides(t *testing.T) {
	t.Setenv("GATEDOCK_OIDC_CLAIM_USER_ID", "employeeNumber")
	t.Setenv("GATEDOCK_OIDC_CLAIM_EMAIL", "mail")
	t.Setenv("GATEDOCK_OIDC_CLAIM_NAME", "displayName")
	t.Setenv("GATEDOCK_OIDC_CLAIM_GROUPS", "isMemberOf")
	t.Setenv("GATEDOCK_OIDC_CLAIM_AFFILIATION", "eduPersonAffiliation")
	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OIDC.Claims.UserID != "employeeNumber" || cfg.OIDC.Claims.Email != "mail" ||
		cfg.OIDC.Claims.Name != "displayName" || cfg.OIDC.Claims.Groups != "isMemberOf" ||
		cfg.OIDC.Claims.Affiliation != "eduPersonAffiliation" {
		t.Fatalf("%+v", cfg.OIDC.Claims)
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

func TestValidateSAMLRequiresMetadataAndCerts(t *testing.T) {
	cfg := config.Defaults()
	cfg.SAML.Enabled = true
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "metadata") {
		t.Fatalf("expected metadata error, got %v", err)
	}
	cfg.SAML.MetadataURL = "https://idp.example/metadata"
	cfg.SAML.EntityID = "https://sp.example/metadata"
	cfg.SAML.ACSURL = "https://sp.example/acs"
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "cert_file") {
		t.Fatalf("expected cert_file error, got %v", err)
	}

	dir := t.TempDir()
	certPath := filepath.Join(dir, "sp.crt")
	keyPath := filepath.Join(dir, "sp.key")
	if err := os.WriteFile(certPath, []byte("cert"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.SAML.CertFile = certPath
	cfg.SAML.KeyFile = keyPath
	if _, err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSAMLAttributeDefaults(t *testing.T) {
	eff := config.SAMLAttributeMapping{}.Effective()
	if eff.UserID != "eduPersonPrincipalName" || eff.Username != "eduPersonPrincipalName" || eff.Groups != "isMemberOf" || eff.Affiliation != "eduPersonAffiliation" {
		t.Fatalf("%+v", eff)
	}
}

func TestSAMLEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	metaPath := filepath.Join(dir, "idp.xml")
	certPath := filepath.Join(dir, "sp.crt")
	keyPath := filepath.Join(dir, "sp.key")
	for _, p := range []string{metaPath, certPath, keyPath} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GATEDOCK_SAML_ENABLED", "true")
	t.Setenv("GATEDOCK_SAML_METADATA_FILE", metaPath)
	t.Setenv("GATEDOCK_SAML_ENTITY_ID", "https://sp.example/meta")
	t.Setenv("GATEDOCK_SAML_ACS_URL", "https://sp.example/acs")
	t.Setenv("GATEDOCK_SAML_CERT_FILE", certPath)
	t.Setenv("GATEDOCK_SAML_KEY_FILE", keyPath)
	t.Setenv("GATEDOCK_SAML_ATTR_USER_ID", "employeeNumber")
	t.Setenv("GATEDOCK_SAML_ATTR_USERNAME", "uid")
	t.Setenv("GATEDOCK_SAML_SIGN_REQUESTS", "true")

	cfg, err := config.ParseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SAML.Enabled || cfg.SAML.MetadataFile != metaPath || cfg.SAML.Attributes.Username != "uid" || cfg.SAML.Attributes.UserID != "employeeNumber" || !cfg.SAML.SignRequests {
		t.Fatalf("%+v", cfg.SAML)
	}
	if _, err := cfg.Validate(); err != nil {
		t.Fatal(err)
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

func TestBrandingEnvOverridesYAML(t *testing.T) {
	dir := t.TempDir()
	logoPath := filepath.Join(dir, "logo.svg")
	if err := os.WriteFile(logoPath, []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	yamlPath := filepath.Join(dir, "gatedock.yaml")
	if err := os.WriteFile(yamlPath, []byte(`
local_auth: true
branding:
  org_title: "YAML Org"
  subtitle: "YAML Subtitle"
  logo_url: "https://yaml.example/logo.png"
  header_bg: "#111111"
  nav_bg: "#222222"
  font_family: "YAML Font"
  accent_color: "#333333"
  custom_css: ".yaml{}"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GATEDOCK_BRANDING_ORG_TITLE", "Env Org")
	t.Setenv("GATEDOCK_BRANDING_SUBTITLE", "Env Subtitle")
	t.Setenv("GATEDOCK_BRANDING_LOGO_URL", "https://env.example/logo.png")
	t.Setenv("GATEDOCK_BRANDING_LOGO_FILE", logoPath)
	t.Setenv("GATEDOCK_BRANDING_HEADER_BG", "#0F172A")
	t.Setenv("GATEDOCK_BRANDING_NAV_BG", "#1E293B")
	t.Setenv("GATEDOCK_BRANDING_FONT_FAMILY", "Env Font, sans-serif")
	t.Setenv("GATEDOCK_BRANDING_ACCENT_COLOR", "#0EA5E9")
	t.Setenv("GATEDOCK_BRANDING_CUSTOM_CSS", ".env{}")
	t.Setenv("GATEDOCK_BRANDING_HEADER_COLOR", "#legacy")

	cfg, err := config.ParseFlags([]string{"--config", yamlPath})
	if err != nil {
		t.Fatal(err)
	}
	b := cfg.Branding
	if b.OrgTitle != "Env Org" ||
		b.Subtitle != "Env Subtitle" ||
		b.LogoURL != "https://env.example/logo.png" ||
		b.LogoFile != logoPath ||
		b.HeaderBG != "#0F172A" ||
		b.NavBG != "#1E293B" ||
		b.FontFamily != "Env Font, sans-serif" ||
		b.AccentColor != "#0EA5E9" ||
		b.CustomCSS != ".env{}" ||
		b.HeaderColor != "#legacy" {
		t.Fatalf("branding env should override yaml: %+v", b)
	}
	if b.EffectiveHeaderBG() != "#0F172A" {
		t.Fatalf("EffectiveHeaderBG=%q", b.EffectiveHeaderBG())
	}

	warnings, err := cfg.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "logo_file") {
		t.Fatalf("expected logo_file precedence warning, got %v", warnings)
	}
}

func TestValidateBrandingLogoFileMissing(t *testing.T) {
	cfg := config.Defaults()
	cfg.Branding.LogoFile = filepath.Join(t.TempDir(), "missing-logo.png")
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "logo_file") {
		t.Fatalf("expected logo_file error, got %v", err)
	}
}

func TestValidateBrandingLogoFileDirectory(t *testing.T) {
	cfg := config.Defaults()
	cfg.Branding.LogoFile = t.TempDir()
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("expected directory error, got %v", err)
	}
}

func TestValidateBrandingLogoFileOK(t *testing.T) {
	dir := t.TempDir()
	logoPath := filepath.Join(dir, "ok.png")
	if err := os.WriteFile(logoPath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.Branding.LogoFile = logoPath
	warnings, err := cfg.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
}

func TestAuditEnvAndValidate(t *testing.T) {
	dir := t.TempDir()
	auditPath := filepath.Join(dir, "audit.jsonl")
	yamlPath := filepath.Join(dir, "gatedock.yaml")
	if err := os.WriteFile(yamlPath, []byte(`
local_auth: true
audit:
  file: ""
  stdout: false
  retention_days: 30
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GATEDOCK_AUDIT_FILE", auditPath)
	t.Setenv("GATEDOCK_AUDIT_STDOUT", "true")
	t.Setenv("GATEDOCK_AUDIT_RETENTION_DAYS", "90")

	cfg, err := config.ParseFlags([]string{"--config", yamlPath})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Audit.File != auditPath || !cfg.Audit.Stdout || cfg.Audit.RetentionDays != 90 {
		t.Fatalf("audit env: %+v", cfg.Audit)
	}
	if _, err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}

	cfg.Audit.RetentionDays = -1
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "retention_days") {
		t.Fatalf("expected retention error, got %v", err)
	}

	cfg = config.Defaults()
	cfg.Audit.File = dir // directory, not a file path
	if _, err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "audit.file") {
		t.Fatalf("expected audit.file directory error, got %v", err)
	}
}
