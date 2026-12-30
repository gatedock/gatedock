// Package gateway is the GateDock front door: auth, proxy, Console API, IAM API.
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// Server is the GateDock HTTP server.
type Server struct {
	Cfg          config.Config
	Store        store.Store
	IAM          *iam.Service
	Engine       *iam.Engine
	Sessions     *auth.SessionManager
	Local        *auth.LocalProvider
	OIDC         *auth.OIDCProvider
	SAML         *auth.SAMLProvider
	Registry     *discovery.Registry
	Signer       *assertion.Signer
	Audit        *audit.Logger
	CoreHandlers map[string]http.Handler
	Console      fs.FS
	UIRuntime    fs.FS
	Mux          *http.ServeMux
}

// New builds a Server.
func New(cfg config.Config, st store.Store, consoleFS fs.FS) (*Server, error) {
	engine := iam.NewEngine(st, cfg.PolicyPoll)
	_ = engine.Reload(context.Background())
	iamSvc := &iam.Service{Store: st, Engine: engine}
	sessions := &auth.SessionManager{
		Store: st, IAM: iamSvc, Cache: auth.NewAuthCache(cfg.AuthCacheTTL), CookieName: cfg.CookieName,
		Secure: cfg.CookieSecure, IdleTTL: cfg.SessionIdle, MaxTTL: cfg.SessionMax,
		PublicURL: cfg.PublicURL,
	}
	if sessions.CookieName == "" {
		sessions.CookieName = "gatedock_session"
	}
	if sessions.IdleTTL == 0 {
		sessions.IdleTTL = 12 * time.Hour
	}
	if sessions.MaxTTL == 0 {
		sessions.MaxTTL = 7 * 24 * time.Hour
	}
	signer, err := assertion.Open(context.Background(), assertion.Options{
		Issuer:      cfg.PublicURL,
		KeyMaterial: cfg.AssertionKey,
		KeyFile:     cfg.AssertionKeyFile,
		KEKMaterial: cfg.KeyEncryptionKey,
		KEKFile:     cfg.KeyEncryptionKeyFile,
		Store:       st,
		RotateEvery: cfg.AssertionRotateEvery,
		Prepublish:  cfg.AssertionPrepublish,
		Grace:       cfg.AssertionGrace,
		Poll:        cfg.PolicyPoll,
	})
	if err != nil {
		return nil, err
	}
	provisioner := &auth.Provisioner{Store: st}
	auditLog := audit.New(audit.Options{
		Store:  st,
		File:   strings.TrimSpace(cfg.Audit.File),
		Stdout: cfg.Audit.Stdout,
	})
	s := &Server{
		Cfg: cfg, Store: st, IAM: iamSvc, Engine: engine, Sessions: sessions,
		Local: &auth.LocalProvider{EnabledFlag: cfg.LocalAuth, Sessions: sessions},
		OIDC: &auth.OIDCProvider{
			Cfg: cfg.OIDC, Sessions: sessions, Provisioner: provisioner,
			Audit: auditLog, StateKey: signer.LoginStateKey(),
		},
		SAML: &auth.SAMLProvider{
			Cfg: cfg.SAML, PublicURL: cfg.PublicURL,
			Sessions: sessions, Provisioner: provisioner,
			Audit: auditLog, StateKey: signer.LoginStateKey(),
		},
		Registry:     discovery.NewRegistry(st),
		Signer:       signer,
		Audit:        auditLog,
		CoreHandlers: map[string]http.Handler{},
		Console:      consoleFS,
		Mux:          http.NewServeMux(),
	}
	if s.OIDC.Enabled() {
		if err := s.OIDC.Init(context.Background()); err != nil {
			return nil, err
		}
	}
	if s.SAML.Enabled() {
		if err := s.SAML.Init(context.Background()); err != nil {
			return nil, err
		}
	}
	s.Registry.AfterRefresh = func() { s.reloadPolicy(context.Background()) }
	s.Registry.Client.Signer = signer
	signer.SetEventHandler(func(action, note string, detail any) {
		if s.Audit == nil {
			return
		}
		s.Audit.Control(context.Background(), audit.ControlEvent{
			AppID:      audit.AppIAM,
			Action:     action,
			Note:       note,
			CallerType: assertion.CallerGateway,
			EventType:  "iam",
			Detail:     detail,
		})
	})
	s.routes()
	return s, nil
}

