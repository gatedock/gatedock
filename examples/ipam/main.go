// Command ipam is a server-rendered demo Docked App (IP Address Management).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

func main() {
	addr := flag.String("listen", ":8091", "listen address")
	gateway := flag.String("gateway", "http://localhost:8080", "GateDock public URL for IAM API")
	key := flag.String("discovery-key", "dev-secret", "App Discovery shared secret")
	flag.Parse()

	app := &IPAM{Gateway: *gateway, Key: *key}
	app.seed()

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock", app.requireKey(app.discovery))
	mux.HandleFunc("/.well-known/gatedock/permissions", app.requireKey(app.permissions))
	mux.HandleFunc("/.well-known/gatedock/permissions/Subnets", app.requireKey(app.subnetChildren))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("/networks", app.pageNetworks)
	mux.HandleFunc("/mac-pools", app.pageMACPools)
	mux.HandleFunc("/api/networks", app.apiNetworks)
	mux.HandleFunc("/api/allocate", app.apiAllocate)
	mux.HandleFunc("/", app.pageHome)

	log.Printf("IPAM demo listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

type IPAM struct {
	Gateway string
	Key     string
	mu      sync.Mutex
	nets    []Network
}

type Network struct {
	CIDR  string `json:"cidr"`
	Name  string `json:"name"`
	Used  int    `json:"used"`
	Total int    `json:"total"`
}

func (a *IPAM) seed() {
	a.nets = []Network{
		{CIDR: "10.192.64.0/24", Name: "DMZ Web", Used: 12, Total: 254},
		{CIDR: "10.192.65.0/24", Name: "App Tier", Used: 40, Total: 254},
		{CIDR: "10.50.0.0/16", Name: "Campus Wi‑Fi", Used: 1200, Total: 65534},
	}
}

func (a *IPAM) requireKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.Key != "" && r.Header.Get("X-GateDock-Discovery-Key") != a.Key {
			http.Error(w, "forbidden", 403)
			return
		}
		next(w, r)
	}
}

func (a *IPAM) discovery(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"discoveryVersion": "0.1",
		"name":             "IP Address Management",
		"version":          "0.1.0",
		"uiMode":           "server-rendered",
		"nav": []map[string]any{
			{"category": "Networking", "label": "IP Networks", "path": "/networks", "requiredPermission": "/IPAM/Networks/*", "order": 10, "icon": "network"},
			{"category": "Networking", "label": "MAC Registration Pools", "path": "/mac-pools", "requiredPermission": "/IPAM/MACPools/*", "order": 20},
		},
		"routes": []map[string]any{
			{"path": "/networks*", "methods": []string{"GET"}, "requires": "/IPAM/Networks/*"},
			{"path": "/mac-pools*", "methods": []string{"GET"}, "requires": "/IPAM/MACPools/*"},
			{"path": "/api/*", "methods": []string{"GET", "POST"}, "requires": "/IPAM/*", "scripts": true},
			{"path": "/", "methods": []string{"GET"}, "requires": "/IPAM/*"},
		},
		"health":              map[string]string{"path": "/healthz"},
		"permissionsEndpoint": "/.well-known/gatedock/permissions",
		"presetRoles": []map[string]any{
			{"name": "IPAM_Admin", "label": "IPAM Administrator", "permissions": []string{"/*"}},
			{"name": "IPAM_Viewer", "label": "IPAM Read-Only", "permissions": []string{"/IPAM/Networks/*", "/IPAM/MACPools/*"}},
		},
		"dependencies": []any{},
	})
}

func (a *IPAM) permissions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"categories": []map[string]any{
			{
				"category": "Routes", "path": "/IPAM", "label": "IPAM Routes",
				"children": []map[string]string{
					{"path": "/IPAM/*", "label": "All IPAM"},
					{"path": "/IPAM/Networks/*", "label": "Networks"},
					{"path": "/IPAM/MACPools/*", "label": "MAC Pools"},
				},
			},
			{
				"category": "Subnets", "path": "/Subnets", "label": "Subnets", "dynamic": true,
				"childrenEndpoint": "/.well-known/gatedock/permissions/Subnets",
			},
		},
	})
}

func (a *IPAM) subnetChildren(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var nodes []map[string]string
	for _, n := range a.nets {
		nodes = append(nodes, map[string]string{
			"path":  "/Subnets/" + n.CIDR,
			"label": n.Name + " (" + n.CIDR + ")",
		})
	}
	writeJSON(w, nodes)
}

func (a *IPAM) pageHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a.render(w, r, "IPAM Home", `<p>Welcome to the IPAM demo Docked App.</p>
<p><a href="networks">IP Networks</a> · <a href="mac-pools">MAC Registration Pools</a></p>`)
}

