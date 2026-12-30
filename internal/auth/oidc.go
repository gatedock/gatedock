package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gatedock/gatedock/internal/config"
	"golang.org/x/oauth2"
)

// OIDCProvider implements OpenID Connect authorization-code login with PKCE.
type OIDCProvider struct {
	Cfg         config.OIDCConfig
	Sessions    *SessionManager
	Provisioner *Provisioner
	Audit       LoginAuditor
	StateKey    []byte

	mu       sync.Mutex
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	oauth2   oauth2.Config
	init     bool
}

type oidcPending struct {
	Verifier string
	Nonce    string
	Return   string
	Expires  time.Time
}

func (p *OIDCProvider) Name() string { return "oidc" }

func (p *OIDCProvider) Enabled() bool {
	return p.Cfg.Enabled && strings.TrimSpace(p.Cfg.Issuer) != "" && strings.TrimSpace(p.Cfg.ClientID) != ""
}

// Init discovers the OP and builds the OAuth2 config. Safe to call more than once.
func (p *OIDCProvider) Init(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.init && p.provider != nil {
		return nil
	}
	if !p.Cfg.Enabled {
		return fmt.Errorf("OIDC is not enabled")
	}
	if p.Sessions == nil || p.Provisioner == nil {
		return fmt.Errorf("OIDC provider missing Sessions or Provisioner")
	}
	issuer := strings.TrimRight(strings.TrimSpace(p.Cfg.Issuer), "/")
	if issuer == "" {
		return fmt.Errorf("oidc.issuer is required")
	}
	if strings.TrimSpace(p.Cfg.ClientID) == "" {
		return fmt.Errorf("oidc.client_id is required")
	}
	if strings.TrimSpace(p.Cfg.RedirectURL) == "" {
		return fmt.Errorf("oidc.redirect_url is required")
	}

	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return fmt.Errorf("OIDC discovery (%s): %w", issuer, err)
	}
	p.provider = provider
	p.verifier = provider.Verifier(&oidc.Config{ClientID: p.Cfg.ClientID})
	p.oauth2 = oauth2.Config{
		ClientID:     p.Cfg.ClientID,
		ClientSecret: p.Cfg.ClientSecret,
		RedirectURL:  p.Cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
	p.init = true
	return nil
}

// BeginLogin starts the authorization-code flow with PKCE, state, and nonce.
func (p *OIDCProvider) BeginLogin(w http.ResponseWriter, r *http.Request) error {
	if !p.Enabled() {
		return fmt.Errorf("OIDC not configured")
	}
	p.mu.Lock()
	ready := p.init && p.provider != nil
	oauthCfg := p.oauth2
	p.mu.Unlock()
	if !ready {
		return fmt.Errorf("OIDC provider not initialized")
	}

	id, err := randomURLString(24)
	if err != nil {
		return err
	}
	nonce, err := randomURLString(24)
	if err != nil {
		return err
	}
	verifier := oauth2.GenerateVerifier()
	if p.Sessions == nil || p.Sessions.Store == nil {
		return fmt.Errorf("OIDC provider missing Sessions")
	}
	ret := oidcReturnPath(r)
	state, err := SignReturnState(p.stateKey(), id, ret)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(oidcPending{
		Verifier: verifier,
		Nonce:    nonce,
		Return:   ret,
		Expires:  time.Now().Add(10 * time.Minute),
	})
	if err != nil {
		return err
	}
	if err := p.Sessions.Store.PutLoginState(r.Context(), id, "oidc", string(payload), time.Now().Add(10*time.Minute)); err != nil {
		return err
	}

	authURL := oauthCfg.AuthCodeURL(state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(verifier),
	)
	http.Redirect(w, r, authURL, http.StatusFound)
	return nil
}

