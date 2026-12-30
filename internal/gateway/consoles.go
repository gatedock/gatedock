package gateway

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/store"
)

const consoleQueryKey = "console"
const consoleHeader = "X-GateDock-Console"

type consoleBoot struct {
	ID             string   `json:"id"`
	Prefix         string   `json:"prefix"`
	DisplayName    string   `json:"display_name"`
	AllowAnonymous bool     `json:"allow_anonymous"`
	NavAppIDs      []string `json:"nav_app_ids"`
	Builtin        bool     `json:"builtin"`
}

func bootFromConsole(c *store.WebConsole) consoleBoot {
	ids := c.NavAppIDs
	if ids == nil {
		ids = []string{}
	}
	return consoleBoot{
		ID: c.ID, Prefix: c.Prefix, DisplayName: c.DisplayName,
		AllowAnonymous: c.AllowAnonymous, NavAppIDs: ids, Builtin: c.Builtin,
	}
}

func (s *Server) listConsoles(r *http.Request) []store.WebConsole {
	if s.Store == nil {
		return nil
	}
	list, err := s.Store.ListWebConsoles(r.Context())
	if err != nil {
		return nil
	}
	return list
}

func (s *Server) defaultConsole(r *http.Request) *store.WebConsole {
	if s.Store == nil {
		return fallbackDefaultConsole()
	}
	if c, err := s.Store.GetWebConsole(r.Context(), store.DefaultWebConsoleID); err == nil && c != nil {
		return c
	}
	if c, err := s.Store.GetWebConsoleByPrefix(r.Context(), "/"); err == nil && c != nil {
		return c
	}
	return fallbackDefaultConsole()
}

func fallbackDefaultConsole() *store.WebConsole {
	return &store.WebConsole{
		ID: store.DefaultWebConsoleID, DisplayName: "GateDock Console",
		Prefix: "/", Enabled: true, Builtin: true, NavAppIDs: []string{},
	}
}

// consoleForPath returns the enabled Console that owns path.
// Longer prefixes win. If nothing claims "/", the built-in Console is used.
func (s *Server) consoleForPath(r *http.Request, path string) *store.WebConsole {
	if path == "" {
		path = "/"
	}
	var best *store.WebConsole
	for _, c := range s.listConsoles(r) {
		if !c.Enabled {
			continue
		}
		if !ConsolePrefixMatches(c.Prefix, path) {
			continue
		}
		if best == nil || len(c.Prefix) > len(best.Prefix) {
			cp := c
			best = &cp
		}
	}
	if best != nil {
		return best
	}
	// Keep the built-in Console reachable at / when no enabled Console claims that prefix.
	if s.consoleAtPrefix(r, "/") == nil {
		def := s.defaultConsole(r)
		if def != nil && def.Enabled {
			return def
		}
	}
	return nil
}

func (s *Server) consoleAtPrefix(r *http.Request, prefix string) *store.WebConsole {
	prefix = NormalizeConsolePrefix(prefix)
	for _, c := range s.listConsoles(r) {
		if c.Enabled && NormalizeConsolePrefix(c.Prefix) == prefix {
			cp := c
			return &cp
		}
	}
	return nil
}

func (s *Server) consoleFromRequest(r *http.Request) *store.WebConsole {
	if r == nil {
		return fallbackDefaultConsole()
	}
	if id := strings.TrimSpace(r.Header.Get(consoleHeader)); id != "" {
		if c, err := s.Store.GetWebConsole(r.Context(), id); err == nil && c != nil && c.Enabled {
			return c
		}
	}
	if id := strings.TrimSpace(r.URL.Query().Get(consoleQueryKey)); id != "" {
		if c, err := s.Store.GetWebConsole(r.Context(), id); err == nil && c != nil && c.Enabled {
			return c
		}
	}
	if prefix := strings.TrimSpace(r.URL.Query().Get("prefix")); prefix != "" {
		if c := s.consoleForPath(r, NormalizeConsolePrefix(prefix)); c != nil {
			return c
		}
	}
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		if u, err := url.Parse(ref); err == nil && u.Path != "" {
			if c := s.consoleForPath(r, u.Path); c != nil {
				return c
			}
		}
	}
	if c := s.consoleAtPrefix(r, "/"); c != nil {
		return c
	}
	return s.defaultConsole(r)
}

func (s *Server) consoleAllowAnonymous(r *http.Request) bool {
	c := s.consoleFromRequest(r)
	return c != nil && c.Enabled && c.AllowAnonymous
}

func (s *Server) rootConsoleAllowAnonymous(r *http.Request) bool {
	c := s.consoleAtPrefix(r, "/")
	if c == nil {
		c = s.defaultConsole(r)
	}
	return c != nil && c.Enabled && c.AllowAnonymous
}

func (s *Server) handleConsoleMeta(w http.ResponseWriter, r *http.Request) {
	c := s.consoleFromRequest(r)
	if c == nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	writeJSON(w, bootFromConsole(c))
}

