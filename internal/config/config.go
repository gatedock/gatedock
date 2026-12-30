// Package config loads GateDock startup configuration.
package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is startup-only configuration.
type Config struct {
	ListenAddr           string        `yaml:"listen"`
	DBPath               string        `yaml:"db"`
	DBURL                string        `yaml:"db_url"`
	PublicURL            string        `yaml:"public_url"`
	ConsoleDir           string        `yaml:"console_dir"`
	Dev                  bool          `yaml:"dev"`
	SessionIdle          time.Duration `yaml:"session_idle"`
	SessionMax           time.Duration `yaml:"session_max"`
	DiscoveryPoll        time.Duration `yaml:"discovery_poll"`
	PolicyPoll           time.Duration `yaml:"policy_poll"`
	AuthCacheTTL         time.Duration `yaml:"auth_cache_ttl"`
	CookieSecure         bool          `yaml:"cookie_secure"`
	CookieName           string        `yaml:"cookie_name"`
	LocalAuth            bool          `yaml:"local_auth"`
	AssertionKey         string        `yaml:"assertion_key"`
	AssertionKeyFile     string        `yaml:"assertion_key_file"`
	KeyEncryptionKey     string        `yaml:"key_encryption_key"`
	KeyEncryptionKeyFile string        `yaml:"key_encryption_key_file"`
	AssertionRotateEvery time.Duration `yaml:"assertion_rotate_every"`
	AssertionPrepublish  time.Duration `yaml:"assertion_prepublish"`
	AssertionGrace       time.Duration `yaml:"assertion_grace"`
	OIDC                 OIDCConfig    `yaml:"oidc"`
	SAML                 SAMLConfig    `yaml:"saml"`
	Branding             Branding      `yaml:"branding"`
	Audit                AuditConfig   `yaml:"audit"`
	Console              ConsoleConfig `yaml:"console"`
}

// ConsoleConfig controls Web Console bootstrap behaviour.
// A future multi-console release (#59) can key these settings by path prefix;
// callers should use ConsoleAllowAnonymous so that lookup stays in one place.
type ConsoleConfig struct {
	AllowAnonymous bool `yaml:"allow_anonymous"`
}

// ConsoleAllowAnonymous reports whether the Console identified by consoleID
// may load without a session. consoleID is unused until multiple Consoles exist.
func (c Config) ConsoleAllowAnonymous(consoleID string) bool {
	_ = consoleID
	return c.Console.AllowAnonymous
}

// AuditConfig controls optional SIEM sinks and SQLite retention.
// The SQLite audit table is always written; file/stdout sinks are off by default.
type AuditConfig struct {
	File          string `yaml:"file"`           // append JSON lines (Alloy/Promtail tail)
	Stdout        bool   `yaml:"stdout"`         // JSON lines to stdout (container log collectors)
	RetentionDays int    `yaml:"retention_days"` // 0 = keep forever; prune older SQLite rows when > 0
}

// OIDCConfig wires an OpenID Connect provider (authorization code + PKCE).
type OIDCConfig struct {
	Enabled      bool             `yaml:"enabled"`
	Issuer       string           `yaml:"issuer"`
	ClientID     string           `yaml:"client_id"`
	ClientSecret string           `yaml:"client_secret"`
	RedirectURL  string           `yaml:"redirect_url"`
	Claims       OIDCClaimMapping `yaml:"claims"`
	// GroupMapping maps IdP group/affiliation values to GateDock group names.
	// Unmapped values are used as GateDock group names as-is.
	GroupMapping map[string]string `yaml:"group_mapping"`
}

// OIDCClaimMapping selects ID token / UserInfo claim names.
type OIDCClaimMapping struct {
	UserID      string `yaml:"user_id"`     // stable account link; default: sub
	Email       string `yaml:"email"`       // default: email
	Name        string `yaml:"name"`        // display name; default: name
	Groups      string `yaml:"groups"`      // default: groups
	Affiliation string `yaml:"affiliation"` // default: affiliation
}

// Effective returns claim names with OIDC defaults.
func (m OIDCClaimMapping) Effective() OIDCClaimMapping {
	out := m
	if strings.TrimSpace(out.UserID) == "" {
		out.UserID = "sub"
	}
	if strings.TrimSpace(out.Email) == "" {
		out.Email = "email"
	}
	if strings.TrimSpace(out.Name) == "" {
		out.Name = "name"
	}
	if strings.TrimSpace(out.Groups) == "" {
		out.Groups = "groups"
	}
	if strings.TrimSpace(out.Affiliation) == "" {
		out.Affiliation = "affiliation"
	}
	return out
}

