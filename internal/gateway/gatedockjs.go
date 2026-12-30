package gateway

import (
	_ "embed"
	"net/http"
)

//go:embed static/gatedock.js
var gatedockJS []byte

//go:embed static/frame-login.js
var frameLoginJS []byte

// handleGateDockJS serves the opt-in helper that server-rendered Docked Apps
// load with a script tag. The Gateway does not inject this file into responses.
func (s *Server) handleGateDockJS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(gatedockJS)
}

// handleFrameLoginJS serves the framed sign-in bounce script.
func (s *Server) handleFrameLoginJS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(frameLoginJS)
}
