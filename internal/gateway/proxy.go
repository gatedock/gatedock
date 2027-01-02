package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// stripGateDockHeaders removes any inbound X-GateDock-* headers.
func stripGateDockHeaders(h http.Header) {
	for k := range h {
		if strings.HasPrefix(strings.ToLower(k), "x-gatedock-") {
			h.Del(k)
		}
	}
}

// injectIdentity sets trusted identity headers and assertion.
func (s *Server) injectIdentity(req *http.Request, id *auth.Identity, appID, requestID string, embedded bool) {
	stripGateDockHeaders(req.Header)
	req.Header.Del("Authorization")
	req.Header.Del("Cookie")

	userID, username, email, name := id.UserID, id.Username, id.Email, id.Name
	authenticated := true
	if iam.IsAnonymousCaller(id.CallerType) {
		userID, username, email, name = iam.AnonymousActorID, iam.AnonymousActorName, "", "Anonymous"
		authenticated = false
	}
	req.Header.Set("X-GateDock-User", headerSafe(username))
	req.Header.Set("X-GateDock-User-ID", headerSafe(userID))
	req.Header.Set("X-GateDock-Email", headerSafe(email))
	req.Header.Set("X-GateDock-Name", headerSafe(name))
	req.Header.Set("X-GateDock-Caller-Type", id.CallerType)
	if authenticated {
		req.Header.Set("X-GateDock-Authenticated", "true")
	} else {
		req.Header.Set("X-GateDock-Authenticated", "false")
	}
	req.Header.Set("X-GateDock-Request-ID", requestID)
	req.Header.Set("X-Request-Id", requestID)
	if embedded {
		req.Header.Set("X-GateDock-Embedded", "1")
	}
	baseURL := ""
	if s.Store != nil {
		if app, err := s.Store.GetDockedApp(req.Context(), appID); err == nil && app != nil {
			baseURL = app.BaseURL
		}
	}
	assertionUserID := userID
	if !authenticated {
		assertionUserID = ""
	}
	token, err := s.Signer.Sign(assertion.AppAudience(appID, baseURL), assertion.Claims{
		UserID: assertionUserID, Username: username, Email: email,
		Name: name, CallerType: id.CallerType, PrincipalType: id.PrincipalType,
		Authenticated: authenticated, RequestID: requestID,
	})
	if err == nil {
		req.Header.Set("X-GateDock-Assertion", token)
	}
}

type statusCapture struct {
	http.ResponseWriter
	status     int
	note       string
	statusLine string
}

func (c *statusCapture) WriteHeader(code int) {
	c.status = code
	c.note = c.Header().Get("X-GateDock-Audit-Note")
	c.ResponseWriter.WriteHeader(code)
}

func (c *statusCapture) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.status = 200
		c.note = c.Header().Get("X-GateDock-Audit-Note")
	}
	return c.ResponseWriter.Write(b)
}

func (c *statusCapture) auditNote() string {
	status := c.status
	if status == 0 {
		status = 200
	}
	return filledAppNote(c.note, status, c.statusLine)
}

