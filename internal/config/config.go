// Package config loads GateDock startup configuration.
package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is startup-only configuration.
type Config struct {
	ListenAddr      string        `yaml:"listen"`
	DBPath          string        `yaml:"db"`
	PublicURL       string        `yaml:"public_url"`
	ConsoleDir      string        `yaml:"console_dir"`
	Dev             bool          `yaml:"dev"`
	SessionIdle     time.Duration `yaml:"session_idle"`
	SessionMax      time.Duration `yaml:"session_max"`
	DiscoveryPoll   time.Duration `yaml:"discovery_poll"`
	CookieSecure    bool          `yaml:"cookie_secure"`
	CookieName      string        `yaml:"cookie_name"`
	LocalAuth       bool          `yaml:"local_auth"`
	OIDC            OIDCConfig    `yaml:"oidc"`
	SAML            SAMLConfig    `yaml:"saml"`
	Branding        Branding      `yaml:"branding"`
}

// OIDCConfig wires an OpenID Connect provider.
type OIDCConfig struct {
	Enabled      bool   `yaml:"enabled"`
	Issuer       string `yaml:"issuer"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

// SAMLConfig is a hook for SAML 2.0 (crewjam/saml integration point).
// Full SP wiring is deferred; the interface is ready for config.
type SAMLConfig struct {
	Enabled     bool   `yaml:"enabled"`
	MetadataURL string `yaml:"metadata_url"`
	EntityID    string `yaml:"entity_id"`
	ACSURL      string `yaml:"acs_url"`
}

// Branding overrides defaults from config file.
// Outer Console chrome only — the Docked App content pane stays light.
type Branding struct {
	OrgTitle    string `yaml:"org_title"`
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
		ListenAddr:    ":8080",
		DBPath:        "gatedock.db",
		PublicURL:     "http://localhost:8080",
		SessionIdle:   12 * time.Hour,
		SessionMax:    7 * 24 * time.Hour,
		DiscoveryPoll: 5 * time.Minute,
		CookieName:    "gatedock_session",
		LocalAuth:     true,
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

// ParseFlags merges CLI flags over defaults / file.
func ParseFlags(args []string) (Config, error) {
	cfg := Defaults()
	fs := flag.NewFlagSet("gatedock", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to YAML config")
	listen := fs.String("listen", "", "listen address")
	db := fs.String("db", "", "SQLite database path")
	publicURL := fs.String("public-url", "", "public base URL")
	consoleDir := fs.String("console-dir", "", "override embedded Console with a static directory")
	dev := fs.Bool("dev", false, "development mode (seed admin/admin, local auth)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if *configPath != "" {
		loaded, err := LoadFromFile(*configPath)
		if err != nil {
			return cfg, fmt.Errorf("config: %w", err)
		}
		cfg = loaded
	}
	if *listen != "" {
		cfg.ListenAddr = *listen
	}
	if *db != "" {
		cfg.DBPath = *db
	}
	if *publicURL != "" {
		cfg.PublicURL = *publicURL
	}
	if *consoleDir != "" {
		cfg.ConsoleDir = *consoleDir
	}
	if *dev {
		cfg.Dev = true
		cfg.LocalAuth = true
	}
	return cfg, nil
}
