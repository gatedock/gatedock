// Command calc-react serves the React Calculator Docked App
// (federated ESM entry + POST /api/add + App Discovery).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	addr := flag.String("listen", ":8091", "listen address")
	key := flag.String("discovery-key", "dev-secret", "App Discovery shared secret")
	static := flag.String("static", "dist", "directory of built React assets")
	flag.Parse()

	abs, err := filepath.Abs(*static)
	if err != nil {
		log.Fatal(err)
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		log.Fatalf("static dir %s not found; build the React app first (npm run build)", abs)
	}

	app := &server{key: *key, static: abs}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock", app.requireKey(app.discovery))
	mux.HandleFunc("/.well-known/gatedock/permissions", app.requireKey(app.permissions))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/add", app.add)
	mux.Handle("/", http.FileServer(http.Dir(abs)))

	log.Printf("React Calculator listening on %s (static %s)", *addr, abs)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

type server struct {
	key    string
	static string
}

func (s *server) requireKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.key != "" && r.Header.Get("X-GateDock-Discovery-Key") != s.key {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (s *server) discovery(w http.ResponseWriter, r *http.Request) {
	// Default: same-origin Gateway path. For Vite HMR, set GATEDOCK_FEDERATED_ENTRY
	// to an absolute URL (e.g. http://localhost:5174/src/gatedock-entry.tsx) so the
	// Console loads the entry from the calc-react Vite server directly.
	entry := strings.TrimSpace(os.Getenv("GATEDOCK_FEDERATED_ENTRY"))
	if entry == "" {
		entry = "/ui/calc-react.js"
	}
	writeJSON(w, map[string]any{
		"discoveryVersion": "0.1",
		"name":             "React Calculator",
		"version":          "0.1.0",
		"uiMode":           "federated",
		"entry":            entry,
		"nav": []map[string]any{
			{
				"category":           "Calculators",
				"label":              "React Calculator",
				"path":               "/",
				"requiredPermission": "/Calc/*",
				"order":              10,
				"icon":               "calculator",
			},
		},
		"routes": []map[string]any{
			{"path": "/api/*", "methods": []string{"GET", "POST"}, "requires": "/Calc/*", "scripts": true},
			{"path": "/ui/*", "methods": []string{"GET"}, "requires": "/Calc/*"},
			{"path": "/*", "methods": []string{"GET"}, "requires": "/Calc/*"},
		},
		"health":              map[string]string{"path": "/healthz"},
		"permissionsEndpoint": "/.well-known/gatedock/permissions",
		"presetRoles": []map[string]any{
			{"name": "Calc_User", "label": "Calculator User", "permissions": []string{"/Calc/*"}},
		},
		"dependencies": []any{},
	})
}

func (s *server) permissions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"categories": []map[string]any{
			{
				"category": "Routes", "path": "/Calc", "label": "Calculator Routes",
				"children": []map[string]string{
					{"path": "/Calc/*", "label": "All calculator routes"},
				},
			},
		},
	})
}

func (s *server) add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		A *float64 `json:"a"`
		B *float64 `json:"b"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.A == nil || body.B == nil {
		writeErr(w, http.StatusBadRequest, "a and b must be numbers")
		return
	}
	sum := *body.A + *body.B
	user := r.Header.Get("X-GateDock-User")
	w.Header().Set("X-GateDock-Audit-Note", fmt.Sprintf("added %g + %g = %g", *body.A, *body.B, sum))
	writeJSON(w, map[string]any{
		"a": *body.A, "b": *body.B, "sum": sum, "user": user,
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