// SAMLConfig wires a SAML 2.0 Service Provider (crewjam/saml).
type SAMLConfig struct {
	Enabled           bool                 `yaml:"enabled"`
	MetadataURL       string               `yaml:"metadata_url"`  // IdP metadata URL
	MetadataFile      string               `yaml:"metadata_file"` // IdP metadata file (alternative to URL)
	EntityID          string               `yaml:"entity_id"`
	ACSURL            string               `yaml:"acs_url"`
	SPMetadataURL     string               `yaml:"sp_metadata_url"` // SP metadata endpoint; default PublicURL + /auth/saml/metadata
	CertFile          string               `yaml:"cert_file"`
	KeyFile           string               `yaml:"key_file"`
	SignRequests      bool                 `yaml:"sign_requests"`
	AllowIDPInitiated bool                 `yaml:"allow_idp_initiated"`
	Attributes        SAMLAttributeMapping `yaml:"attributes"`
	// GroupMapping maps IdP group/affiliation values to GateDock group names.
	// Unmapped values are used as GateDock group names as-is.
	GroupMapping map[string]string `yaml:"group_mapping"`
}

// SAMLAttributeMapping selects SAML assertion attributes (Name or FriendlyName).
type SAMLAttributeMapping struct {
	UserID      string `yaml:"user_id"`      // stable account link; default: eduPersonPrincipalName
	Username    string `yaml:"username"`     // default: eduPersonPrincipalName
	Email       string `yaml:"email"`        // default: mail
	DisplayName string `yaml:"display_name"` // default: displayName
	Groups      string `yaml:"groups"`       // default: isMemberOf
	Affiliation string `yaml:"affiliation"`  // default: eduPersonAffiliation
}

// Effective returns attribute names with Shibboleth-oriented defaults.
func (m SAMLAttributeMapping) Effective() SAMLAttributeMapping {
	out := m
	if strings.TrimSpace(out.UserID) == "" {
		out.UserID = "eduPersonPrincipalName"
	}
	if strings.TrimSpace(out.Username) == "" {
		out.Username = "eduPersonPrincipalName"
	}
	if strings.TrimSpace(out.Email) == "" {
		out.Email = "mail"
	}
	if strings.TrimSpace(out.DisplayName) == "" {
		out.DisplayName = "displayName"
	}
	if strings.TrimSpace(out.Groups) == "" {
		out.Groups = "isMemberOf"
	}
	if strings.TrimSpace(out.Affiliation) == "" {
		out.Affiliation = "eduPersonAffiliation"
	}
	return out
}

// Branding overrides defaults from config file.
// Outer Console chrome only — the Docked App content pane stays light.
type Branding struct {
	OrgTitle    string `yaml:"org_title"`
	Subtitle    string `yaml:"subtitle"`
	LogoURL     string `yaml:"logo_url"`
	LogoFile    string `yaml:"logo_file"` // local/mounted image path; served by GateDock
	HeaderBG    string `yaml:"header_bg"`
	HeaderColor string `yaml:"header_color"` // legacy alias for header_bg
	NavBG       string `yaml:"nav_bg"`
	FontFamily  string `yaml:"font_family"`
	AccentColor string `yaml:"accent_color"`
	CustomCSS   string `yaml:"custom_css"`
}

// EffectiveHeaderBG returns header_bg, falling back to legacy header_color.
func (b Branding) EffectiveHeaderBG() string {
	if b.HeaderBG != "" {
		return b.HeaderBG
	}
	return b.HeaderColor
}

// Defaults returns a sensible config.
func Defaults() Config {
	return Config{
		ListenAddr:           ":8080",
		DBPath:               "gatedock.db",
		DBURL:                "",
		PublicURL:            "http://localhost:8080",
		SessionIdle:          12 * time.Hour,
		SessionMax:           7 * 24 * time.Hour,
		DiscoveryPoll:        5 * time.Minute,
		PolicyPoll:           3 * time.Second,
		AuthCacheTTL:         20 * time.Second,
		AssertionRotateEvery: 90 * 24 * time.Hour,
		AssertionPrepublish:  24 * time.Hour,
		AssertionGrace:       5 * time.Minute,
		CookieName:           "gatedock_session",
		LocalAuth:            true,
	}
}