func (s *Server) routes() {
	s.Mux.HandleFunc("/.well-known/jwks.json", s.handleJWKS)
	s.Mux.HandleFunc("/.well-known/appspecific/com.chrome.devtools.json", s.handleChromeDevToolsProbe)
	s.Mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	s.Mux.HandleFunc("/login", s.handleLoginPage)
	s.Mux.HandleFunc("/logged-out", s.handleLoggedOutPage)
	s.Mux.HandleFunc("/api/auth/login", s.handleLogin)
	s.Mux.HandleFunc("/api/auth/logout", s.handleLogout)
	s.Mux.HandleFunc("/api/auth/providers", s.handleProviders)
	// Always register SSO routes so disabled providers return 404 instead of the Console SPA.
	s.Mux.HandleFunc("/auth/oidc/login", s.handleOIDCLogin)
	s.Mux.HandleFunc("/auth/oidc/callback", s.handleOIDCCallback)
	s.Mux.HandleFunc("/auth/saml/login", s.handleSAMLLogin)
	samlMetaPath := "/auth/saml/metadata"
	samlACSPath := "/auth/saml/acs"
	if mw := s.SAML.Middleware(); mw != nil {
		if p := mw.ServiceProvider.MetadataURL.Path; p != "" {
			samlMetaPath = p
		}
		if p := mw.ServiceProvider.AcsURL.Path; p != "" {
			samlACSPath = p
		}
	}
	s.Mux.HandleFunc(samlMetaPath, s.handleSAMLMetadata)
	s.Mux.HandleFunc(samlACSPath, s.handleSAMLACS)

	s.Mux.HandleFunc("/api/console/me", s.requireConsole(s.handleMe))
	s.Mux.HandleFunc("/api/console/nav", s.requireConsole(s.handleNav))
	s.Mux.HandleFunc("/api/console/pins", s.requireConsole(s.handlePins))
	s.Mux.HandleFunc("/api/console/branding", s.handleBranding)
	s.Mux.HandleFunc("/api/console/branding/logo", s.handleBrandingLogo)
	s.Mux.HandleFunc("/api/me/preferences", s.handlePreferencesRoute)
	s.Mux.HandleFunc("/api/me/prefs/", s.requireAuth(s.handleMePrefs))
	s.Mux.HandleFunc("/api/me/tokens", s.requireAuth(s.handleMeTokens))
	s.Mux.HandleFunc("/api/me/tokens/", s.requireAuth(s.handleMeToken))

	s.Mux.HandleFunc("/api/iam/check", s.requireAuth(s.handleIAMCheck))
	s.Mux.HandleFunc("/api/iam/explain", s.requireAuth(s.handleIAMExplain))
	s.Mux.HandleFunc("/api/iam/users/", s.requireAuth(s.handleIAMUsersAPI))

	s.Mux.HandleFunc("/api/openapi", s.requireAuth(s.handleOpenAPI))
	s.Mux.HandleFunc("/api/openapi/", s.requireAuth(s.handleOpenAPI))

	// Auth is resolved inside handleApps / handleMCP so deny reasons (incl. token_revoked) are audited.
	s.Mux.HandleFunc("/apps/", s.handleApps)
	s.Mux.HandleFunc("/mcp", s.handleMCP)
	s.Mux.HandleFunc("/_gatedock/gatedock.js", s.handleGateDockJS)
	s.Mux.HandleFunc("/console/ui/", s.handleConsoleUI)
	s.Mux.Handle("/", s.consoleHandler())
}

// Handler returns the root handler with auth middleware for selective routes.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAppsRequest(r) {
			canon, err := CanonicalizeAppsRequest(r)
			if err != nil {
				start := time.Now()
				s.auditRequest(r, iam.NewID(), r.Header.Get("X-GateDock-Request-ID"), nil, appIDFromAppsPath(r.URL.Path), http.StatusBadRequest, store.OutcomeDeny, store.ReasonNote(store.DenyBadPath, err.Error()), start)
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			r = r.Clone(r.Context())
			r.URL.Path = canon.Full
			r.URL.RawPath = canon.Full
			if r.URL.RawQuery != "" {
				r.RequestURI = canon.Full + "?" + r.URL.RawQuery
			} else {
				r.RequestURI = canon.Full
			}
		}
		s.Mux.ServeHTTP(w, r)
	})
}

func isAppsRequest(r *http.Request) bool {
	if r == nil || r.URL == nil {
		return false
	}
	p := r.URL.EscapedPath()
	if r.RequestURI != "" {
		raw := r.RequestURI
		if i := strings.IndexByte(raw, '?'); i >= 0 {
			raw = raw[:i]
		}
		if strings.HasPrefix(raw, "/") {
			p = raw
		}
	}
	return p == "/apps" || strings.HasPrefix(p, "/apps/")
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.refreshPolicyIfChanged(r.Context())
		id, err := s.Sessions.Resolve(r)
		if err != nil {
			denyReason := store.DenyUnauthenticated
			if errors.Is(err, store.ErrTokenRevoked) {
				denyReason = store.DenyTokenRevoked
			}
			s.auditAuthDenied(r, denyReason)
			if strings.HasPrefix(r.URL.Path, "/api/") || !isBrowserDocument(r) {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, s.loginRedirectURL(r, r.URL.RequestURI()), http.StatusFound)
			return
		}
		next(w, r.WithContext(auth.WithIdentity(r.Context(), id)))
	}
}