// handleApps proxies /apps/<id>/… with Routes enforcement.
func (s *Server) handleApps(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := iam.NewID()
	parentID := r.Header.Get("X-GateDock-Request-ID") // for app-to-app correlation if caller forwarded it before strip

	canon, canonErr := CanonicalizeAppsRequest(r)
	if canonErr != nil {
		s.auditRequest(r, requestID, parentID, nil, appIDFromAppsPath(r.URL.Path), http.StatusBadRequest, store.OutcomeDeny, store.ReasonNote(store.DenyBadPath, canonErr.Error()), start)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	appID := canon.AppID
	rest := canon.Rest
	r.URL.Path = canon.Full
	r.URL.RawPath = canon.Full

	s.refreshPolicyIfChanged(r.Context())
	id, denyReason := s.resolveAppCaller(r)
	if id == nil {
		s.denyUnauthenticatedApps(w, r, requestID, parentID, nil, appID, denyReason, start)
		return
	}
	r = r.WithContext(auth.WithIdentity(r.Context(), id))
	anon := iam.IsAnonymousCaller(id.CallerType)

	// Core Docked Apps are served in-process.
	if handler, ok := s.CoreHandlers[appID]; ok {
		need := canon.GrantPath
		allowed := s.identityAllows(id, need)
		if !allowed && appID == "apidocs" {
			// Page itself is visible when the user has any OpenAPI operations; content is filtered by /api/openapi.
			allowed = userSeesOpenAPIDocs(id, s) || s.hasAnyAppRoute(id, "apidocs")
		}
		if anon {
			if r.Method == http.MethodGet && isCoreAppDocument(rest) && s.rootConsoleAllowAnonymous(r) {
				if allowed {
					cap := &statusCapture{ResponseWriter: w, status: 200}
					s.serveConsoleIndex(cap, r)
					status := cap.status
					if status == 0 {
						status = 200
					}
					s.auditRequest(r, requestID, parentID, id, appID, status, forwardedOutcome(status), cap.auditNote(), start)
					return
				}
				s.denyAnonymous(w, r, requestID, parentID, id, appID, start)
				return
			}
			s.denyUnauthenticatedApps(w, r, requestID, parentID, id, appID, store.DenyUnauthenticated, start)
			return
		}
		if !allowed {
			s.auditDeniedPath(r, requestID, parentID, id, appID, need, start)
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// Browser navigations to a Core Docked App Page (including popped-out
		// window routes) boot the Console so the Page stays URL-addressable.
		if r.Method == http.MethodGet && isCoreAppDocument(rest) {
			cap := &statusCapture{ResponseWriter: w, status: 200}
			s.serveConsoleIndex(cap, r)
			status := cap.status
			if status == 0 {
				status = 200
			}
			s.auditRequest(r, requestID, parentID, id, appID, status, forwardedOutcome(status), cap.auditNote(), start)
			return
		}
		// Inject identity into request for core handlers.
		// Strip /apps/<id> so the handler sees the Docked App path (/ui/iam.js, /healthz, /api/*).
		flag := &mutationAuditFlag{requestID: requestID}
		rr := r.Clone(context.WithValue(r.Context(), mutationAuditKey{}, flag))
		rr.URL.Path = rest
		rr.URL.RawPath = rest
		s.injectIdentity(rr, id, appID, requestID, isEmbedded(r))
		cap := &statusCapture{ResponseWriter: w, status: 200}
		s.withCoreAPI(appID, handler).ServeHTTP(cap, rr)
		if flag.emitted {
			// Successful Core Docked App mutations emit one control-plane event.
			return
		}
		status := cap.status
		if status == 0 {
			status = 200
		}
		s.auditRequest(r, requestID, parentID, id, appID, status, forwardedOutcome(status), cap.auditNote(), start)
		return
	}

	snap, ok := s.Registry.Get(appID)
	if policy := s.snapshot(); policy != nil {
		app, present := policy.Apps[appID]
		if !present || !app.Enabled {
			s.Registry.Remove(appID)
			s.auditRequest(r, requestID, parentID, id, appID, 404, store.OutcomeDeny, store.ReasonNote(store.DenyUnknownApp, appID), start)
			http.NotFound(w, r)
			return
		}
	}
	if !ok || snap.Doc == nil || !snap.Enabled {
		s.auditRequest(r, requestID, parentID, id, appID, 404, store.OutcomeDeny, store.ReasonNote(store.DenyUnknownApp, appID), start)
		http.NotFound(w, r)
		return
	}

	need := canon.GrantPath
	if !s.identityAllows(id, need) {
		if anon {
			s.denyAnonymous(w, r, requestID, parentID, id, appID, start)
			return
		}
		s.auditDeniedPath(r, requestID, parentID, id, appID, need, start)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	if degraded, reason := s.degradedFor(appID); degraded {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusServiceUnavailable, store.OutcomeError, reason, start)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "degraded", "reason": reason})
		return
	}

	// Top-level navigations to a mounted Page (or the app root when the app
	// has any mounted Page) boot the Console so the Page stays URL-addressable.
	if s.shouldBootMountedConsole(r, id, snap.Doc, rest) {
		cap := &statusCapture{ResponseWriter: w, status: 200}
		s.serveConsoleIndex(cap, r)
		status := cap.status
		if status == 0 {
			status = 200
		}
		s.auditRequest(r, requestID, parentID, id, appID, status, forwardedOutcome(status), cap.auditNote(), start)
		return
	}

	app, err := s.lookupDockedApp(r, appID)
	if err != nil {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusBadGateway, store.OutcomeError, store.ErrorUpstreamUnreachable, start)
		http.Error(w, "app unavailable", http.StatusBadGateway)
		return
	}
	target, err := url.Parse(strings.TrimRight(app.BaseURL, "/"))
	if err != nil {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusBadGateway, store.OutcomeError, store.ErrorUpstreamBadResponse, start)
		http.Error(w, "bad upstream", http.StatusBadGateway)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	embedded := isEmbedded(r)
	var upstreamStatusLine string
	var gatewayFailure string
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		setJoinedUpstreamPath(req, target, rest)
		req.Host = target.Host
		s.injectIdentity(req, id, appID, requestID, embedded)
	}
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		status, note := upstreamFailure(err)
		gatewayFailure = note
		rw.WriteHeader(status)
	}
	proxy.ModifyResponse = func(resp *http.Response) error {
		upstreamStatusLine = resp.Status
		rewriteProxyResponse(resp, target, "/apps/"+appID, proxyMapApps)
		return nil
	}

	cap := &statusCapture{ResponseWriter: w}
	proxy.ServeHTTP(cap, r)
	status := cap.status
	if status == 0 {
		status = 200
	}
	cap.statusLine = upstreamStatusLine
	note := cap.auditNote()
	outcome := forwardedOutcome(status)
	if gatewayFailure != "" {
		outcome = store.OutcomeError
		note = gatewayFailure
	}
	s.auditRequest(r, requestID, parentID, id, appID, status, outcome, note, start)
}