// LoadFromFile reads YAML config.
func LoadFromFile(path string) (Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// ParseFlags merges config with precedence:
// defaults → YAML (--config or GATEDOCK_CONFIG) → GATEDOCK_* env → CLI flags.
func ParseFlags(args []string) (Config, error) {
	cfg := Defaults()
	fs := flag.NewFlagSet("gatedock", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to YAML config")
	listen := fs.String("listen", "", "listen address")
	db := fs.String("db", "", "SQLite database path or database URL")
	dbURL := fs.String("db-url", "", "database connection URL (sqlite://, postgres://, mysql://)")
	publicURL := fs.String("public-url", "", "public base URL")
	consoleDir := fs.String("console-dir", "", "override embedded Console with a static directory")
	dev := fs.Bool("dev", false, "development mode (seed admin/admin, local auth)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}

	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	path := *configPath
	if path == "" {
		path = strings.TrimSpace(os.Getenv("GATEDOCK_CONFIG"))
	}
	if path != "" {
		loaded, err := LoadFromFile(path)
		if err != nil {
			return cfg, fmt.Errorf("config: %w", err)
		}
		cfg = loaded
	}

	if err := applyEnv(&cfg); err != nil {
		return cfg, err
	}

	if setFlags["listen"] && *listen != "" {
		cfg.ListenAddr = *listen
	}
	if setFlags["db"] && *db != "" {
		cfg.DBPath = *db
		cfg.DBURL = ""
	}
	if setFlags["db-url"] && *dbURL != "" {
		cfg.DBURL = *dbURL
	}
	if setFlags["public-url"] && *publicURL != "" {
		cfg.PublicURL = *publicURL
	}
	if setFlags["console-dir"] {
		cfg.ConsoleDir = *consoleDir
	}
	if setFlags["dev"] && *dev {
		cfg.Dev = true
		cfg.LocalAuth = true
	}
	return cfg, nil
}

func applyEnv(cfg *Config) error {
	if v, ok := lookupEnv("GATEDOCK_LISTEN"); ok {
		cfg.ListenAddr = v
	}
	if v, ok := lookupEnv("GATEDOCK_DB"); ok {
		cfg.DBPath = v
	}
	if err := applySecret(&cfg.DBURL, "GATEDOCK_DB_URL", "GATEDOCK_DB_URL_FILE"); err != nil {
		return err
	}
	if err := applySecret(&cfg.AssertionKey, "GATEDOCK_ASSERTION_KEY", "GATEDOCK_ASSERTION_KEY_FILE"); err != nil {
		return err
	}
	if v, ok := lookupEnv("GATEDOCK_ASSERTION_KEY_FILE"); ok {
		cfg.AssertionKeyFile = v
	}
	if err := applySecret(&cfg.KeyEncryptionKey, "GATEDOCK_KEY_ENCRYPTION_KEY", "GATEDOCK_KEY_ENCRYPTION_KEY_FILE"); err != nil {
		return err
	}
	if v, ok := lookupEnv("GATEDOCK_KEY_ENCRYPTION_KEY_FILE"); ok {
		cfg.KeyEncryptionKeyFile = v
	}
	if v, ok := lookupEnv("GATEDOCK_ASSERTION_ROTATE_EVERY"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_ASSERTION_ROTATE_EVERY: %w", err)
		}
		cfg.AssertionRotateEvery = d
	}
	if v, ok := lookupEnv("GATEDOCK_ASSERTION_PREPUBLISH"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_ASSERTION_PREPUBLISH: %w", err)
		}
		cfg.AssertionPrepublish = d
	}
	if v, ok := lookupEnv("GATEDOCK_ASSERTION_GRACE"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_ASSERTION_GRACE: %w", err)
		}
		cfg.AssertionGrace = d
	}
	if v, ok := lookupEnv("GATEDOCK_PUBLIC_URL"); ok {
		cfg.PublicURL = v
	}
	if v, ok := lookupEnv("GATEDOCK_CONSOLE_DIR"); ok {
		cfg.ConsoleDir = v
	}
	if v, ok := lookupEnv("GATEDOCK_COOKIE_NAME"); ok {
		cfg.CookieName = v
	}
	if v, ok := lookupEnv("GATEDOCK_DEV"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_DEV: %w", err)
		}
		cfg.Dev = b
		if b {
			cfg.LocalAuth = true
		}
	}
	if v, ok := lookupEnv("GATEDOCK_LOCAL_AUTH"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_LOCAL_AUTH: %w", err)
		}
		cfg.LocalAuth = b
	}
	if v, ok := lookupEnv("GATEDOCK_COOKIE_SECURE"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_COOKIE_SECURE: %w", err)
		}
		cfg.CookieSecure = b
	}
	if v, ok := lookupEnv("GATEDOCK_SESSION_IDLE"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_SESSION_IDLE: %w", err)
		}
		cfg.SessionIdle = d
	}
	if v, ok := lookupEnv("GATEDOCK_SESSION_MAX"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_SESSION_MAX: %w", err)
		}
		cfg.SessionMax = d
	}
	if v, ok := lookupEnv("GATEDOCK_DISCOVERY_POLL"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_DISCOVERY_POLL: %w", err)
		}
		cfg.DiscoveryPoll = d
	}

	if v, ok := lookupEnv("GATEDOCK_OIDC_ENABLED"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_OIDC_ENABLED: %w", err)
		}
		cfg.OIDC.Enabled = b
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_ISSUER"); ok {
		cfg.OIDC.Issuer = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLIENT_ID"); ok {
		cfg.OIDC.ClientID = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_REDIRECT_URL"); ok {
		cfg.OIDC.RedirectURL = v
	}
	if err := applySecret(&cfg.OIDC.ClientSecret, "GATEDOCK_OIDC_CLIENT_SECRET", "GATEDOCK_OIDC_CLIENT_SECRET_FILE"); err != nil {
		return err
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLAIM_USER_ID"); ok {
		cfg.OIDC.Claims.UserID = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLAIM_EMAIL"); ok {
		cfg.OIDC.Claims.Email = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLAIM_NAME"); ok {
		cfg.OIDC.Claims.Name = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLAIM_GROUPS"); ok {
		cfg.OIDC.Claims.Groups = v
	}
	if v, ok := lookupEnv("GATEDOCK_OIDC_CLAIM_AFFILIATION"); ok {
		cfg.OIDC.Claims.Affiliation = v
	}

	if v, ok := lookupEnv("GATEDOCK_SAML_ENABLED"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_SAML_ENABLED: %w", err)
		}
		cfg.SAML.Enabled = b
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_METADATA_URL"); ok {
		cfg.SAML.MetadataURL = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_METADATA_FILE"); ok {
		cfg.SAML.MetadataFile = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ENTITY_ID"); ok {
		cfg.SAML.EntityID = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ACS_URL"); ok {
		cfg.SAML.ACSURL = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_SP_METADATA_URL"); ok {
		cfg.SAML.SPMetadataURL = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_CERT_FILE"); ok {
		cfg.SAML.CertFile = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_KEY_FILE"); ok {
		cfg.SAML.KeyFile = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_SIGN_REQUESTS"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_SAML_SIGN_REQUESTS: %w", err)
		}
		cfg.SAML.SignRequests = b
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ALLOW_IDP_INITIATED"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_SAML_ALLOW_IDP_INITIATED: %w", err)
		}
		cfg.SAML.AllowIDPInitiated = b
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_USER_ID"); ok {
		cfg.SAML.Attributes.UserID = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_USERNAME"); ok {
		cfg.SAML.Attributes.Username = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_EMAIL"); ok {
		cfg.SAML.Attributes.Email = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_DISPLAY_NAME"); ok {
		cfg.SAML.Attributes.DisplayName = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_GROUPS"); ok {
		cfg.SAML.Attributes.Groups = v
	}
	if v, ok := lookupEnv("GATEDOCK_SAML_ATTR_AFFILIATION"); ok {
		cfg.SAML.Attributes.Affiliation = v
	}

	if v, ok := lookupEnv("GATEDOCK_BRANDING_ORG_TITLE"); ok {
		cfg.Branding.OrgTitle = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_SUBTITLE"); ok {
		cfg.Branding.Subtitle = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_LOGO_URL"); ok {
		cfg.Branding.LogoURL = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_LOGO_FILE"); ok {
		cfg.Branding.LogoFile = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_HEADER_BG"); ok {
		cfg.Branding.HeaderBG = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_HEADER_COLOR"); ok {
		cfg.Branding.HeaderColor = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_NAV_BG"); ok {
		cfg.Branding.NavBG = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_FONT_FAMILY"); ok {
		cfg.Branding.FontFamily = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_ACCENT_COLOR"); ok {
		cfg.Branding.AccentColor = v
	}
	if v, ok := lookupEnv("GATEDOCK_BRANDING_CUSTOM_CSS"); ok {
		cfg.Branding.CustomCSS = v
	}

	if v, ok := lookupEnv("GATEDOCK_AUDIT_FILE"); ok {
		cfg.Audit.File = v
	}
	if v, ok := lookupEnv("GATEDOCK_AUDIT_STDOUT"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_AUDIT_STDOUT: %w", err)
		}
		cfg.Audit.Stdout = b
	}
	if v, ok := lookupEnv("GATEDOCK_CONSOLE_ALLOW_ANONYMOUS"); ok {
		b, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("GATEDOCK_CONSOLE_ALLOW_ANONYMOUS: %w", err)
		}
		cfg.Console.AllowAnonymous = b
	}
	if v, ok := lookupEnv("GATEDOCK_AUDIT_RETENTION_DAYS"); ok {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return fmt.Errorf("GATEDOCK_AUDIT_RETENTION_DAYS: %w", err)
		}
		cfg.Audit.RetentionDays = n
	}
	return nil
}