// requireConsole allows a signed-in session, or an anonymous Console visitor
// when console.allow_anonymous is true. consoleID is reserved for #59.
func (s *Server) requireConsole(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.refreshPolicyIfChanged(r.Context())
		id, err := s.Sessions.Resolve(r)
		if err == nil {
			next(w, r.WithContext(auth.WithIdentity(r.Context(), id)))
			return
		}
		if s.Cfg.ConsoleAllowAnonymous(consoleIDFromRequest(r)) && !s.requestHasCredentials(r) {
			next(w, r.WithContext(auth.WithIdentity(r.Context(), s.anonymousIdentity())))
			return
		}
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
	}
}

func (s *Server) handlePreferencesRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.requireConsole(s.handlePreferences)(w, r)
		return
	}
	s.requireAuth(s.handlePreferences)(w, r)
}

// consoleIDFromRequest identifies the Web Console for this request.
// Until #59, GateDock serves one Console at the site root.
func consoleIDFromRequest(r *http.Request) string {
	_ = r
	return ""
}

func (s *Server) handleJWKS(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Signer.JWKS())
}

// handleChromeDevToolsProbe answers Chrome DevTools' automatic workspace probe.
// It must not authenticate, redirect, or change the login return path.
func (s *Server) handleChromeDevToolsProbe(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	type p struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	writeJSON(w, []p{
		{Name: "local", Enabled: s.Local.Enabled()},
		{Name: "oidc", Enabled: s.OIDC.Enabled()},
		{Name: "saml", Enabled: s.SAML.Enabled()},
	})
}

