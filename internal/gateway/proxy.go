package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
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
	req.Header.Set("X-GateDock-User", username)
	req.Header.Set("X-GateDock-User-ID", userID)
	req.Header.Set("X-GateDock-Email", email)
	req.Header.Set("X-GateDock-Name", name)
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
	token, err := s.Signer.Sign(appID, assertion.Claims{
		UserID: userID, Username: username, Email: email,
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
		s.auditRequest(r, requestID, parentID, nil, appID, 401, store.OutcomeDeny, store.ReasonNote(denyReason, ""), start)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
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
			if r.Method == http.MethodGet && isCoreAppDocument(rest) && s.Cfg.ConsoleAllowAnonymous(consoleIDFromRequest(r)) {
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
			s.auditRequest(r, requestID, parentID, id, appID, 401, store.OutcomeDeny, store.DenyUnauthenticated, start)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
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
		req.URL.Path = rest
		req.URL.RawPath = rest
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
		// Rewrite Location headers pointing at upstream host.
		if loc := resp.Header.Get("Location"); loc != "" {
			if u, err := url.Parse(loc); err == nil {
				if u.Host == target.Host || u.Host == "" {
					u.Scheme = ""
					u.Host = ""
					path := u.Path
					if !strings.HasPrefix(path, "/apps/"+appID) {
						if !strings.HasPrefix(path, "/") {
							path = "/" + path
						}
						u.Path = "/apps/" + appID + path
					}
					resp.Header.Set("Location", u.String())
				}
			}
		}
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
	return r.URL.Query().Get("embedded") == "1" || r.Header.Get("Sec-Fetch-Dest") == "iframe"
}

func isBrowserDocument(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	switch r.Header.Get("Sec-Fetch-Dest") {
	case "document", "iframe":
		return true
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// denyAnonymous rejects an unauthenticated /apps/ request. When the Console
// allows anonymous visitors, a browser navigation to a Page they cannot see
// goes to login and returns afterwards instead of showing 403.
func (s *Server) denyAnonymous(w http.ResponseWriter, r *http.Request, requestID, parentID string, id *auth.Identity, appID string, start time.Time) {
	if s.Cfg.ConsoleAllowAnonymous(consoleIDFromRequest(r)) && isBrowserDocument(r) {
		s.auditRequest(r, requestID, parentID, id, appID, http.StatusFound, store.OutcomeDeny, store.DenyUnauthenticated, start)
		http.Redirect(w, r, loginURL(r.URL.RequestURI()), http.StatusFound)
		return
	}
	s.auditRequest(r, requestID, parentID, id, appID, 401, store.OutcomeDeny, store.DenyUnauthenticated, start)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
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
	if s.requestHasCredentials(r) {
		return nil, store.DenyUnauthenticated
	}
	return s.anonymousIdentity(), ""
}

func (s *Server) requestHasCredentials(r *http.Request) bool {
	if authz := r.Header.Get("Authorization"); len(authz) > 7 && strings.EqualFold(authz[:7], "Bearer ") {
		return true
	}
	name := s.Cfg.CookieName
	if name == "" {
		name = "gatedock_session"
	}
	if c, err := r.Cookie(name); err == nil && c.Value != "" {
		return true
	}
	return false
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
	}
	if id != nil {
		e.ActorUserID = id.UserID
		e.ActorUsername = id.Username
		e.CallerType = id.CallerType
		e.TokenID = id.TokenID
	}
	s.Audit.Record(r.Context(), e)
}