// HandleCallback completes the OIDC authorization-code exchange.
func (p *OIDCProvider) HandleCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !p.Enabled() {
		http.Error(w, "OIDC is not enabled", http.StatusNotFound)
		return
	}
	p.mu.Lock()
	ready := p.init && p.provider != nil && p.verifier != nil
	oauthCfg := p.oauth2
	verifier := p.verifier
	provider := p.provider
	p.mu.Unlock()
	if !ready {
		http.Error(w, "OIDC not initialized", http.StatusServiceUnavailable)
		return
	}

	ip := ClientIP(r)
	fail := func(status int, publicMsg, denyReason string, detail map[string]string) {
		if detail == nil {
			detail = map[string]string{}
		}
		detail["method"] = "oidc"
		if denyReason != "" {
			detail["deny_reason"] = denyReason
		}
		if p.Audit != nil {
			p.Audit.Auth(r.Context(), "", "", "login.failed", r.Method, ip, detail)
		}
		http.Error(w, publicMsg, status)
	}

	if errParam := r.URL.Query().Get("error"); errParam != "" {
		fail(http.StatusForbidden, "OIDC authentication failed", errParam, map[string]string{
			"error": errParam,
		})
		return
	}

	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if state == "" || code == "" {
		fail(http.StatusBadRequest, "OIDC callback missing state or code", "invalid_callback", nil)
		return
	}
	if p.Sessions == nil || p.Sessions.Store == nil {
		fail(http.StatusInternalServerError, "OIDC session store missing", "invalid_state", nil)
		return
	}
	id, stateReturn, ok := VerifyReturnState(p.stateKey(), state)
	if !ok {
		fail(http.StatusForbidden, "OIDC state mismatch or expired", "invalid_state", nil)
		return
	}
	st, err := p.Sessions.Store.TakeLoginState(r.Context(), id)
	if err != nil {
		fail(http.StatusForbidden, "OIDC state mismatch or expired", "invalid_state", nil)
		return
	}
	var pending oidcPending
	if err := json.Unmarshal([]byte(st.Payload), &pending); err != nil || time.Now().After(pending.Expires) {
		fail(http.StatusForbidden, "OIDC state mismatch or expired", "invalid_state", nil)
		return
	}

	ctx := r.Context()
	token, err := oauthCfg.Exchange(ctx, code, oauth2.VerifierOption(pending.Verifier))
	if err != nil {
		log.Printf("OIDC token exchange: %v", err)
		fail(http.StatusForbidden, "OIDC token exchange failed", "token_exchange", nil)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		fail(http.StatusForbidden, "OIDC response missing id_token", "missing_id_token", nil)
		return
	}
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		log.Printf("OIDC id_token verify: %v", err)
		fail(http.StatusForbidden, "OIDC id_token verification failed", "invalid_id_token", nil)
		return
	}
	if idToken.Nonce != pending.Nonce {
		fail(http.StatusForbidden, "OIDC nonce mismatch", "invalid_nonce", nil)
		return
	}

	rawClaims := map[string]any{}
	if err := idToken.Claims(&rawClaims); err != nil {
		fail(http.StatusForbidden, "OIDC claims parse failed", "invalid_claims", nil)
		return
	}
	// Merge UserInfo when available (fills groups / profile gaps).
	if userInfo, err := provider.UserInfo(ctx, oauth2.StaticTokenSource(token)); err == nil && userInfo != nil {
		var ui map[string]any
		if err := userInfo.Claims(&ui); err == nil {
			for k, v := range ui {
				if _, exists := rawClaims[k]; !exists {
					rawClaims[k] = v
				}
			}
		}
	}

	claims, err := ClaimsFromOIDC(rawClaims, p.Cfg.Issuer, p.Cfg.Claims, p.Cfg.GroupMapping)
	if err != nil {
		reason := DenyReasonOf(err)
		fail(http.StatusForbidden, "OIDC authentication failed", reason, nil)
		return
	}

	user, err := p.Provisioner.UpsertFromSSO(ctx, claims)
	if err != nil {
		log.Printf("OIDC provision: %v", err)
		fail(http.StatusForbidden, "OIDC provisioning failed", "provision_failed", nil)
		return
	}
	if user.Disabled {
		fail(http.StatusForbidden, "user disabled", "user_disabled", nil)
		return
	}
	if _, err = p.Sessions.CreateSession(w, r, user.ID); err != nil {
		log.Printf("OIDC session: %v", err)
		fail(http.StatusInternalServerError, "session creation failed", "session_failed", nil)
		return
	}
	if p.Audit != nil {
		p.Audit.Auth(ctx, user.ID, user.Username, "login", r.Method, ip, map[string]string{"method": "oidc", "return": SafeReturnPath(stateReturn)})
	}
	http.Redirect(w, r, SafeReturnPath(stateReturn), http.StatusFound)
}

