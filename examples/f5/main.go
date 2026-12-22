// Command f5 is a tiny server-rendered demo Docked App contributing Load Balancers under Networking.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strings"
)

func main() {
	addr := flag.String("listen", ":8092", "listen address")
	key := flag.String("discovery-key", "dev-secret", "App Discovery shared secret")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock", requireKey(*key, discovery))
	mux.HandleFunc("/.well-known/gatedock/permissions", requireKey(*key, permissions))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("/load-balancers", pageLBs)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "load-balancers", http.StatusFound)
	})

	log.Printf("F5 demo listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func requireKey(key string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if key != "" && r.Header.Get("X-GateDock-Discovery-Key") != key {
			http.Error(w, "forbidden", 403)
			return
		}
		next(w, r)
	}
}

func discovery(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"discoveryVersion": "0.1",
		"name":             "F5 Load Balancers",
		"version":          "0.1.0",
		"uiMode":           "server-rendered",
		"nav": []map[string]any{
			{"category": "Networking", "label": "Load Balancers", "path": "/load-balancers", "requiredPermission": "/F5/LoadBalancers/*", "order": 30, "icon": "scale"},
		},
		"routes": []map[string]any{
			{"path": "/*", "methods": []string{"GET", "POST"}, "requires": "/F5/*"},
		},
		"health":              map[string]string{"path": "/healthz"},
		"permissionsEndpoint": "/.well-known/gatedock/permissions",
	})
}

func permissions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"categories": []map[string]any{
			{"category": "Routes", "path": "/F5", "label": "F5 Routes", "children": []map[string]string{
				{"path": "/F5/*", "label": "All F5"},
				{"path": "/F5/LoadBalancers/*", "label": "Load Balancers"},
			}},
		},
	})
}

func pageLBs(w http.ResponseWriter, r *http.Request) {
	embedded := r.Header.Get("X-GateDock-Embedded") == "1"
	user := r.Header.Get("X-GateDock-User")
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"/><title>Load Balancers</title>
<style>body{margin:0;font-family:ui-sans-serif,system-ui,sans-serif;color:#0F172A;background:#f8fafc}
.chrome{background:#0F172A;color:#fff;padding:.75rem 1rem}.wrap{padding:1rem 1.25rem}
table{width:100%;border-collapse:collapse;background:#fff}th,td{padding:.5rem;border-bottom:1px solid #e2e8f0;text-align:left}
.meta{color:#64748b}</style></head><body>`)
	if !embedded {
		b.WriteString(`<div class="chrome"><strong>F5 Demo</strong><span>`)
		b.WriteString(user)
		b.WriteString(`</span></div>`)
	}
	b.WriteString(`<div class="wrap"><h1>Load Balancers</h1>
<p class="meta">Signed in as <strong>`)
	b.WriteString(user)
	b.WriteString(`</strong> via GateDock</p>
<table><thead><tr><th>Name</th><th>VIP</th><th>Pool</th><th>Status</th></tr></thead>
<tbody>
<tr><td>web-prod</td><td>10.10.1.20</td><td>web-pool-a</td><td>green</td></tr>
<tr><td>api-prod</td><td>10.10.1.21</td><td>api-pool-a</td><td>green</td></tr>
</tbody></table></div></body></html>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
