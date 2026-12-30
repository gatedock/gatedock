package gateway

import (
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

// auditChannel derives how a request reached the Gateway from facts the
// Gateway already validated. It ignores Referer and other client channel hints.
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
	if consoleID := s.browserConsoleID(r, path); consoleID != "" {
		return store.ConsoleChannel(consoleID)
	}
	return store.ChannelWeb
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

func (s *Server) browserConsoleID(r *http.Request, path string) string {
	if path == "" {
		path = "/"
	}
	if isConsoleQueryPath(path) {
		c, err := s.resolveConsoleQuery(r)
		if err != nil || c == nil {
			return ""
		}
		return c.ID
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

func isConsoleQueryPath(path string) bool {
	switch path {
	case "/api/console", "/api/console/me", "/api/console/nav", "/api/console/pins",
		"/api/me", "/api/me/preferences":
		return true
	default:
		return strings.HasPrefix(path, "/api/console/")
	}
}

// channelForLoginReturn maps a Gateway-validated login return path onto a console channel.
func (s *Server) channelForLoginReturn(returnPath string) string {
	path := strings.TrimSpace(returnPath)
	if path == "" {
		return store.ChannelWeb
	}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	if path == "" {
		path = "/"
	}
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return store.ChannelWeb
	}
	if consoleID := s.browserConsoleID(req, path); consoleID != "" {
		return store.ConsoleChannel(consoleID)
	}
	return store.ChannelWeb
}