func isEmbedded(r *http.Request) bool {
	if r.URL.Query().Get("embedded") == "1" {
		return true
	}
	switch r.Header.Get("Sec-Fetch-Dest") {
	case "iframe", "frame":
		return true
	default:
		return false
	}
}

// isTopLevelDocumentNav reports a browser address-bar navigation.
// Iframe/frame loads are excluded so the Console can still proxy Page content.
func isTopLevelDocumentNav(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if hasSecFetchHeaders(r) {
		return r.Header.Get("Sec-Fetch-Mode") == "navigate" && r.Header.Get("Sec-Fetch-Dest") == "document"
	}
	return acceptPrefersHTML(r.Header.Get("Accept"))
}

func (s *Server) shouldBootMountedConsole(r *http.Request, id *auth.Identity, doc *discovery.Document, rest string) bool {
	if s.requestHasBearer(r) || isEmbedded(r) || !isTopLevelDocumentNav(r) {
		return false
	}
	if id != nil && iam.IsAnonymousCaller(id.CallerType) && !s.rootConsoleAllowAnonymous(r) {
		return false
	}
	return mountedConsoleDocument(doc, rest)
}

func mountedConsoleDocument(doc *discovery.Document, rest string) bool {
	if doc == nil || doc.EffectiveUIMode() == discovery.UIModeAPIOnly {
		return false
	}
	rest = normalizeNavPath(rest)
	if rest == "/" {
		return appHasMountedPage(doc)
	}
	for _, page := range doc.Pages() {
		if page.IsMenu() {
			continue
		}
		if normalizeNavPath(page.Path) == rest && pageUIMode(doc, page) == discovery.UIModeMounted {
			return true
		}
	}
	return false
}

func appHasMountedPage(doc *discovery.Document) bool {
	for _, page := range doc.Pages() {
		if page.IsMenu() {
			continue
		}
		if pageUIMode(doc, page) == discovery.UIModeMounted {
			return true
		}
	}
	return false
}

func pageUIMode(doc *discovery.Document, page discovery.NavItem) string {
	if strings.TrimSpace(page.UIMode) != "" {
		return page.UIMode
	}
	return doc.EffectiveUIMode()
}

func normalizeNavPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(path, "/")
}

func isBrowserDocument(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if hasSecFetchHeaders(r) {
		if r.Header.Get("Sec-Fetch-Mode") != "navigate" {
			return false
		}
		switch r.Header.Get("Sec-Fetch-Dest") {
		case "document", "iframe":
			return true
		default:
			return false
		}
	}
	return acceptPrefersHTML(r.Header.Get("Accept"))
}

func hasSecFetchHeaders(r *http.Request) bool {
	for k := range r.Header {
		if strings.HasPrefix(strings.ToLower(k), "sec-fetch-") {
			return true
		}
	}
	return false
}