func (p *OIDCProvider) stateKey() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.StateKey) == 0 {
		key, err := randomStateKey()
		if err != nil {
			return nil
		}
		p.StateKey = key
	}
	return p.StateKey
}

func oidcReturnPath(r *http.Request) string {
	if r == nil || r.URL == nil {
		return "/"
	}
	return SafeReturnPath(r.URL.Query().Get("return"))
}

// ClaimsFromOIDC maps verified OIDC claims into SSOClaims.
func ClaimsFromOIDC(raw map[string]any, issuer string, mapping config.OIDCClaimMapping, groupMapping map[string]string) (SSOClaims, error) {
	mapping = mapping.Effective()
	userID := firstClaimString(raw, mapping.UserID)
	if userID == "" {
		return SSOClaims{}, &LoginError{
			Message:    "OIDC login failed: missing stable user_id claim " + mapping.UserID,
			DenyReason: DenyReasonMissingUserID,
		}
	}

	email := firstClaimString(raw, mapping.Email)
	displayName := firstClaimString(raw, mapping.Name)
	username := email
	if username == "" {
		username = firstClaimString(raw, "preferred_username")
	}
	if username == "" {
		username = userID
	}

	rawGroups := append([]string{}, claimStringSlice(raw, mapping.Groups)...)
	rawGroups = append(rawGroups, claimStringSlice(raw, mapping.Affiliation)...)

	return SSOClaims{
		SubjectKey:  oidcSubjectKey(issuer, userID),
		Username:    username,
		Email:       email,
		DisplayName: displayName,
		Groups:      MapIdPGroups(rawGroups, groupMapping),
	}, nil
}

func oidcSubjectKey(issuer, userID string) string {
	host := issuerHost(issuer)
	if host == "" {
		return "oidc:" + userID
	}
	return "oidc:" + host + ":" + userID
}

func issuerHost(issuer string) string {
	issuer = strings.TrimSpace(issuer)
	if issuer == "" {
		return ""
	}
	u, err := url.Parse(issuer)
	if err != nil || u.Host == "" {
		// Issuer without scheme: treat whole string as host-ish key material.
		return strings.Trim(strings.Split(issuer, "/")[0], "/")
	}
	return u.Host
}

func firstClaimString(raw map[string]any, key string) string {
	key = strings.TrimSpace(key)
	if key == "" || raw == nil {
		return ""
	}
	vals := claimStringSlice(raw, key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func claimStringSlice(raw map[string]any, key string) []string {
	key = strings.TrimSpace(key)
	if key == "" || raw == nil {
		return nil
	}
	v, ok := raw[key]
	if !ok || v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return nil
		}
		return []string{s}
	case []string:
		out := make([]string, 0, len(t))
		for _, s := range t {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s := strings.TrimSpace(fmt.Sprint(item))
			if s != "" && s != "<nil>" {
				out = append(out, s)
			}
		}
		return out
	case json.Number:
		s := strings.TrimSpace(t.String())
		if s == "" {
			return nil
		}
		return []string{s}
	default:
		s := strings.TrimSpace(fmt.Sprint(t))
		if s == "" || s == "<nil>" {
			return nil
		}
		return []string{s}
	}
}

func randomURLString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