func applySecret(dst *string, envKey, fileKey string) error {
	if v, ok := lookupEnv(fileKey); ok {
		data, err := os.ReadFile(v)
		if err != nil {
			return fmt.Errorf("%s: %w", fileKey, err)
		}
		*dst = strings.TrimSpace(string(data))
		return nil
	}
	if v, ok := lookupEnv(envKey); ok {
		*dst = v
	}
	return nil
}

func lookupEnv(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}
	return v, true
}

func parseBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "t", "true", "yes", "y", "on":
		return true, nil
	case "0", "f", "false", "no", "n", "off":
		return false, nil
	default:
		b, err := strconv.ParseBool(v)
		if err != nil {
			return false, fmt.Errorf("invalid boolean %q", v)
		}
		return b, nil
	}
}

// EffectiveDBURL returns db_url when set, otherwise the SQLite db path.
func (c Config) EffectiveDBURL() string {
	if strings.TrimSpace(c.DBURL) != "" {
		return strings.TrimSpace(c.DBURL)
	}
	return strings.TrimSpace(c.DBPath)
}

// UsesSQLite reports whether the configured database is SQLite (default).
func (c Config) UsesSQLite() bool {
	u := strings.ToLower(c.EffectiveDBURL())
	return u != "" && !strings.HasPrefix(u, "postgres://") && !strings.HasPrefix(u, "postgresql://") && !strings.HasPrefix(u, "mysql://")
}