// acceptPrefersHTML reports whether Accept lists text/html ahead of JSON.
// Browser navigations send text/html; fetch/XHR callers send application/json.
func acceptPrefersHTML(accept string) bool {
	accept = strings.TrimSpace(accept)
	if accept == "" {
		return false
	}
	htmlQ, jsonQ := -1.0, -1.0
	for _, part := range strings.Split(accept, ",") {
		media, q := parseAcceptPart(part)
		switch media {
		case "text/html", "application/xhtml+xml":
			if q > htmlQ {
				htmlQ = q
			}
		case "application/json":
			if q > jsonQ {
				jsonQ = q
			}
		}
	}
	if htmlQ < 0 {
		return false
	}
	if jsonQ < 0 {
		return true
	}
	return htmlQ >= jsonQ
}

func parseAcceptPart(part string) (string, float64) {
	part = strings.TrimSpace(part)
	media := part
	q := 1.0
	if i := strings.IndexByte(part, ';'); i >= 0 {
		media = strings.TrimSpace(part[:i])
		for _, param := range strings.Split(part[i+1:], ";") {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(strings.ToLower(param), "q=") {
				if parsed, err := parseQuality(strings.TrimSpace(param[2:])); err == nil {
					q = parsed
				}
			}
		}
	}
	return strings.ToLower(media), q
}

func parseQuality(raw string) (float64, error) {
	var q float64
	_, err := fmt.Sscanf(raw, "%f", &q)
	return q, err
}

func (s *Server) shouldRedirectAppsLogin(r *http.Request) bool {
	return isBrowserDocument(r) && !s.requestHasBearer(r)
}

func (s *Server) appsReturnPath(r *http.Request) string {
	raw := ""
	if r != nil && r.URL != nil {
		raw = r.URL.RequestURI()
	}
	if raw == "" && r != nil {
		raw = r.RequestURI
	}
	return SafeReturnPath(raw)
}

func (s *Server) redirectAppsToLogin(w http.ResponseWriter, r *http.Request) {
	if s.requestHasSessionCookie(r) {
		s.Sessions.DestroySession(w, r)
	}
	ret := s.appsReturnPath(r)
	http.Redirect(w, r, s.loginRedirectURL(r, ret), http.StatusFound)
}

// frameLoginReturnPath is the top-level console URL to reopen after sign-in.
// A framed request may be the canonical /apps/ URL, so a same-origin Referer
// wins when it is a safe return path.
func (s *Server) frameLoginReturnPath(r *http.Request) string {
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		if u, err := url.Parse(ref); err == nil && u.Host == r.Host && u.User == nil {
			raw := u.RequestURI()
			if safe := SafeReturnPath(raw); safe != "/" || u.Path == "/" {
				return safe
			}
		}
	}
	return s.appsReturnPath(r)
}

// writeFrameLogin answers a framed request that needs sign-in. The page never
// includes the login form. A same-origin script sends the top window to sign-in.
func (s *Server) writeFrameLogin(w http.ResponseWriter, r *http.Request) {
	if s.requestHasSessionCookie(r) {
		s.Sessions.DestroySession(w, r)
	}
	login := s.loginRedirectURL(r, s.frameLoginReturnPath(r))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; base-uri 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = fmt.Fprintf(w, "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Sign in</title></head><body><p>Sign in to continue.</p><script src=\"/_gatedock/frame-login.js\" data-login=\"%s\"></script><noscript><a target=\"_top\" href=\"%s\">Sign in</a></noscript></body></html>", html.EscapeString(login), html.EscapeString(login))
}

// denyUnauthenticatedApps rejects a /apps/ request that has no valid session.
// Browser document navigations go to login and return afterwards. API, script,
// and token callers keep a 401.
func (s *Server) denyUnauthenticatedApps(w http.ResponseWriter, r *http.Request, requestID, parentID string, id *auth.Identity, appID, denyReason string, start time.Time) {
	if denyReason == "" {
		denyReason = store.DenyUnauthenticated
	}
	note := store.ReasonNote(denyReason, "")
	if isEmbedded(r) && !s.requestHasBearer(r) {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusUnauthorized, store.OutcomeDeny, note, start)
		s.writeFrameLogin(w, r)
		return
	}
	if s.shouldRedirectAppsLogin(r) {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusFound, store.OutcomeDeny, note, start)
		s.redirectAppsToLogin(w, r)
		return
	}
	s.auditRequest(r, requestID, parentID, id, appID, 401, store.OutcomeDeny, note, start)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

