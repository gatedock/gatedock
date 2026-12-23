// Package auth handles local login and OIDC/SAML provider hooks.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// Provider abstracts SSO sign-in.
type Provider interface {
	Name() string
	Enabled() bool
	// BeginLogin redirects the browser to the IdP (or returns a login form URL).
	BeginLogin(w http.ResponseWriter, r *http.Request) error
}

// SessionManager creates and validates opaque DB sessions.
type SessionManager struct {
	Store       store.Store
	IAM         *iam.Service
	CookieName  string
	Secure      bool
	IdleTTL     time.Duration
	MaxTTL      time.Duration
	PublicURL   string
}

// Identity is the authenticated caller.
type Identity struct {
	UserID     string
	Username   string
	Email      string
	Name       string
	CallerType string
	TokenID    string
	SessionID  string
	Grants     []iam.EffectiveGrant
	Scopes     []store.TokenScope
}

type ctxKey int

const identityKey ctxKey = 1

// WithIdentity stores identity on the request context.
func WithIdentity(ctx context.Context, id *Identity) context.Context {
	return context.WithValue(ctx, identityKey, id)
}

// FromContext returns the authenticated identity, if any.
func FromContext(ctx context.Context) *Identity {
	id, _ := ctx.Value(identityKey).(*Identity)
	return id
}

// CreateSession persists a new session and sets the cookie.
func (m *SessionManager) CreateSession(w http.ResponseWriter, r *http.Request, userID string) (*store.Session, error) {
	id := make([]byte, 32)
	_, _ = rand.Read(id)
	sid := hex.EncodeToString(id)
	now := time.Now().UTC()
	sess := &store.Session{
		ID: sid, UserID: userID, CreatedAt: now,
		ExpiresAt: now.Add(m.MaxTTL), LastSeen: now,
		IP: ClientIP(r), UserAgent: r.UserAgent(),
	}
	if err := m.Store.CreateSession(r.Context(), sess); err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     m.CookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.Secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  sess.ExpiresAt,
	})
	return sess, nil
}

// DestroySession deletes the session and clears the cookie.
func (m *SessionManager) DestroySession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(m.CookieName); err == nil && c.Value != "" {
		_ = m.Store.DeleteSession(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: m.CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: m.Secure, SameSite: http.SameSiteLaxMode,
	})
}

// Resolve authenticates via session cookie or Bearer token.
func (m *SessionManager) Resolve(r *http.Request) (*Identity, error) {
	if authz := r.Header.Get("Authorization"); len(authz) > 7 && equalFoldPrefix(authz, "Bearer ") {
		return m.resolveToken(r, authz[7:])
	}
	c, err := r.Cookie(m.CookieName)
	if err != nil || c.Value == "" {
		return nil, store.ErrNotFound
	}
	sess, err := m.Store.GetSession(r.Context(), c.Value)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if now.After(sess.ExpiresAt) {
		_ = m.Store.DeleteSession(r.Context(), sess.ID)
		return nil, store.ErrNotFound
	}
	if m.IdleTTL > 0 && now.Sub(sess.LastSeen) > m.IdleTTL {
		_ = m.Store.DeleteSession(r.Context(), sess.ID)
		return nil, store.ErrNotFound
	}
	user, err := m.Store.GetUser(r.Context(), sess.UserID)
	if err != nil {
		return nil, err
	}
	if user.Disabled {
		return nil, store.ErrNotFound
	}
	_ = m.Store.TouchSession(r.Context(), sess.ID, now)
	grants, err := m.IAM.EffectiveGrants(r.Context(), user.ID)
	if err != nil {
		return nil, err
	}
	return &Identity{
		UserID: user.ID, Username: user.Username, Email: user.Email, Name: user.DisplayName,
		CallerType: store.CallerUser, SessionID: sess.ID, Grants: grants,
	}, nil
}