// Validate checks startup settings and returns hard errors.
// Warnings are returned separately for the caller to log.
func (c Config) Validate() (warnings []string, err error) {
	if c.OIDC.Enabled {
		if strings.TrimSpace(c.OIDC.Issuer) == "" {
			return nil, fmt.Errorf("config: oidc.enabled requires issuer (OIDC issuer URL)")
		}
		if strings.TrimSpace(c.OIDC.ClientID) == "" {
			return nil, fmt.Errorf("config: oidc.enabled requires client_id")
		}
		if strings.TrimSpace(c.OIDC.RedirectURL) == "" {
			return nil, fmt.Errorf("config: oidc.enabled requires redirect_url")
		}
	}
	if c.SAML.Enabled {
		hasMetadata := strings.TrimSpace(c.SAML.MetadataURL) != "" || strings.TrimSpace(c.SAML.MetadataFile) != ""
		if !hasMetadata {
			return nil, fmt.Errorf("config: saml.enabled requires metadata_url or metadata_file")
		}
		if strings.TrimSpace(c.SAML.MetadataURL) != "" && strings.TrimSpace(c.SAML.MetadataFile) != "" {
			warnings = append(warnings, "saml.metadata_url and saml.metadata_file are both set; metadata_file takes precedence")
		}
		if strings.TrimSpace(c.SAML.EntityID) == "" {
			return warnings, fmt.Errorf("config: saml.enabled requires entity_id")
		}
		if strings.TrimSpace(c.SAML.ACSURL) == "" {
			return warnings, fmt.Errorf("config: saml.enabled requires acs_url")
		}
		if strings.TrimSpace(c.SAML.CertFile) == "" {
			return warnings, fmt.Errorf("config: saml.enabled requires cert_file (or GATEDOCK_SAML_CERT_FILE)")
		}
		if strings.TrimSpace(c.SAML.KeyFile) == "" {
			return warnings, fmt.Errorf("config: saml.enabled requires key_file (or GATEDOCK_SAML_KEY_FILE)")
		}
		for _, path := range []struct {
			label string
			value string
		}{
			{"saml.cert_file", c.SAML.CertFile},
			{"saml.key_file", c.SAML.KeyFile},
			{"saml.metadata_file", c.SAML.MetadataFile},
		} {
			if strings.TrimSpace(path.value) == "" {
				continue
			}
			cleaned := filepath.Clean(path.value)
			st, err := os.Stat(cleaned)
			if err != nil {
				return warnings, fmt.Errorf("config: %s: %w", path.label, err)
			}
			if st.IsDir() {
				return warnings, fmt.Errorf("config: %s must be a file, not a directory", path.label)
			}
		}
	}
	if !c.LocalAuth && !c.OIDC.Enabled && !c.SAML.Enabled {
		return nil, fmt.Errorf("config: at least one authentication method must be enabled (local_auth, oidc, or saml)")
	}
	if strings.HasPrefix(strings.ToLower(c.PublicURL), "https://") && !c.CookieSecure {
		warnings = append(warnings, "public_url uses https but cookie_secure is false; browsers may reject the session cookie")
	}
	if c.ListenAddr == "" {
		return warnings, fmt.Errorf("config: listen address is required")
	}
	if strings.TrimSpace(c.EffectiveDBURL()) == "" {
		return warnings, fmt.Errorf("config: db path or db_url is required")
	}
	if keyFile := strings.TrimSpace(c.AssertionKeyFile); keyFile != "" {
		cleaned := filepath.Clean(keyFile)
		st, err := os.Stat(cleaned)
		if err != nil {
			return warnings, fmt.Errorf("config: assertion_key_file: %w", err)
		}
		if st.IsDir() {
			return warnings, fmt.Errorf("config: assertion_key_file must be a file, not a directory")
		}
	}
	if kekFile := strings.TrimSpace(c.KeyEncryptionKeyFile); kekFile != "" {
		cleaned := filepath.Clean(kekFile)
		st, err := os.Stat(cleaned)
		if err != nil {
			return warnings, fmt.Errorf("config: key_encryption_key_file: %w", err)
		}
		if st.IsDir() {
			return warnings, fmt.Errorf("config: key_encryption_key_file must be a file, not a directory")
		}
	}
	if c.AssertionRotateEvery < 0 {
		return warnings, fmt.Errorf("config: assertion_rotate_every must be >= 0")
	}
	if c.AssertionPrepublish < 0 {
		return warnings, fmt.Errorf("config: assertion_prepublish must be >= 0")
	}
	if c.AssertionGrace < 0 {
		return warnings, fmt.Errorf("config: assertion_grace must be >= 0")
	}
	rotateEvery := c.AssertionRotateEvery
	if rotateEvery == 0 {
		rotateEvery = 90 * 24 * time.Hour
	}
	prepublish := c.AssertionPrepublish
	if prepublish == 0 {
		prepublish = 24 * time.Hour
	}
	if prepublish >= rotateEvery {
		return warnings, fmt.Errorf("config: assertion_prepublish must be shorter than assertion_rotate_every")
	}

	logoFile := strings.TrimSpace(c.Branding.LogoFile)
	logoURL := strings.TrimSpace(c.Branding.LogoURL)
	if logoFile != "" && logoURL != "" {
		warnings = append(warnings, "branding.logo_file and branding.logo_url are both set; logo_file takes precedence")
	}
	if logoFile != "" {
		cleaned := filepath.Clean(logoFile)
		if cleaned == "." || cleaned == "/" || strings.Contains(cleaned, "..") {
			return warnings, fmt.Errorf("config: branding.logo_file is invalid")
		}
		st, err := os.Stat(cleaned)
		if err != nil {
			return warnings, fmt.Errorf("config: branding.logo_file: %w", err)
		}
		if st.IsDir() {
			return warnings, fmt.Errorf("config: branding.logo_file must be a file, not a directory")
		}
	}

	if c.Audit.RetentionDays < 0 {
		return warnings, fmt.Errorf("config: audit.retention_days must be >= 0")
	}
	auditFile := strings.TrimSpace(c.Audit.File)
	if auditFile != "" {
		cleaned := filepath.Clean(auditFile)
		if cleaned == "." || cleaned == "/" {
			return warnings, fmt.Errorf("config: audit.file is invalid")
		}
		if st, err := os.Stat(cleaned); err == nil && st.IsDir() {
			return warnings, fmt.Errorf("config: audit.file must be a file path, not a directory")
		}
		dir := filepath.Dir(cleaned)
		if st, err := os.Stat(dir); err != nil {
			return warnings, fmt.Errorf("config: audit.file directory: %w", err)
		} else if !st.IsDir() {
			return warnings, fmt.Errorf("config: audit.file parent path is not a directory")
		}
	}
	return warnings, nil
}