func (a *IPAM) pageNetworks(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-GateDock-User")
	grantsNote := a.fetchGrantsNote(r)
	a.mu.Lock()
	defer a.mu.Unlock()
	var rows strings.Builder
	for _, n := range a.nets {
		rows.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%d / %d</td></tr>", n.Name, n.CIDR, n.Used, n.Total))
	}
	body := fmt.Sprintf(`<p class="meta">Signed in via GateDock as <strong>%s</strong></p>
<p class="meta">%s</p>
<table><thead><tr><th>Name</th><th>CIDR</th><th>Usage</th></tr></thead><tbody>%s</tbody></table>
<form method="POST" action="api/allocate" onsubmit="return allocate(event)">
  <label>Allocate next IP in <select id="cidr">%s</select></label>
  <button type="submit">Allocate</button>
  <pre id="out"></pre>
</form>
<script>
async function allocate(ev){
  ev.preventDefault();
  const cidr=document.getElementById('cidr').value;
  const res=await fetch('api/allocate',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({cidr})});
  const j=await res.json();
  document.getElementById('out').textContent=JSON.stringify(j,null,2);
  return false;
}
</script>`, user, grantsNote, rows.String(), func() string {
		var o strings.Builder
		for _, n := range a.nets {
			o.WriteString(fmt.Sprintf(`<option value="%s">%s</option>`, n.CIDR, n.CIDR))
		}
		return o.String()
	}())
	a.render(w, r, "IP Networks", body)
}

func (a *IPAM) pageMACPools(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "MAC Registration Pools", `<table><thead><tr><th>Pool</th><th>Prefix</th><th>Available</th></tr></thead>
<tbody>
<tr><td>Printers</td><td>00:1A:2B</td><td>180</td></tr>
<tr><td>IoT Sensors</td><td>DC:A6:32</td><td>940</td></tr>
</tbody></table>`)
}

func (a *IPAM) apiNetworks(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-GateDock-User") == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	writeJSON(w, a.nets)
}

func (a *IPAM) apiAllocate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	if r.Header.Get("X-GateDock-User") == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	var body struct {
		CIDR string `json:"cidr"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.nets {
		if a.nets[i].CIDR == body.CIDR {
			a.nets[i].Used++
			ip := fmt.Sprintf("%s.%d", strings.TrimSuffix(strings.Split(body.CIDR, "/")[0], ".0"), 10+a.nets[i].Used)
			// simplistic demo IP
			parts := strings.Split(strings.Split(body.CIDR, "/")[0], ".")
			if len(parts) == 4 {
				ip = fmt.Sprintf("%s.%s.%s.%d", parts[0], parts[1], parts[2], (a.nets[i].Used%250)+1)
			}
			note := fmt.Sprintf("Allocated %s from %s to demo-host", ip, body.CIDR)
			w.Header().Set("X-GateDock-Audit-Note", note)
			writeJSON(w, map[string]any{"ip": ip, "cidr": body.CIDR, "note": note})
			return
		}
	}
	http.Error(w, "unknown cidr", 404)
}

func (a *IPAM) fetchGrantsNote(r *http.Request) string {
	uid := r.Header.Get("X-GateDock-User-ID")
	if uid == "" || a.Gateway == "" {
		return "IAM grants: (not queried)"
	}
	// Demo: Docked Apps would use a service token; here we show the concept via internal note.
	// In docker-compose the app can call the IAM API with a service token.
	_ = uid
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(a.Gateway, "/")+"/api/iam/users/me/grants?app=ipam&category=Subnets", nil)
	if err != nil {
		return "IAM grants: error"
	}
	// Forward assertion if present for demo visibility only — real apps use service auth.
	if as := r.Header.Get("X-GateDock-Assertion"); as != "" {
		req.Header.Set("X-GateDock-Assertion", as)
	}
	// Without a service token this may 401; that's fine for the demo page.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "IAM grants: gateway unreachable (expected without service token)"
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Sprintf("Fine-grained Subnets grants via IAM API: HTTP %d (configure a service token for live queries)", resp.StatusCode)
	}
	return "Fine-grained Subnets grants: " + string(b)
}

func (a *IPAM) render(w http.ResponseWriter, r *http.Request, title, body string) {
	embedded := r.Header.Get("X-GateDock-Embedded") == "1"
	user := r.Header.Get("X-GateDock-User")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"/><title>`)
	b.WriteString(title)
	b.WriteString(`</title><style>
:root{--slate:#0F172A;--sky:#0EA5E9}body{margin:0;font-family:ui-sans-serif,system-ui,sans-serif;color:var(--slate);background:#f8fafc}
.chrome{background:var(--slate);color:#fff;padding:.75rem 1rem;display:flex;justify-content:space-between}
.wrap{padding:1rem 1.25rem}table{border-collapse:collapse;width:100%;background:#fff}
th,td{border-bottom:1px solid #e2e8f0;padding:.5rem;text-align:left}th{font-size:.75rem;color:#64748b;text-transform:uppercase}
.meta{color:#64748b;font-size:.9rem}button{background:var(--sky);color:#fff;border:0;padding:.4rem .75rem;border-radius:6px;font-weight:600;cursor:pointer}
</style></head><body>`)
	if !embedded {
		b.WriteString(`<div class="chrome"><strong>IPAM Demo</strong><span>`)
		b.WriteString(user)
		b.WriteString(`</span></div>`)
	}
	b.WriteString(`<div class="wrap"><h1>`)
	b.WriteString(title)
	b.WriteString(`</h1>`)
	b.WriteString(body)
	b.WriteString(`</div></body></html>`)
	_, _ = w.Write([]byte(b.String()))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