func (s *Server) serveConsoleStatic(w http.ResponseWriter, r *http.Request) bool {
	if s.Console == nil {
		return false
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "index.html" {
		return false
	}
	f, err := s.Console.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || stat.IsDir() {
		return false
	}
	seeker, ok := f.(io.ReadSeeker)
	if !ok {
		return false
	}
	http.ServeContent(w, r, path, stat.ModTime(), seeker)
	return true
}

func (s *Server) authorizeConsoleDocument(w http.ResponseWriter, r *http.Request, c *store.WebConsole) bool {
	if _, err := s.Sessions.Resolve(r); err == nil {
		return true
	}
	if c != nil && c.AllowAnonymous && !s.requestHasCredentials(r) {
		return true
	}
	if !isBrowserDocument(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	http.Redirect(w, r, s.loginRedirectURL(r, r.URL.RequestURI()), http.StatusFound)
	return false
}

func (s *Server) serveMatchedConsole(w http.ResponseWriter, r *http.Request, c *store.WebConsole) {
	if c == nil || !c.Enabled {
		http.NotFound(w, r)
		return
	}
	if !s.authorizeConsoleDocument(w, r, c) {
		return
	}
	s.writeConsoleDocument(w, r, c)
}

func (s *Server) writeConsoleDocument(w http.ResponseWriter, r *http.Request, c *store.WebConsole) {
	if strings.TrimSpace(c.Entrypoint) == "" {
		s.writeBuiltinConsoleHTML(w, r, c)
		return
	}
	s.writeBootstrapHTML(w, c)
}

func (s *Server) writeBuiltinConsoleHTML(w http.ResponseWriter, r *http.Request, c *store.WebConsole) {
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
	raw, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "console not embedded", 500)
		return
	}
	htmlDoc := injectConsoleBoot(string(raw), c)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.WriteString(w, htmlDoc)
}

func (s *Server) writeBootstrapHTML(w http.ResponseWriter, c *store.WebConsole) {
	boot, _ := json.Marshal(bootFromConsole(c))
	title := html.EscapeString(c.DisplayName)
	if title == "" {
		title = "GateDock Console"
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\" />\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />\n")
	b.WriteString("<title>" + title + "</title>\n")
	if css := strings.TrimSpace(c.CSS); css != "" {
		b.WriteString("<link rel=\"stylesheet\" href=\"" + html.EscapeString(css) + "\" />\n")
	}
	b.WriteString("<script>window.__GATEDOCK_CONSOLE__=")
	b.Write(boot)
	b.WriteString(";</script>\n")
	b.WriteString("<script type=\"module\" src=\"" + html.EscapeString(c.Entrypoint) + "\"></script>\n")
	b.WriteString("</head>\n<body>\n<div id=\"root\"></div>\n</body>\n</html>\n")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.WriteString(w, b.String())
}

func injectConsoleBoot(doc string, c *store.WebConsole) string {
	boot, _ := json.Marshal(bootFromConsole(c))
	script := "<script>window.__GATEDOCK_CONSOLE__=" + string(boot) + ";</script>"
	if c.DisplayName != "" {
		title := "<title>" + html.EscapeString(c.DisplayName) + "</title>"
		if i := strings.Index(strings.ToLower(doc), "<title>"); i >= 0 {
			if j := strings.Index(strings.ToLower(doc[i:]), "</title>"); j >= 0 {
				doc = doc[:i] + title + doc[i+j+len("</title>"):]
			}
		}
	}
	if css := strings.TrimSpace(c.CSS); css != "" {
		link := "<link rel=\"stylesheet\" href=\"" + html.EscapeString(css) + "\" />"
		if strings.Contains(doc, "</head>") {
			doc = strings.Replace(doc, "</head>", link+"</head>", 1)
		} else {
			doc = link + doc
		}
	}
	if strings.Contains(doc, "</head>") {
		return strings.Replace(doc, "</head>", script+"</head>", 1)
	}
	return script + doc
}

func filterNavByConsole(items []discovery.MergedNavItem, c *store.WebConsole) []discovery.MergedNavItem {
	if c == nil || len(c.NavAppIDs) == 0 {
		return items
	}
	allow := map[string]bool{}
	for _, id := range c.NavAppIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			allow[id] = true
		}
	}
	if len(allow) == 0 {
		return items
	}
	out := make([]discovery.MergedNavItem, 0, len(items))
	for _, it := range items {
		if allow[it.AppID] {
			out = append(out, it)
		}
	}
	return out
}

func (s *Server) prefixTaken(r *http.Request, prefix, exceptID string) error {
	prefix = NormalizeConsolePrefix(prefix)
	for _, c := range s.listConsoles(r) {
		if c.ID == exceptID {
			continue
		}
		if ConsolePrefixesOverlap(prefix, c.Prefix) {
			return fmt.Errorf("prefix %s overlaps console %s (%s)", prefix, c.ID, c.Prefix)
		}
	}
	return nil
}