func (s *Server) authPageChrome() loginPageData {
	brand := s.consoleBranding()
	header := brand.HeaderBG
	if header == "" {
		header = brand.HeaderColor
	}
	if header == "" {
		header = "#0F172A"
	}
	accent := brand.AccentColor
	if accent == "" {
		accent = "#0EA5E9"
	}
	logo := strings.TrimSpace(brand.LogoURL)
	if logo == "" {
		logo = "/gatedock-mark-light.svg"
	}
	orgTitle := strings.TrimSpace(brand.OrgTitle)
	if orgTitle == "" {
		orgTitle = "GateDock"
	}
	font := strings.TrimSpace(brand.FontFamily)
	if font == "" {
		font = "ui-sans-serif,system-ui,sans-serif"
	}
	return loginPageData{
		OrgTitle:   orgTitle,
		Subtitle:   strings.TrimSpace(brand.Subtitle),
		LogoURL:    logo,
		HeaderBG:   header,
		Accent:     accent,
		FontFamily: font,
		CustomCSS:  template.CSS(brand.CustomCSS),
	}
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data := s.authPageChrome()
	data.Title = data.OrgTitle + " Sign in"
	data.LocalEnabled = s.Local.Enabled()
	data.SAMLEnabled = s.SAML.Enabled()
	data.OIDCEnabled = s.OIDC.Enabled()
	data.ReturnPath = returnPathFromRequest(r)
	data.ReasonMessage = loginReasonMessage(r.URL.Query().Get("reason"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := loginTmpl.Execute(w, data); err != nil {
		log.Printf("login page: %v", err)
	}
}

func (s *Server) handleLoggedOutPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data := s.authPageChrome()
	data.Title = data.OrgTitle + " Signed out"
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := loggedOutTmpl.Execute(w, data); err != nil {
		log.Printf("logged-out page: %v", err)
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.Local.Enabled() {
		s.Audit.Auth(r.Context(), "", "", "login.failed", r.Method, auth.ClientIP(r), map[string]string{
			"method": "local", "deny_reason": "local_disabled",
		})
		http.Error(w, `{"error":"local authentication is disabled"}`, http.StatusForbidden)
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Return   string `json:"return"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}
	ip := auth.ClientIP(r)
	if err := s.Local.LoginLocal(w, r, body.Username, body.Password); err != nil {
		s.Audit.Auth(r.Context(), "", body.Username, "login.failed", r.Method, ip, map[string]string{
			"method": "local", "deny_reason": "invalid_credentials",
		})
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}
	userID := ""
	if u, err := s.Store.GetUserByUsername(r.Context(), body.Username); err == nil {
		userID = u.ID
	}
	s.Audit.Auth(r.Context(), userID, body.Username, "login", r.Method, ip, map[string]string{"method": "local"})
	ret := SafeReturnPath(body.Return)
	clearLegacyReturnCookie(w, s.Cfg.CookieSecure)
	writeJSON(w, map[string]string{"status": "ok", "redirect": ret})
}

func (s *Server) handleOIDCLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.OIDC.Enabled() {
		http.Error(w, "OIDC is not enabled", http.StatusNotFound)
		return
	}
	if ret := returnPathFromRequest(r); ret != "/" {
		q := r.URL.Query()
		q.Set("return", ret)
		r.URL.RawQuery = q.Encode()
	}
	if err := s.OIDC.BeginLogin(w, r); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if !s.OIDC.Enabled() {
		http.Error(w, "OIDC is not enabled", http.StatusNotFound)
		return
	}
	s.OIDC.HandleCallback(&clearLegacyReturnOnRedirect{ResponseWriter: w, secure: s.Cfg.CookieSecure}, r)
}

func (s *Server) handleSAMLLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.SAML.Enabled() {
		http.Error(w, "SAML is not enabled", http.StatusNotFound)
		return
	}
	if ret := returnPathFromRequest(r); ret != "/" {
		q := r.URL.Query()
		q.Set("return", ret)
		r.URL.RawQuery = q.Encode()
	}
	if err := s.SAML.BeginLogin(w, r); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleSAMLMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.SAML.Enabled() {
		http.Error(w, "SAML is not enabled", http.StatusNotFound)
		return
	}
	s.SAML.ServeMetadata(w, r)
}

func (s *Server) handleSAMLACS(w http.ResponseWriter, r *http.Request) {
	if !s.SAML.Enabled() {
		http.Error(w, "SAML is not enabled", http.StatusNotFound)
		return
	}
	s.SAML.ServeACS(&clearLegacyReturnOnRedirect{ResponseWriter: w, secure: s.Cfg.CookieSecure}, r)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ip := auth.ClientIP(r)
	userID, username := "", ""
	if id, err := s.Sessions.Resolve(r); err == nil && id != nil {
		userID, username = id.UserID, id.Username
	}
	s.Sessions.DestroySession(w, r)
	s.Audit.Auth(r.Context(), userID, username, "logout", r.Method, ip, nil)
	// Local session only — no IdP SLO / RP-initiated logout. Console lands on /logged-out.
	writeJSON(w, map[string]string{"status": "ok", "redirect": "/logged-out"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	writeJSON(w, map[string]any{
		"id": id.UserID, "username": id.Username, "email": id.Email,
		"display_name": id.Name, "caller_type": id.CallerType,
		"authenticated": !iam.IsAnonymousCaller(id.CallerType),
	})
}

func (s *Server) handleNav(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	snaps := s.navSnapshots()
	items := discovery.MergeNav(snaps)
	filtered := make([]discovery.MergedNavItem, 0, len(items))
	for _, it := range items {
		if it.AppID == "apidocs" {
			// API Docs stays visible when the caller can use at least one OpenAPI
			// operation, even without a /Routes/apidocs Page grant. The Page path
			// grant still shows the item when present.
			if s.navItemVisible(id, it) || userSeesOpenAPIDocs(id, s) || s.hasAnyAppRoute(id, "apidocs") {
				filtered = append(filtered, it)
			}
			continue
		}
		if !s.navItemVisible(id, it) {
			continue
		}
		filtered = append(filtered, it)
	}
	writeJSON(w, filtered)
}

// navItemVisible reports whether a sidebar Page should appear.
// The Gateway path grant /Routes/<id>/<page path> is always required.
// requiredPermission, when set, is an additional grant the user must also hold.
func (s *Server) navItemVisible(id *auth.Identity, it discovery.MergedNavItem) bool {
	pathGrant := iam.RoutePermissionPath(it.AppID, it.Path)
	if !s.identityAllows(id, pathGrant) {
		return false
	}
	need := strings.TrimSpace(it.RequiredPermission)
	if need == "" {
		return true
	}
	return s.identityAllows(id, need)
}

func (s *Server) authzPrincipalID(id *auth.Identity) string {
	if id == nil {
		return ""
	}
	if iam.IsAnonymousCaller(id.CallerType) {
		if snap := s.snapshot(); snap != nil {
			if roleID := snap.AnonymousRoleID(); roleID != "" {
				return roleID
			}
		}
		return iam.BuiltInAnonymousID
	}
	return id.UserID
}

func (s *Server) identityAllows(id *auth.Identity, path string) bool {
	if id == nil {
		return false
	}
	if snap := s.snapshot(); snap != nil {
		if !snap.Allows(s.authzPrincipalID(id), path) {
			return false
		}
		if id.TokenID != "" {
			return iam.ScopesAllow(iam.ScopePaths(id.Scopes), path)
		}
		return true
	}
	for _, g := range id.Grants {
		if iam.MatchPath(g.Path, path) {
			return true
		}
	}
	return false
}

func (s *Server) snapshot() *iam.PolicySnapshot {
	if s.Engine != nil {
		return s.Engine.Snapshot()
	}
	return nil
}

func (s *Server) refreshPolicyIfChanged(ctx context.Context) {
	if s.Engine != nil {
		s.Engine.ReloadIfChanged(ctx)
	}
}

// navSnapshots returns discovery cache entries that still exist and are enabled
// in the current PolicySnapshot. Stale registry rows for removed apps are dropped.
func (s *Server) navSnapshots() []discovery.AppSnapshot {
	snaps := s.Registry.Snapshot()
	policy := s.snapshot()
	if policy == nil {
		return snaps
	}
	out := make([]discovery.AppSnapshot, 0, len(snaps))
	for _, snap := range snaps {
		app, ok := policy.Apps[snap.ID]
		if !ok || !app.Enabled {
			continue
		}
		snap.Enabled = true
		out = append(out, snap)
	}
	return out
}

func (s *Server) hasAnyAppRoute(id *auth.Identity, appID string) bool {
	if snap := s.snapshot(); snap != nil && id != nil {
		if !snap.HasAnyAppRoute(s.authzPrincipalID(id), appID) {
			return false
		}
		if id.TokenID != "" {
			return iam.ScopesAllow(iam.ScopePaths(id.Scopes), "/Routes/"+appID) ||
				iam.ScopesAllow(iam.ScopePaths(id.Scopes), "/Routes/"+appID+"/x") ||
				iam.ScopesAllow(iam.ScopePaths(id.Scopes), "/*")
		}
		return true
	}
	return hasAnyAppRoute(id.Grants, appID)
}

func (s *Server) reloadPolicy(ctx context.Context) {
	if s.Engine != nil {
		_ = s.Engine.Reload(ctx)
	}
}

func (s *Server) handlePins(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if iam.IsAnonymousCaller(id.CallerType) {
		if r.Method == http.MethodGet {
			writeJSON(w, []store.Pin{})
			return
		}
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodGet:
		pins, err := s.Store.ListPins(r.Context(), id.UserID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if pins == nil {
			pins = []store.Pin{}
		}
		writeJSON(w, pins)
	case http.MethodPut:
		var pins []store.Pin
		if err := json.NewDecoder(r.Body).Decode(&pins); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		if err := s.Store.SetPins(r.Context(), id.UserID, pins); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.auditConsole(r, "pins.update", fmt.Sprintf("updated Console pins (%d)", len(pins)), map[string]any{
			"count": len(pins),
		})
		writeJSON(w, pins)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleBranding(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, s.consoleBranding())
}

func (s *Server) consoleBranding() store.Branding {
	cfg := s.Cfg.Branding
	header := strings.TrimSpace(cfg.EffectiveHeaderBG())
	if header == "" {
		header = "#0F172A"
	}
	nav := strings.TrimSpace(cfg.NavBG)
	if nav == "" {
		nav = "#0F172A"
	}
	accent := strings.TrimSpace(cfg.AccentColor)
	if accent == "" {
		accent = "#0EA5E9"
	}
	title := strings.TrimSpace(cfg.OrgTitle)
	if title == "" {
		title = "GateDock"
	}
	logo := strings.TrimSpace(cfg.LogoURL)
	if strings.TrimSpace(cfg.LogoFile) != "" {
		logo = "/api/console/branding/logo"
	}
	return store.Branding{
		OrgTitle:    title,
		Subtitle:    strings.TrimSpace(cfg.Subtitle),
		LogoURL:     logo,
		HeaderColor: header,
		HeaderBG:    header,
		NavBG:       nav,
		FontFamily:  strings.TrimSpace(cfg.FontFamily),
		AccentColor: accent,
		CustomCSS:   cfg.CustomCSS,
	}
}

func (s *Server) handleBrandingLogo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimSpace(s.Cfg.Branding.LogoFile)
	if path == "" {
		http.NotFound(w, r)
		return
	}
	cleaned := filepath.Clean(path)
	if cleaned == "." || cleaned == "/" || strings.Contains(cleaned, "..") {
		http.Error(w, "invalid logo_file", http.StatusBadRequest)
		return
	}
	f, err := os.Open(cleaned)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	ctype := mime.TypeByExtension(filepath.Ext(cleaned))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.EqualFold(ctype, "image/svg+xml") {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeContent(w, r, filepath.Base(cleaned), st.ModTime(), f)
}

func (s *Server) handlePreferences(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id.CallerType == store.CallerService {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	if iam.IsAnonymousCaller(id.CallerType) {
		if r.Method == http.MethodGet {
			writeJSON(w, map[string]any{"preferences": []store.UserPreference{}})
			return
		}
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodGet:
		namespace := r.URL.Query().Get("namespace")
		prefs, err := s.Store.ListUserPreferences(r.Context(), id.UserID, namespace)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"preferences": prefs})
	case http.MethodPatch:
		var body struct {
			Namespace   string                     `json:"namespace"`
			Preferences map[string]json.RawMessage `json:"preferences"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
			return
		}
		if body.Namespace == "" || len(body.Preferences) == 0 {
			http.Error(w, `{"error":"namespace and preferences required"}`, http.StatusBadRequest)
			return
		}
		if err := s.Store.UpsertUserPreferences(r.Context(), id.UserID, body.Namespace, body.Preferences); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		keys := make([]string, 0, len(body.Preferences))
		for k := range body.Preferences {
			keys = append(keys, k)
		}
		s.auditConsole(r, "preferences.update", "updated preferences in namespace "+quotedAuditRef("", body.Namespace, ""), map[string]any{
			"namespace": body.Namespace, "keys": keys,
		})
		prefs, err := s.Store.ListUserPreferences(r.Context(), id.UserID, body.Namespace)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"preferences": prefs})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleIAMCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var body struct {
		UserID   string `json:"userId"`
		App      string `json:"app"`
		Category string `json:"category"`
		Path     string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	id := auth.FromContext(r.Context())
	userID := body.UserID
	if userID == "" || userID == "me" {
		userID = id.UserID
	}
	if !s.allowIAMQuery(id, userID) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	ok, err := s.IAM.Check(r.Context(), store.PrincipalUser, userID, body.App, body.Category, body.Path)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, iam.CheckResult{Allowed: ok})
}

