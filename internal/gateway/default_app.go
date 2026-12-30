package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// directFileExtensions are obvious non-HTML suffixes. A top-level GET for one of
// these always returns the Default Docked App response without the Web Console frame. Keep this list in one place.
var directFileExtensions = []string{
	".pdf", ".csv", ".zip", ".xlsx", ".xls", ".docx", ".doc", ".pptx", ".ppt",
	".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".webp", ".bmp",
	".css", ".js", ".mjs", ".map", ".json", ".xml", ".txt", ".md",
	".woff", ".woff2", ".ttf", ".eot", ".otf",
	".mp3", ".mp4", ".webm", ".wasm",
}

// serveDefaultAppIfNeeded handles a prefix path for the Web Console's Default Docked App.
// Web Console bootstrap, <prefix>/apps/..., and Web Consoles with no Default Docked App stay on the Web Console.
func (s *Server) serveDefaultAppIfNeeded(w http.ResponseWriter, r *http.Request, c *store.WebConsole) bool {
	if c == nil || !c.Enabled || strings.TrimSpace(c.DefaultApp) == "" {
		return false
	}
	if !isDefaultAppPath(c.Prefix, r.URL.Path) {
		return false
	}
	if serveDefaultAppChrome(r, c) {
		if !s.allowDefaultAppChrome(w, r, c) {
			return true
		}
		s.serveMatchedConsole(w, r, c)
		return true
	}
	s.proxyDefaultApp(w, r, c)
	return true
}

// isDefaultAppPath reports whether path is under the Web Console prefix and is neither
// the Web Console bootstrap nor a <prefix>/apps/... Page URL.
func isDefaultAppPath(prefix, path string) bool {
	prefix = NormalizeConsolePrefix(prefix)
	if path == "" {
		path = "/"
	}
	if !ConsolePrefixMatches(prefix, path) {
		return false
	}
	if prefix == "/" {
		if path == "/" {
			return false
		}
	} else if path == prefix || path == prefix+"/" {
		return false
	}
	rest := path
	if prefix != "/" {
		rest = strings.TrimPrefix(path, prefix)
		if rest == "" {
			rest = "/"
		}
	}
	if rest == "/apps" || strings.HasPrefix(rest, "/apps/") {
		return false
	}
	return true
}

// defaultAppRelativePath is the path relative to the Web Console prefix, used for grants.
func defaultAppRelativePath(prefix, path string) string {
	prefix = NormalizeConsolePrefix(prefix)
	if path == "" {
		path = "/"
	}
	if prefix == "/" {
		if !strings.HasPrefix(path, "/") {
			return "/" + path
		}
		return path
	}
	if path == prefix {
		return "/"
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" {
		return "/"
	}
	if !strings.HasPrefix(rest, "/") {
		rest = "/" + rest
	}
	return rest
}

// serveDefaultAppChrome reports whether a Default Docked App request should return Web Console HTML.
// Only a top-level GET/HEAD with Sec-Fetch-Dest: document does, unless the path is
// an obvious non-HTML file or matches direct_paths.
func serveDefaultAppChrome(r *http.Request, c *store.WebConsole) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if r.Header.Get("Sec-Fetch-Dest") != "document" {
		return false
	}
	if hasDirectFileExtension(r.URL.Path) {
		return false
	}
	rel := defaultAppRelativePath(c.Prefix, r.URL.Path)
	if matchDirectPaths(c.DirectPaths, r.URL.Path, rel) {
		return false
	}
	return true
}

func hasDirectFileExtension(p string) bool {
	base := path.Base(p)
	lower := strings.ToLower(base)
	for _, ext := range directFileExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func matchDirectPaths(patterns []string, full, rel string) bool {
	for _, pattern := range patterns {
		if matchDirectPattern(pattern, full) || matchDirectPattern(pattern, rel) {
			return true
		}
	}
	return false
}

func matchDirectPattern(pattern, candidate string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" || candidate == "" {
		return false
	}
	if pattern == candidate {
		return true
	}
	if ok, err := path.Match(pattern, candidate); err == nil && ok {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		if candidate == prefix || strings.HasPrefix(candidate, prefix+"/") {
			return true
		}
	}
	if !strings.HasPrefix(pattern, "/") {
		if ok, err := path.Match(pattern, path.Base(candidate)); err == nil && ok {
			return true
		}
	}
	return false
}

// allowDefaultAppChrome reports whether a top-level Default Docked App document
// may render Web Console chrome. An anonymous visitor who cannot open the path
// is sent to sign-in. A signed-in visitor who lacks the grant still gets chrome,
// and the framed request shows the 403.
func (s *Server) allowDefaultAppChrome(w http.ResponseWriter, r *http.Request, c *store.WebConsole) bool {
	start := time.Now()
	requestID := iam.NewID()
	parentID := r.Header.Get("X-GateDock-Request-ID")
	appID := strings.TrimSpace(c.DefaultApp)
	need := routeGrantPath(appID, defaultAppRelativePath(c.Prefix, r.URL.Path))

	s.refreshPolicyIfChanged(r.Context())
	id, denyReason := s.resolveAppCaller(r)
	if id == nil {
		s.denyUnauthenticatedApps(w, r, requestID, parentID, nil, appID, denyReason, start)
		return false
	}
	if iam.IsAnonymousCaller(id.CallerType) && !s.identityAllows(id, need) {
		s.denyAnonymous(w, r, requestID, parentID, id, appID, start)
		return false
	}
	return true
}

func (s *Server) proxyDefaultApp(w http.ResponseWriter, r *http.Request, c *store.WebConsole) {
	start := time.Now()
	requestID := iam.NewID()
	parentID := r.Header.Get("X-GateDock-Request-ID")
	appID := strings.TrimSpace(c.DefaultApp)
	rel := defaultAppRelativePath(c.Prefix, r.URL.Path)
	need := routeGrantPath(appID, rel)

	s.refreshPolicyIfChanged(r.Context())
	id, denyReason := s.resolveAppCaller(r)
	if id == nil {
		s.denyUnauthenticatedApps(w, r, requestID, parentID, nil, appID, denyReason, start)
		return
	}
	r = r.WithContext(auth.WithIdentity(r.Context(), id))
	anon := iam.IsAnonymousCaller(id.CallerType)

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
	fullPath := r.URL.Path
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		setJoinedUpstreamPath(req, target, fullPath)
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
		rewriteProxyResponse(resp, target, NormalizeConsolePrefix(c.Prefix), proxyMapDefaultApp)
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
