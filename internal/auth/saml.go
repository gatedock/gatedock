package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
	"github.com/gatedock/gatedock/internal/config"
)

// LoginAuditor records control-plane auth events (login / login.failed).
// Implemented by *audit.Logger; kept as an interface to avoid an auth→audit import cycle.
type LoginAuditor interface {
	Auth(ctx context.Context, actorUserID, actorUsername, action, method, clientIP string, detail any)
}

// SAMLProvider is a SAML 2.0 Service Provider using crewjam/saml.
type SAMLProvider struct {
	Cfg         config.SAMLConfig
	PublicURL   string
	Sessions    *SessionManager
	Provisioner *Provisioner
	Audit       LoginAuditor
	StateKey    []byte

	mu   sync.Mutex
	mw   *samlsp.Middleware
	init bool
}

func (p *SAMLProvider) Name() string { return "saml" }

func (p *SAMLProvider) Enabled() bool { return p.Cfg.Enabled }

// Init loads IdP metadata and SP key material. Safe to call more than once.
func (p *SAMLProvider) Init(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.init && p.mw != nil {
		return nil
	}
	if !p.Cfg.Enabled {
		return fmt.Errorf("SAML is not enabled")
	}
	if p.Sessions == nil || p.Provisioner == nil {
		return fmt.Errorf("SAML provider missing Sessions or Provisioner")
	}

	keyPair, err := loadSPKeyPair(p.Cfg.CertFile, p.Cfg.KeyFile)
	if err != nil {
		return err
	}
	signer, ok := keyPair.PrivateKey.(crypto.Signer)
	if !ok {
		return fmt.Errorf("SAML key_file must contain a private key usable for signing")
	}
	idpMetadata, err := loadIDPMetadata(ctx, p.Cfg)
	if err != nil {
		return err
	}

	rootURL, err := url.Parse(strings.TrimRight(p.PublicURL, "/"))
	if err != nil || rootURL.Scheme == "" || rootURL.Host == "" {
		return fmt.Errorf("SAML requires a valid public_url; got %q", p.PublicURL)
	}
	acsURL, err := url.Parse(p.Cfg.ACSURL)
	if err != nil || acsURL.Scheme == "" || acsURL.Host == "" {
		return fmt.Errorf("saml.acs_url is invalid: %q", p.Cfg.ACSURL)
	}
	metaURLStr := p.Cfg.SPMetadataURL
	if metaURLStr == "" {
		metaURLStr = rootURL.String() + "/auth/saml/metadata"
	}
	metadataURL, err := url.Parse(metaURLStr)
	if err != nil || metadataURL.Scheme == "" || metadataURL.Host == "" {
		return fmt.Errorf("saml.sp_metadata_url is invalid: %q", metaURLStr)
	}

	opts := samlsp.Options{
		EntityID:           p.Cfg.EntityID,
		URL:                *rootURL,
		Key:                signer,
		Certificate:        keyPair.Leaf,
		IDPMetadata:        idpMetadata,
		SignRequest:        p.Cfg.SignRequests,
		AllowIDPInitiated:  p.Cfg.AllowIDPInitiated,
		DefaultRedirectURI: "/",
	}
	if rsaKey, ok := keyPair.PrivateKey.(*rsa.PrivateKey); ok {
		opts.Key = rsaKey
	}

	mw, err := samlsp.New(opts)
	if err != nil {
		return fmt.Errorf("SAML middleware: %w", err)
	}
	mw.ServiceProvider.AcsURL = *acsURL
	mw.ServiceProvider.MetadataURL = *metadataURL
	mw.ServiceProvider.EntityID = p.Cfg.EntityID
	if len(p.StateKey) == 0 {
		key, err := randomStateKey()
		if err != nil {
			return fmt.Errorf("SAML login state key: %w", err)
		}
		p.StateKey = key
	}
	mw.RequestTracker = dbSAMLRequestTracker{Store: p.Sessions.Store, Key: p.StateKey}
	mw.Session = &gateDockSAMLSession{
		Sessions:     p.Sessions,
		Provisioner:  p.Provisioner,
		Attributes:   p.Cfg.Attributes,
		GroupMapping: p.Cfg.GroupMapping,
		Audit:        p.Audit,
		StateKey:     p.StateKey,
	}
	mw.OnError = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("SAML error: %v", err)
		if p.Audit != nil {
			detail := map[string]string{
				"method": "saml",
			}
			if reason := DenyReasonOf(err); reason != "" {
				detail["deny_reason"] = reason
			} else {
				detail["deny_reason"] = "saml_failed"
			}
			p.Audit.Auth(r.Context(), "", "", "login.failed", r.Method, ClientIP(r), detail)
		}
		http.Error(w, "SAML authentication failed", http.StatusForbidden)
	}

	p.mw = mw
	p.init = true
	return nil
}

