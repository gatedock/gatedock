// Package auth handles local login and OIDC/SAML provider hooks.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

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
	Store      store.Store
	IAM        *iam.Service
	Cache      *AuthCache
	CookieName string
	Secure     bool
	IdleTTL    time.Duration
	MaxTTL     time.Duration
	PublicURL  string
}

// Identity is the authenticated caller.
type Identity struct {
	UserID        string
	Username      string
	Email         string
	Name          string
	PrincipalType string
	CallerType    string
	TokenID       string
	SessionID     string
	Grants        []iam.EffectiveGrant
	Scopes        []store.TokenScope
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

func isDBOutage(err error) bool {
	if err == nil || errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrTokenRevoked) {
		return false
	}
	return true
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
		m.Cache.dropSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: m.CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: m.Secure, SameSite: http.SameSiteLaxMode,
	})
}

// InvalidateUser drops cached sessions and tokens after disable/revoke.
func (m *SessionManager) InvalidateUser(userID string) {
	m.Cache.dropUserSessions(userID)
	m.Cache.dropPrincipalTokens(userID)
}

// InvalidateToken drops a cached token after revoke.
func (m *SessionManager) InvalidateToken(tokenID string) {
	m.Cache.dropTokenID(tokenID)
}

func (m *SessionManager) snapshot() *iam.PolicySnapshot {
	if m.IAM != nil && m.IAM.Engine != nil {
		return m.IAM.Engine.Snapshot()
	}
	return nil
}

func (m *SessionManager) grantsFor(principalID string) []iam.EffectiveGrant {
	if snap := m.snapshot(); snap != nil {
		return snap.EffectiveGrants(principalID)
	}
	return nil
}

func (m *SessionManager) principalDisabled(principalID string) bool {
	if snap := m.snapshot(); snap != nil {
		p, ok := snap.Principals[principalID]
		if !ok {
			return false
		}
		return !p.Enabled
	}
	return false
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
	return m.resolveSession(r, c.Value)
}

func (m *SessionManager) resolveSession(r *http.Request, sid string) (*Identity, error) {
	now := time.Now().UTC()
	sess, err := m.Store.GetSession(r.Context(), sid)
	if err != nil {
		if isDBOutage(err) {
			if cached, ok := m.Cache.getSession(sid); ok {
				return m.identityFromSession(cached.sess, cached.user, now)
			}
		}
		return nil, err
	}
	if now.After(sess.ExpiresAt) {
		_ = m.Store.DeleteSession(r.Context(), sess.ID)
		m.Cache.dropSession(sess.ID)
		return nil, store.ErrNotFound
	}
	if m.IdleTTL > 0 && now.Sub(sess.LastSeen) > m.IdleTTL {
		_ = m.Store.DeleteSession(r.Context(), sess.ID)
		m.Cache.dropSession(sess.ID)
		return nil, store.ErrNotFound
	}
	user, err := m.Store.GetUser(r.Context(), sess.UserID)
	if err != nil {
		if isDBOutage(err) {
			if cached, ok := m.Cache.getSession(sid); ok {
				return m.identityFromSession(cached.sess, cached.user, now)
			}
		}
		return nil, err
	}
	if !user.Enabled || m.principalDisabled(user.ID) {
		m.Cache.dropSession(sess.ID)
		return nil, store.ErrNotFound
	}
	if m.Cache.shouldTouch("sess:"+sess.ID, 30*time.Second) {
		_ = m.Store.TouchSession(r.Context(), sess.ID, now)
	}
	m.Cache.putSession(*sess, *user)
	return m.identityFromSession(*sess, *user, now)
}

