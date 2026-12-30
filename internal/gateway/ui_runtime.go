package gateway

import (
	"io"
	"net/http"
	"path"
	"strings"
)

func (s *Server) handleConsoleUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.UIRuntime == nil {
		http.NotFound(w, r)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/console/ui/")
	switch {
	case name == "v1/gatedock-ui.js":
		s.serveUIRuntimeFile(w, r, "gatedock-ui.js", "text/javascript; charset=utf-8")
	case strings.HasPrefix(name, "gatedock-ui-") && strings.HasSuffix(name, ".tgz") && !strings.Contains(name, "/"):
		s.serveUIRuntimeFile(w, r, path.Base(name), "application/gzip")
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) serveUIRuntimeFile(w http.ResponseWriter, r *http.Request, name, contentType string) {
	f, err := s.UIRuntime.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || stat.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if rs, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, name, stat.ModTime(), rs)
		return
	}
	_, _ = io.Copy(w, f)
}