// Middleware returns the initialized crewjam/saml middleware, or nil.
func (p *SAMLProvider) Middleware() *samlsp.Middleware {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mw
}

// BeginLogin starts SP-initiated SSO.
func (p *SAMLProvider) BeginLogin(w http.ResponseWriter, r *http.Request) error {
	if !p.Enabled() {
		return fmt.Errorf("SAML not configured")
	}
	mw := p.Middleware()
	if mw == nil {
		return fmt.Errorf("SAML provider not initialized")
	}
	mw.HandleStartAuthFlow(w, r)
	return nil
}

// ServeMetadata serves SP metadata XML.
func (p *SAMLProvider) ServeMetadata(w http.ResponseWriter, r *http.Request) {
	mw := p.Middleware()
	if mw == nil {
		http.Error(w, "SAML not initialized", http.StatusServiceUnavailable)
		return
	}
	mw.ServeMetadata(w, r)
}

// ServeACS handles the Assertion Consumer Service (HTTP-POST binding).
func (p *SAMLProvider) ServeACS(w http.ResponseWriter, r *http.Request) {
	mw := p.Middleware()
	if mw == nil {
		http.Error(w, "SAML not initialized", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mw.ServeACS(w, r)
}

// gateDockSAMLSession creates opaque GateDock DB sessions from verified assertions.
type gateDockSAMLSession struct {
	Sessions     *SessionManager
	Provisioner  *Provisioner
	Attributes   config.SAMLAttributeMapping
	GroupMapping map[string]string
	Audit        LoginAuditor
	StateKey     []byte
}

func (s *gateDockSAMLSession) CreateSession(w http.ResponseWriter, r *http.Request, assertion *saml.Assertion) error {
	claims, err := ClaimsFromAssertion(assertion, s.Attributes, s.GroupMapping)
	if err != nil {
		return err
	}
	user, err := s.Provisioner.UpsertFromSSO(r.Context(), claims)
	if err != nil {
		return err
	}
	if user.Disabled {
		return fmt.Errorf("user disabled")
	}
	if _, err = s.Sessions.CreateSession(w, r, user.ID); err != nil {
		return err
	}
	if s.Audit != nil {
		s.Audit.Auth(r.Context(), user.ID, user.Username, "login", r.Method, ClientIP(r), map[string]string{"method": "saml", "return": samlLoginReturn(r, s.StateKey)})
	}
	return nil
}

func (s *gateDockSAMLSession) DeleteSession(w http.ResponseWriter, r *http.Request) error {
	s.Sessions.DestroySession(w, r)
	return nil
}

func (s *gateDockSAMLSession) GetSession(r *http.Request) (samlsp.Session, error) {
	// GateDock authenticates via its own opaque session cookie, not samlsp JWTs.
	return nil, samlsp.ErrNoSession
}

func loadSPKeyPair(certFile, keyFile string) (tls.Certificate, error) {
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("saml.cert_file: %w", err)
	}
	keyPEM, err := os.ReadFile(keyFile)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("saml.key_file: %w", err)
	}
	keyPair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("SAML cert/key: %w", err)
	}
	if keyPair.Leaf == nil {
		block, _ := pem.Decode(certPEM)
		if block == nil {
			return tls.Certificate{}, fmt.Errorf("SAML cert_file: no PEM certificate found")
		}
		leaf, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return tls.Certificate{}, fmt.Errorf("SAML cert_file: %w", err)
		}
		keyPair.Leaf = leaf
	}
	return keyPair, nil
}

func loadIDPMetadata(ctx context.Context, cfg config.SAMLConfig) (*saml.EntityDescriptor, error) {
	if path := strings.TrimSpace(cfg.MetadataFile); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("saml.metadata_file: %w", err)
		}
		md, err := samlsp.ParseMetadata(data)
		if err != nil {
			return nil, fmt.Errorf("saml.metadata_file: %w", err)
		}
		return md, nil
	}
	rawURL := strings.TrimSpace(cfg.MetadataURL)
	if rawURL == "" {
		return nil, fmt.Errorf("saml metadata_url or metadata_file is required")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("saml.metadata_url: %w", err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	md, err := samlsp.FetchMetadata(ctx, client, *u)
	if err != nil {
		return nil, fmt.Errorf("saml.metadata_url: %w", err)
	}
	return md, nil
}