func (m *SessionManager) identityFromSession(sess store.Session, user store.User, now time.Time) (*Identity, error) {
	if now.After(sess.ExpiresAt) {
		return nil, store.ErrNotFound
	}
	if !user.Enabled || m.principalDisabled(user.ID) {
		return nil, store.ErrNotFound
	}
	return &Identity{
		UserID: user.ID, Username: user.Username, Email: user.Email, Name: user.DisplayName,
		PrincipalType: store.PrincipalUser, CallerType: store.CallerUser, SessionID: sess.ID,
		Grants: m.grantsFor(user.ID),
	}, nil
}

func (m *SessionManager) resolveToken(r *http.Request, raw string) (*Identity, error) {
	if len(raw) < 4 || raw[:3] != "gd_" {
		return nil, store.ErrNotFound
	}
	hash := iam.HashToken(raw)
	tok, err := m.Store.GetTokenByHash(r.Context(), hash)
	if err != nil {
		if isDBOutage(err) {
			if cached, ok := m.Cache.getToken(hash); ok {
				return m.identityFromToken(cached.tok)
			}
		}
		return nil, err
	}
	if tok.RevokedAt != nil {
		m.Cache.dropTokenHash(hash)
		return nil, store.ErrTokenRevoked
	}
	if tok.ExpiresAt != nil && time.Now().UTC().After(*tok.ExpiresAt) {
		return nil, store.ErrNotFound
	}
	if m.principalDisabled(tok.PrincipalID) {
		return nil, store.ErrNotFound
	}
	if m.Cache.shouldTouch("tok:"+tok.ID, 30*time.Second) {
		go func(id string) {
			_ = m.Store.TouchToken(context.Background(), id, time.Now().UTC())
		}(tok.ID)
	}
	m.Cache.putToken(hash, *tok)
	return m.identityFromToken(*tok)
}

func (m *SessionManager) identityFromToken(tok store.APIToken) (*Identity, error) {
	ownerType := iam.NormalizeOwnerType(tok.OwnerType)
	principalID := tok.PrincipalID
	if principalID == "" {
		principalID = tok.OwnerID
	}
	if m.principalDisabled(principalID) {
		return nil, store.ErrNotFound
	}
	owner := m.grantsFor(principalID)
	var scopes []store.TokenScope
	grants := owner
	if ownerType != store.PrincipalService && ownerType != store.PrincipalApp {
		parsed, err := iam.ParseScopesJSON(tok.ScopesJSON)
		if err != nil {
			return nil, err
		}
		scopes = parsed
		grants = iam.IntersectScopes(owner, scopes)
	}
	id := &Identity{
		UserID: principalID, TokenID: tok.ID, Grants: grants, Scopes: scopes,
		PrincipalType: ownerType,
	}
	switch ownerType {
	case store.PrincipalUser:
		id.CallerType = store.CallerPAT
		if snap := m.snapshot(); snap != nil {
			if p, ok := snap.Principals[principalID]; ok {
				id.Username = p.Slug
				id.Email = p.Email
				id.Name = p.DisplayName
			}
		}
	case store.PrincipalService:
		id.CallerType = store.CallerService
		if snap := m.snapshot(); snap != nil {
			if p, ok := snap.Principals[principalID]; ok {
				id.Username = p.Slug
				id.Name = p.DisplayName
			}
		}
	case store.PrincipalApp:
		id.CallerType = store.CallerApp
		if snap := m.snapshot(); snap != nil {
			if p, ok := snap.Principals[principalID]; ok {
				id.Username = p.Slug
				id.Name = p.DisplayName
			}
		}
	default:
		return nil, store.ErrNotFound
	}
	return id, nil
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
	if !p.Enabled() {
		return fmt.Errorf("local authentication is disabled")
	}
	u, err := p.Sessions.Store.GetUserByUsername(r.Context(), username)
	if err != nil {
		return fmt.Errorf("invalid credentials")
	}
	if !u.Enabled || !u.IsLocal || !iam.CheckPassword(u.PasswordHash, password) {
		return fmt.Errorf("invalid credentials")
	}
	_, err = p.Sessions.CreateSession(w, r, u.ID)
	return err
}
