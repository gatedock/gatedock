package gateway

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

// auditChannel derives how a request reached the Gateway from facts the
// Gateway already validated. Channel values are web, api, app, mcp, or system.
func (s *Server) auditChannel(r *http.Request, id *auth.Identity) string {
	if r == nil {
		return store.ChannelSystem
	}
	path := auditRequestPath(r)
	if path == "/mcp" || strings.HasPrefix(path, "/mcp/") {
		return store.ChannelMCP
	}
	if id != nil {
		switch id.CallerType {
		case store.CallerApp:
			return store.ChannelApp
		case store.CallerPAT, store.CallerService:
			return store.ChannelAPI
		}
	}
	if s.requestHasBearer(r) {
		return store.ChannelAPI
	}
	return store.ChannelWeb
}

// auditConsoleID records a best-effort Web Console for web-channel requests.
// Non-web channels leave the field empty. Referer is trusted here on purpose:
// this field is informational only, and nothing authorizes on it.
func (s *Server) auditConsoleID(r *http.Request, channel string) string {
	if channel != store.ChannelWeb {
		return ""
	}
	if r == nil {
		return store.ConsoleDirect
	}
	path := auditRequestPath(r)
	if consoleID := s.browserConsoleID(r, path); consoleID != "" {
		return consoleID
	}
	if consoleID := s.refererConsoleID(r); consoleID != "" {
		return consoleID
	}
	return store.ConsoleDirect
}

func auditRequestPath(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	if r.RequestURI != "" {
		raw := r.RequestURI
		if i := strings.IndexByte(raw, '?'); i >= 0 {
			raw = raw[:i]
		}
		if strings.HasPrefix(raw, "/") {
			return raw
		}
	}
	if r.URL.Path != "" {
		return r.URL.Path
	}
	return "/"
}

// browserConsoleID returns the enabled Web Console whose prefix matches path.
// Root '/' matches only the console bootstrap and Default Docked App paths.
func (s *Server) browserConsoleID(r *http.Request, path string) string {
	if path == "" {
		path = "/"
	}
	c := s.consoleForPath(r, path)
	if c == nil || !c.Enabled {
		return ""
	}
	prefix := NormalizeConsolePrefix(c.Prefix)
	if prefix != "/" && ConsolePrefixMatches(prefix, path) {
		return c.ID
	}
	if prefix == "/" {
		if path == "/" {
			return c.ID
		}
		if isDefaultAppPath("/", path) {
			return c.ID
		}
	}
	return ""
}

// refererConsoleID matches a same-origin Referer path to an enabled Web Console.
// Host must equal r.Host. Cross-origin or unparsable Referer values are ignored.
func (s *Server) refererConsoleID(r *http.Request) string {
	if r == nil {
		return ""
	}
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" || u.Host != r.Host || u.User != nil {
		return ""
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	return s.browserConsoleID(r, path)
}

// consoleForLoginReturn maps a Gateway-validated login return path onto a
// Web Console id, or direct when the path does not match a console.
func (s *Server) consoleForLoginReturn(returnPath string) string {
	path := strings.TrimSpace(returnPath)
	if path == "" {
		return store.ConsoleDirect
	}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	if path == "" {
		path = "/"
	}
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return store.ConsoleDirect
	}
	if consoleID := s.browserConsoleID(req, path); consoleID != "" {
		return consoleID
	}
	return store.ConsoleDirect
}