// denyAnonymous rejects an unauthenticated /apps/ request. A browser navigation
// to a Page the visitor cannot see goes to login and returns afterwards.
// Anonymous-granted paths never reach this helper.
func (s *Server) denyAnonymous(w http.ResponseWriter, r *http.Request, requestID, parentID string, id *auth.Identity, appID string, start time.Time) {
	s.denyUnauthenticatedApps(w, r, requestID, parentID, id, appID, store.DenyUnauthenticated, start)
}

func (s *Server) auditDeniedPath(r *http.Request, requestID, parentID string, id *auth.Identity, appID, need string, start time.Time) {
	s.auditRequest(r, requestID, parentID, id, appID, 403, store.OutcomeDeny, store.ReasonNote(store.DenyMissingPermission, need), start)
}

func hasAnyAppRoute(grants []iam.EffectiveGrant, appID string) bool {
	need := "/Routes/" + appID
	for _, g := range grants {
		if g.Path == "/*" || iam.MatchPath(g.Path, need) || iam.MatchPath(g.Path, need+"/x") {
			return true
		}
		if (g.Category == "Routes" || g.Category == "*") && (g.AppID == appID || g.AppID == "*") {
			return true
		}
	}
	return false
}

func (s *Server) lookupDockedApp(r *http.Request, appID string) (*store.DockedApp, error) {
	app, err := s.Store.GetDockedApp(r.Context(), appID)
	if err == nil {
		return app, nil
	}
	if snap := s.snapshot(); snap != nil {
		if a, ok := snap.Apps[appID]; ok {
			return &a, nil
		}
	}
	return nil, err
}

// resolveAppCaller authenticates /apps/ callers without the shared requireAuth redirect.
// Requests with no session cookie and no Bearer token become the anonymous caller.
// Present but invalid credentials stay unauthenticated and do not fall through.
func (s *Server) resolveAppCaller(r *http.Request) (*auth.Identity, string) {
	id, err := s.Sessions.Resolve(r)
	if err == nil {
		return id, ""
	}
	if errors.Is(err, store.ErrTokenRevoked) {
		return nil, store.DenyTokenRevoked
	}
	if s.requestHasBearer(r) {
		return nil, store.DenyUnauthenticated
	}
	if s.requestHasSessionCookie(r) {
		return nil, store.DenySessionExpired
	}
	return s.anonymousIdentity(), ""
}

func (s *Server) requestHasCredentials(r *http.Request) bool {
	return s.requestHasBearer(r) || s.requestHasSessionCookie(r)
}

func (s *Server) requestHasBearer(r *http.Request) bool {
	authz := r.Header.Get("Authorization")
	return len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ")
}

func (s *Server) requestHasSessionCookie(r *http.Request) bool {
	name := s.Cfg.CookieName
	if name == "" {
		name = "gatedock_session"
	}
	c, err := r.Cookie(name)
	return err == nil && c.Value != ""
}

func (s *Server) anonymousIdentity() *auth.Identity {
	id := &auth.Identity{
		UserID: iam.AnonymousActorID, Username: iam.AnonymousActorName, Name: "Anonymous",
		PrincipalType: iam.AnonymousActorID, CallerType: store.CallerAnonymous,
	}
	if snap := s.snapshot(); snap != nil {
		if roleID := snap.AnonymousRoleID(); roleID != "" {
			id.Grants = snap.EffectiveGrants(roleID)
		}
	}
	return id
}

func (s *Server) auditRequest(r *http.Request, requestID, parentID string, id *auth.Identity, appID string, status int, outcome, note string, start time.Time) {
	e := &store.AuditEvent{
		RequestID: requestID, ParentRequestID: parentID,
		AppID: appID, Method: r.Method, Path: r.URL.Path,
		Status: status, Outcome: outcome,
		SourceIP:  auth.ClientIP(r),
		LatencyMS: time.Since(start).Milliseconds(), AuditNote: audit.LimitNote(note), EventType: "request",
		Channel: s.auditChannel(r, id),
	}
	e.Console = s.auditConsoleID(r, e.Channel)
	if id != nil {
		e.ActorUserID = id.UserID
		e.ActorUsername = id.Username
		e.CallerType = id.CallerType
		e.TokenID = id.TokenID
	}
	s.Audit.Record(r.Context(), e)
}