func (s *Server) handleIAMExplain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	principalID := r.URL.Query().Get("principal_id")
	path := r.URL.Query().Get("path")
	if r.Method == http.MethodPost {
		var body struct {
			PrincipalID string `json:"principal_id"`
			Path        string `json:"path"`
			App         string `json:"app"`
			Category    string `json:"category"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		if body.PrincipalID != "" {
			principalID = body.PrincipalID
		}
		if body.Path != "" {
			path = body.Path
		}
		if path != "" && (body.App != "" || body.Category != "") {
			path = iam.ComposePath(body.App, body.Category, path)
		}
	}
	id := auth.FromContext(r.Context())
	if principalID == "" || principalID == "me" {
		principalID = id.UserID
	}
	if !s.allowIAMQuery(id, principalID) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	if path == "" {
		http.Error(w, `{"error":"path required"}`, http.StatusBadRequest)
		return
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	writeJSON(w, s.IAM.Explain(r.Context(), principalID, path))
}

func (s *Server) handleIAMUsersAPI(w http.ResponseWriter, r *http.Request) {
	// GET /api/iam/users/{userId}/grants?app=&category=
	path := strings.TrimPrefix(r.URL.Path, "/api/iam/users/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "grants" {
		http.NotFound(w, r)
		return
	}
	userID := parts[0]
	id := auth.FromContext(r.Context())
	if userID == "" || userID == "me" {
		userID = id.UserID
	}
	if !s.allowIAMQuery(id, userID) {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	grants, err := s.IAM.EffectiveGrants(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	app := r.URL.Query().Get("app")
	cat := r.URL.Query().Get("category")
	writeJSON(w, iam.FilterGrantsByCategory(grants, app, cat))
}

// allowIAMQuery lets a signed-in caller inspect their own IAM state.
// Querying another principal requires IAM admin access matching /Routes/iam/*.
func (s *Server) allowIAMQuery(id *auth.Identity, principalID string) bool {
	if id == nil {
		return false
	}
	if principalID == "" || principalID == "me" || principalID == id.UserID {
		return true
	}
	return s.identityAllows(id, "/Routes/iam/*")
}

func (s *Server) consoleHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/apps/") || strings.HasPrefix(r.URL.Path, "/_gatedock/") || r.URL.Path == "/mcp" {
			http.NotFound(w, r)
			return
		}
		if s.Console == nil {
			http.Error(w, "console not embedded", 500)
			return
		}
		// SPA fallback
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		serveIndex := path == "index.html"
		f, err := s.Console.Open(path)
		if err != nil {
			serveIndex = true
			path = "index.html"
			f, err = s.Console.Open("index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
		}
		defer f.Close()
		stat, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if stat.IsDir() {
			http.NotFound(w, r)
			return
		}
		// Unauthenticated document requests must not boot the SPA (which would 401-probe /api/console/*).
		if serveIndex {
			if _, err := s.Sessions.Resolve(r); err != nil {
				if s.Cfg.ConsoleAllowAnonymous(consoleIDFromRequest(r)) && !s.requestHasCredentials(r) {
					http.ServeContent(w, r, path, stat.ModTime(), f.(io.ReadSeeker))
					return
				}
				if !isBrowserDocument(r) {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				http.Redirect(w, r, s.loginRedirectURL(r, r.URL.RequestURI()), http.StatusFound)
				return
			}
		}
		http.ServeContent(w, r, path, stat.ModTime(), f.(io.ReadSeeker))
	})
}

// serveConsoleIndex writes the Console SPA shell. Callers that already
// authenticated the request (Core Docked App Page deep links) skip a second
// login redirect.
func (s *Server) serveConsoleIndex(w http.ResponseWriter, r *http.Request) {
	if s.Console == nil {
		http.Error(w, "console not embedded", 500)
		return
	}
	f, err := s.Console.Open("index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, "index.html", stat.ModTime(), f.(io.ReadSeeker))
}

// isCoreAppDocument reports whether rest is a Core Docked App UI Page rather
// than the mounted bundle, health check, or admin API.
func isCoreAppDocument(rest string) bool {
	if rest == "" {
		rest = "/"
	}
	if rest == "/healthz" || strings.HasSuffix(rest, "/healthz") {
		return false
	}
	if rest == "/api" || strings.HasPrefix(rest, "/api/") {
		return false
	}
	if rest == "/ui" || strings.HasPrefix(rest, "/ui/") {
		return false
	}
	if strings.HasSuffix(rest, ".js") {
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// Start boots poller, audit sinks/retention, and listens.
func (s *Server) Start(ctx context.Context) error {
	if err := s.Registry.LoadFromStore(ctx); err != nil {
		return err
	}
	s.Registry.RefreshAll(ctx)
	s.Registry.StartPoller(ctx, s.Cfg.DiscoveryPoll)
	if s.Engine != nil {
		_ = s.Engine.Reload(ctx)
		s.Engine.StartPoller(ctx)
	}
	if s.Signer != nil {
		s.Signer.StartPoller(ctx)
	}
	s.Audit.Start(ctx)
	s.startAuditRetention(ctx)
	s.startLoginStateCleanup(ctx)
	log.Printf("GateDock listening on %s", s.Cfg.ListenAddr)
	srv := &http.Server{Addr: s.Cfg.ListenAddr, Handler: s.Handler()}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
		s.Audit.Close()
	}()
	return srv.ListenAndServe()
}

func (s *Server) startAuditRetention(ctx context.Context) {
	days := s.Cfg.Audit.RetentionDays
	if days <= 0 {
		return
	}
	run := func() {
		before := time.Now().UTC().AddDate(0, 0, -days)
		n, err := s.Store.DeleteAuditBefore(context.Background(), before)
		if err != nil {
			log.Printf("audit retention prune: %v", err)
			return
		}
		if n > 0 {
			log.Printf("audit retention: pruned %d event(s) older than %d day(s)", n, days)
		}
	}
	run()
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()
}

// ReopenAuditFile reopens the optional audit file sink (SIGHUP / logrotate).
func (s *Server) ReopenAuditFile() {
	s.Audit.ReopenFile()
}

func (s *Server) startLoginStateCleanup(ctx context.Context) {
	run := func() {
		if _, err := s.Store.DeleteExpiredLoginStates(context.Background(), time.Now().UTC()); err != nil {
			log.Printf("login state cleanup: %v", err)
		}
	}
	run()
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()
}

type loginPageData struct {
	Title         string
	OrgTitle      string
	Subtitle      string
	LogoURL       string
	HeaderBG      string
	Accent        string
	FontFamily    string
	CustomCSS     template.CSS
	LocalEnabled  bool
	SAMLEnabled   bool
	OIDCEnabled   bool
	ReturnPath    string
	ReasonMessage string
}

const authPageCSS = `
:root{--slate:{{.HeaderBG}};--sky:{{.Accent}};--bg:#F1F5F9}
*{box-sizing:border-box}body{margin:0;min-height:100vh;font-family:{{.FontFamily}};
background:radial-gradient(1200px 600px at 10% -10%,{{.Accent}}33,transparent),radial-gradient(900px 500px at 100% 0%,#e2e8f055,transparent),var(--bg);
display:flex;align-items:center;justify-content:center;color:var(--slate)}
.card{background:#fff;width:min(400px,92vw);padding:2rem;border-radius:12px;box-shadow:0 10px 40px #0f172a14}
.brand{display:flex;align-items:center;gap:.75rem;margin-bottom:1.5rem}
.brand img{height:40px;width:auto;max-width:120px;object-fit:contain}
.brand-text{display:flex;flex-direction:column;min-width:0}
.brand h1{font-size:1.35rem;margin:0;letter-spacing:-.02em}
.brand .subtitle{font-size:.8rem;color:#64748b;margin-top:.15rem}
label{display:block;font-size:.8rem;font-weight:600;margin:.75rem 0 .35rem}
input{width:100%;padding:.65rem .75rem;border:1px solid #cbd5e1;border-radius:8px;font-size:1rem}
button,.btn{margin-top:1.25rem;width:100%;padding:.75rem;border:0;border-radius:8px;background:var(--sky);color:#fff;font-weight:600;font-size:1rem;cursor:pointer;text-align:center;text-decoration:none;display:block;box-sizing:border-box}
button:hover,.btn:hover{filter:brightness(.95)}
.sso{margin-top:1rem;display:flex;flex-direction:column;gap:.5rem}
.sso a{display:block;text-align:center;padding:.7rem;border:1px solid #cbd5e1;border-radius:8px;color:var(--slate);text-decoration:none;font-weight:600}
.sso a:hover{border-color:var(--sky);color:var(--sky)}
.divider{margin:1.25rem 0 .25rem;text-align:center;color:#94a3b8;font-size:.75rem;text-transform:uppercase;letter-spacing:.04em}
.err{color:#b91c1c;font-size:.875rem;min-height:1.25rem;margin-top:.5rem}
.msg h2{font-size:1.15rem;margin:0 0 .75rem;letter-spacing:-.02em;font-weight:650}
.msg p{margin:0;font-size:.95rem;line-height:1.5;color:#475569}
{{.CustomCSS}}
`

var loginTmpl = template.Must(template.New("login").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>{{.Title}}</title>
<link rel="icon" href="/favicon.svg"/>
<style>` + authPageCSS + `</style>
</head>
<body>
<div class="card">
  <div class="brand">
    <img src="{{.LogoURL}}" alt=""/>
    <div class="brand-text">
      <h1>{{.OrgTitle}}</h1>
      {{if .Subtitle}}<div class="subtitle">{{.Subtitle}}</div>{{end}}
    </div>
  </div>
  {{if .ReasonMessage}}<div class="err" role="alert">{{.ReasonMessage}}</div>{{end}}
  {{if or .SAMLEnabled .OIDCEnabled}}
  <div class="sso">
    {{if .SAMLEnabled}}<a href="/auth/saml/login{{if ne .ReturnPath "/"}}?return={{.ReturnPath | urlquery}}{{end}}">Sign in with SAML</a>{{end}}
    {{if .OIDCEnabled}}<a href="/auth/oidc/login{{if ne .ReturnPath "/"}}?return={{.ReturnPath | urlquery}}{{end}}">Sign in with OIDC</a>{{end}}
  </div>
  {{end}}
  {{if .LocalEnabled}}
  {{if or .SAMLEnabled .OIDCEnabled}}<div class="divider">or local account</div>{{end}}
  <form id="f">
    <input type="hidden" id="ret" value="{{.ReturnPath}}"/>
    <label for="u">Username</label>
    <input id="u" name="username" autocomplete="username" required/>
    <label for="p">Password</label>
    <input id="p" name="password" type="password" autocomplete="current-password" required/>
    <div class="err" id="e"></div>
    <button type="submit">Sign in</button>
  </form>
  <script>
  document.getElementById('f').addEventListener('submit',async(ev)=>{
    ev.preventDefault();
    const username=document.getElementById('u').value;
    const password=document.getElementById('p').value;
    const ret=document.getElementById('ret').value||'/';
    const res=await fetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({username,password,return:ret})});
    if(!res.ok){document.getElementById('e').textContent='Invalid username or password';return}
    const body=await res.json().catch(()=>({}));
    location.href=body.redirect||'/';
  });
  </script>
  {{else}}
    {{if not (or .SAMLEnabled .OIDCEnabled)}}<div class="err">No authentication methods are enabled.</div>{{end}}
  {{end}}
</div>
</body>
</html>`))

var loggedOutTmpl = template.Must(template.New("logged-out").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<title>{{.Title}}</title>
<link rel="icon" href="/favicon.svg"/>
<style>` + authPageCSS + `</style>
</head>
<body>
<div class="card">
  <div class="brand">
    <img src="{{.LogoURL}}" alt=""/>
    <div class="brand-text">
      <h1>{{.OrgTitle}}</h1>
      {{if .Subtitle}}<div class="subtitle">{{.Subtitle}}</div>{{end}}
    </div>
  </div>
  <div class="msg">
    <h2>You're signed out of GateDock</h2>
    <p>You may still be signed in to your organization's login, so signing back in may not ask for your password. To sign out everywhere, quit your browser.</p>
  </div>
  <a class="btn" href="/login">Back to sign in</a>
</div>
</body>
</html>`))