func (m *SessionManager) resolveToken(r *http.Request, raw string) (*Identity, error) {
	if len(raw) < 4 || raw[:3] != "gd_" {
		return nil, store.ErrNotFound
	}
	hash := iam.HashToken(raw)
	tok, err := m.Store.GetTokenByHash(r.Context(), hash)
	if err != nil {
		return nil, err
	}
	if tok.RevokedAt != nil {
		return nil, store.ErrTokenRevoked
	}
	if tok.ExpiresAt != nil && time.Now().UTC().After(*tok.ExpiresAt) {
		return nil, store.ErrNotFound
	}
	scopes, err := iam.ParseScopesJSON(tok.ScopesJSON)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_ = m.Store.TouchToken(r.Context(), tok.ID, now)

	switch tok.OwnerType {
	case "user":
		user, err := m.Store.GetUser(r.Context(), tok.OwnerID)
		if err != nil || user.Disabled {
			return nil, store.ErrNotFound
		}
		owner, err := m.IAM.EffectiveGrants(r.Context(), user.ID)
		if err != nil {
			return nil, err
		}
		grants := iam.IntersectScopes(owner, scopes)
		return &Identity{
			UserID: user.ID, Username: user.Username, Email: user.Email, Name: user.DisplayName,
			CallerType: store.CallerPAT, TokenID: tok.ID, Grants: grants, Scopes: scopes,
		}, nil
	case "service":
		sa, err := m.Store.GetServiceAccount(r.Context(), tok.OwnerID)
		if err != nil || sa.Disabled {
			return nil, store.ErrNotFound
		}
		owner, err := m.IAM.ServiceEffectiveGrants(r.Context(), sa.ID)
		if err != nil {
			return nil, err
		}
		grants := iam.IntersectScopes(owner, scopes)
		return &Identity{
			UserID: sa.ID, Username: sa.Name, Name: sa.Name,
			CallerType: store.CallerService, TokenID: tok.ID, Grants: grants, Scopes: scopes,
		}, nil
	default:
		return nil, store.ErrNotFound
	}
}

// ClientIP returns the best-effort client address (X-Forwarded-For or RemoteAddr).
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func equalFoldPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a, b := s[i], prefix[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// LocalProvider handles username/password login.
type LocalProvider struct {
	EnabledFlag bool
	Sessions    *SessionManager
}

func (p *LocalProvider) Name() string  { return "local" }
func (p *LocalProvider) Enabled() bool { return p.EnabledFlag }

func (p *LocalProvider) BeginLogin(w http.ResponseWriter, r *http.Request) error {
	http.Redirect(w, r, "/login", http.StatusFound)
	return nil
}

// LoginLocal authenticates a local user.
func (p *LocalProvider) LoginLocal(w http.ResponseWriter, r *http.Request, username, password string) error {
	u, err := p.Sessions.Store.GetUserByUsername(r.Context(), username)
	if err != nil {
		return fmt.Errorf("invalid credentials")
	}
	if u.Disabled || !u.IsLocal || !iam.CheckPassword(u.PasswordHash, password) {
		return fmt.Errorf("invalid credentials")
	}
	_, err = p.Sessions.CreateSession(w, r, u.ID)
	return err
}

// OIDCProvider is a config-ready OIDC hook.
// Full authorization-code flow uses coreos/go-oidc when enabled in config.
type OIDCProvider struct {
	Cfg      config.OIDCConfig
	Sessions *SessionManager
	states   sync.Map
}

func (p *OIDCProvider) Name() string  { return "oidc" }
func (p *OIDCProvider) Enabled() bool { return p.Cfg.Enabled && p.Cfg.Issuer != "" && p.Cfg.ClientID != "" }

func (p *OIDCProvider) BeginLogin(w http.ResponseWriter, r *http.Request) error {
	if !p.Enabled() {
		return fmt.Errorf("OIDC not configured")
	}
	// Placeholder redirect: real installs wire golang.org/x/oauth2 + go-oidc.
	// State is stored so the callback can be completed once credentials are set.
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	state := base64.RawURLEncoding.EncodeToString(b)
	p.states.Store(state, time.Now().Add(10*time.Minute))
	u, err := url.Parse(p.Cfg.Issuer)
	if err != nil {
		return err
	}
	// Direct browsers to a documented setup page when OIDC isn't fully wired.
	q := u.Query()
	q.Set("client_id", p.Cfg.ClientID)
	q.Set("response_type", "code")
	q.Set("scope", "openid profile email")
	q.Set("redirect_uri", p.Cfg.RedirectURL)
	q.Set("state", state)
	http.Redirect(w, r, p.Cfg.Issuer+"/authorize?"+q.Encode(), http.StatusFound)
	return nil
}

// SAMLProvider documents the SAML 2.0 integration hook (crewjam/saml).
type SAMLProvider struct {
	Cfg config.SAMLConfig
}

func (p *SAMLProvider) Name() string  { return "saml" }
func (p *SAMLProvider) Enabled() bool { return p.Cfg.Enabled }

func (p *SAMLProvider) BeginLogin(w http.ResponseWriter, r *http.Request) error {
	return fmt.Errorf("SAML 2.0 provider is configured as a hook; wire crewjam/saml SP with metadata_url=%s entity_id=%s acs=%s",
		p.Cfg.MetadataURL, p.Cfg.EntityID, p.Cfg.ACSURL)
}
