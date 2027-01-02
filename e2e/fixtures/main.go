// Command fixture is a self-contained Docked App used only by Playwright E2E.
// One binary serves all three UI Modes; no npm build or PHP runtime is required.
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/assertion"
)

func main() {
	mode := flag.String("mode", "mounted", "UI Mode: mounted, server-rendered, or api-only")
	addr := flag.String("listen", ":8091", "listen address")
	appID := flag.String("app-id", "", "Docked App ID")
	audience := flag.String("audience", "", "Registered base URL used in assertion aud")
	issuers := flag.String("issuers", "http://localhost:8080,http://localhost:8081", "Comma-separated trusted Gateway issuers")
	provides := flag.String("provides", "", "Comma-separated capability types this fixture provides")
	requires := flag.String("requires", "", "Comma-separated capability types this fixture hard-requires")
	flag.Parse()

	app := &fixture{
		mode:     *mode,
		appID:    *appID,
		audience: assertion.NormalizeBaseURL(*audience),
		issuers:  splitCSV(*issuers),
		provides: splitCSV(*provides),
		requires: splitCSV(*requires),
		jwks:     map[string]cachedJWKS{},
	}
	if err := app.validate(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", app.requireDiscovery(app.metadata))
	mux.HandleFunc("/gatedock-metadata.php", app.requireDiscovery(app.metadata))
	mux.HandleFunc("/gatedock-metadata-bad.json", app.requireDiscovery(app.badMetadata))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	switch app.mode {
	case "mounted":
		mux.HandleFunc("/ui/fixture-mounted.js", app.mountedJS)
		mux.HandleFunc("/ui/fixture-other.js", app.otherModuleJS)
		mux.HandleFunc("/ui/ops-console.js", app.opsConsoleJS)
		mux.HandleFunc("/api/add", app.addJSON)
	case "server-rendered":
		mux.HandleFunc("/", app.ssr)
	case "api-only":
		mux.HandleFunc("/openapi.json", app.openapi)
		mux.HandleFunc("/api/add", app.addAPI)
	}

	log.Printf("E2E fixture %s listening on %s", app.mode, *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

type cachedJWKS struct {
	raw []byte
	at  time.Time
}

type fixture struct {
	mode     string
	appID    string
	audience string
	issuers  []string
	provides []string
	requires []string
	mu       sync.Mutex
	jwks     map[string]cachedJWKS
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, strings.TrimRight(p, "/"))
		}
	}
	return out
}

func (f *fixture) validate() error {
	switch f.mode {
	case "mounted", "server-rendered", "api-only":
		return nil
	default:
		return fmt.Errorf("unknown mode %q", f.mode)
	}
}

func (f *fixture) requireDiscovery(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f.verifyDiscovery(r); err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (f *fixture) verifyDiscovery(r *http.Request) error {
	token := r.Header.Get("X-GateDock-Assertion")
	if token == "" {
		return fmt.Errorf("missing assertion")
	}
	iss, kid, err := peekIssuerKid(token)
	if err != nil {
		return err
	}
	if !contains(f.issuers, strings.TrimRight(iss, "/")) {
		return fmt.Errorf("untrusted issuer")
	}
	jwks, err := f.jwksFor(iss, kid, false)
	if err != nil {
		return err
	}
	claims, err := verifyAudience(token, jwks, f.appID, f.audience)
	if err != nil {
		jwks, err = f.jwksFor(iss, kid, true)
		if err != nil {
			return err
		}
		claims, err = verifyAudience(token, jwks, f.appID, f.audience)
		if err != nil {
			return err
		}
	}
	if claims.CallerType != assertion.CallerGateway {
		return fmt.Errorf("gd_caller_type")
	}
	if claims.Purpose != assertion.PurposeDiscovery {
		return fmt.Errorf("gd_purpose")
	}
	return nil
}

func verifyAudience(token string, jwks []byte, appID, audience string) (*assertion.Claims, error) {
	if appID != "" {
		if claims, err := assertion.Verify(token, jwks, appID); err == nil {
			return claims, nil
		}
	}
	if audience != "" {
		return assertion.Verify(token, jwks, audience)
	}
	return nil, fmt.Errorf("audience")
}

func (f *fixture) jwksFor(iss, kid string, force bool) ([]byte, error) {
	iss = strings.TrimRight(iss, "/")
	f.mu.Lock()
	cached, ok := f.jwks[iss]
	f.mu.Unlock()
	if ok && !force && time.Since(cached.at) < 5*time.Minute && (kid == "" || jwksHasKid(cached.raw, kid)) {
		return cached.raw, nil
	}
	resp, err := http.Get(iss + "/.well-known/jwks.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jwks %s", resp.Status)
	}
	f.mu.Lock()
	f.jwks[iss] = cachedJWKS{raw: body, at: time.Now()}
	f.mu.Unlock()
	return body, nil
}

func jwksHasKid(raw []byte, kid string) bool {
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return false
	}
	for _, k := range doc.Keys {
		if k.Kid == kid {
			return true
		}
	}
	return false
}

func peekIssuerKid(token string) (iss, kid string, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", "", fmt.Errorf("malformed assertion")
	}
	headerJSON, err := decodeSegment(parts[0])
	if err != nil {
		return "", "", err
	}
	payloadJSON, err := decodeSegment(parts[1])
	if err != nil {
		return "", "", err
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	var payload struct {
		Iss string `json:"iss"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return "", "", err
	}
	if header.Alg != "EdDSA" {
		return "", "", fmt.Errorf("alg")
	}
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return "", "", err
	}
	return payload.Iss, header.Kid, nil
}

func decodeSegment(seg string) ([]byte, error) {
	if m := len(seg) % 4; m != 0 {
		seg += strings.Repeat("=", 4-m)
	}
	return base64.URLEncoding.DecodeString(seg)
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func (f *fixture) badMetadata(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"name":`))
}

func (f *fixture) metadata(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", `"fixture-`+f.mode+`"`)
	var doc map[string]any
	switch f.mode {
	case "mounted":
		doc = map[string]any{
			"name":                "Mounted Fixture",
			"version":             "0.1.0",
			"defaultUIMode":       "mounted",
			"defaultScriptModule": "/ui/fixture-mounted.js",
			"tags":                []string{"ops"},
			"navigation": []map[string]any{
				{
					"category": "E2E Fixtures",
					"label":    "Mounted Fixture",
					"path":     "/",
					"order":    10,
				},
				{
					"category":           "E2E Fixtures",
					"label":              "Gated Fixture",
					"path":               "/gated",
					"requiredPermission": "/Accounting",
					"order":              11,
				},
				{
					"category":     "E2E Fixtures",
					"label":        "Other Module",
					"path":         "/other",
					"scriptModule": "/ui/fixture-other.js",
					"order":        12,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Accounting",
					"menu":     "Accounting",
					"order":    30,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Reports",
					"menu":     "Accounting/Reports",
					"order":    31,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Ledger",
					"path":     "/ledger",
					"menu":     "Accounting",
					"order":    32,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Monthly Report",
					"path":     "/reports/monthly",
					"menu":     "Accounting/Reports",
					"order":    33,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Orphan Nested",
					"path":     "/orphan",
					"menu":     "Missing/Path",
					"order":    34,
				},
				{
					"category": "E2E Fixtures",
					"label":    "Empty Folder",
					"menu":     "EmptyFolder",
					"order":    35,
				},
			},
			"permissions": []string{
				"/Routes/{app-id}",
				"/Routes/{app-id}/gated",
				"/Routes/{app-id}/ledger",
				"/Routes/{app-id}/reports/monthly",
				"/Routes/{app-id}/orphan",
				"/Routes/{app-id}/other",
				"/Routes/{app-id}/ui/fixture-mounted.js",
				"/Routes/{app-id}/ui/fixture-other.js",
				"/Routes/{app-id}/api/add",
				"/Accounting",
				"/Accounting/800101",
			},
			"roles": []map[string]any{
				{"roleId": "user", "name": "Fixture User", "permissions": []string{
					"/Routes/{app-id}",
					"/Routes/{app-id}/ui/fixture-mounted.js",
					"/Routes/{app-id}/api/add",
				}},
				{"roleId": "viewer", "name": "Fixture Viewer", "permissions": []string{
					"/Routes/{app-id}",
					"/Routes/{app-id}/ui/fixture-mounted.js",
					"/Routes/{app-id}/api/add",
				}},
			},
		}
	case "server-rendered":
		doc = map[string]any{
			"name":          "SSR Fixture",
			"version":       "0.1.0",
			"defaultUIMode": "server-rendered",
			"navigation": []map[string]any{{
				"category": "E2E Fixtures",
				"label":    "SSR Fixture",
				"path":     "/",
				"order":    20,
			}},
			"permissions": []string{"/Routes/{app-id}"},
			"roles": []map[string]any{{
				"roleId": "user", "name": "Fixture User", "permissions": []string{"/Routes/{app-id}"},
			}},
		}
	case "api-only":
		name := "Fixture API"
		switch f.appID {
		case "fixture-store":
			name = "Fixture Object Store"
		case "fixture-store-b":
			name = "Fixture Object Store B"
		case "fixture-files":
			name = "Fixture Files"
		}
		doc = map[string]any{
			"name":          name,
			"version":       "0.1.0",
			"defaultUIMode": "api-only",
			"permissions": []string{
				"/Routes/{app-id}/api/add",
				"/Routes/{app-id}/openapi.json",
				"/Routes/{app-id}/healthz",
			},
			"openapi": f.openAPIDoc(),
			"roles": []map[string]any{{
				"roleId": "user", "name": "Fixture API User", "permissions": []string{
					"/Routes/{app-id}/api/add",
					"/Routes/{app-id}/openapi.json",
					"/Routes/{app-id}/healthz",
				},
			}},
		}
	}
	if len(f.provides) > 0 {
		provides := make([]any, 0, len(f.provides))
		for _, typ := range f.provides {
			if typ == "object-store" {
				provides = append(provides, map[string]any{
					"type":     typ,
					"metadata": map[string]any{"region": "e2e"},
				})
				continue
			}
			provides = append(provides, typ)
		}
		doc["provides"] = provides
	}
	if len(f.requires) > 0 {
		doc["requires"] = f.requires
	}
	writeJSON(w, doc)
}

func (f *fixture) mountedJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(mountedModule))
}

func (f *fixture) otherModuleJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(otherModule))
}

func (f *fixture) opsConsoleJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(opsConsoleModule))
}

func (f *fixture) addJSON(w http.ResponseWriter, r *http.Request) {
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
	w.Header().Set("X-GateDock-Audit-Note", fmt.Sprintf("fixture added %g + %g = %g", *body.A, *body.B, sum))
	writeJSON(w, map[string]any{
		"a": *body.A, "b": *body.B, "sum": sum, "user": r.Header.Get("X-GateDock-User"),
	})
}

func (f *fixture) addAPI(w http.ResponseWriter, r *http.Request) {
	var av, bv float64
	var err error
	switch r.Method {
	case http.MethodGet:
		av, err = strconv.ParseFloat(r.URL.Query().Get("a"), 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "a must be a number")
			return
		}
		bv, err = strconv.ParseFloat(r.URL.Query().Get("b"), 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "b must be a number")
			return
		}
	case http.MethodPost:
		var body struct {
			A *float64 `json:"a"`
			B *float64 `json:"b"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.A == nil || body.B == nil {
			writeErr(w, http.StatusBadRequest, "a and b must be numbers")
			return
		}
		av, bv = *body.A, *body.B
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sum := av + bv
	w.Header().Set("X-GateDock-Audit-Note", fmt.Sprintf("fixture api added %g + %g = %g", av, bv, sum))
	writeJSON(w, map[string]any{
		"a": av, "b": bv, "sum": sum, "user": r.Header.Get("X-GateDock-User"),
	})
}

func (f *fixture) openAPIDoc() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "Fixture API",
			"version": "0.1.0",
		},
		"paths": map[string]any{
			"/api/add": map[string]any{
				"get": map[string]any{
					"operationId": "addGet",
					"summary":     "Add two numbers",
					"parameters": []map[string]any{
						{"name": "a", "in": "query", "required": true, "schema": map[string]any{"type": "number"}},
						{"name": "b", "in": "query", "required": true, "schema": map[string]any{"type": "number"}},
					},
					"responses": map[string]any{"200": map[string]any{"description": "Sum"}},
				},
				"post": map[string]any{
					"operationId": "addPost",
					"summary":     "Add two numbers",
					"responses":   map[string]any{"200": map[string]any{"description": "Sum"}},
				},
			},
		},
	}
}

func (f *fixture) openapi(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, f.openAPIDoc())
}

func (f *fixture) ssr(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-GateDock-User")
	switch r.URL.Path {
	case "/", "":
		f.ssrHome(w, r, user)
	case "/record-a", "/record-b":
		f.ssrRecord(w, r, user)
	case "/edit":
		f.ssrEdit(w, user)
	default:
		if f.ssrLegacy(w, r, user) {
			return
		}
		http.NotFound(w, r)
	}
}

// Tiny 1x1 PNG used by the Default Docked App Playwright fixture.
var legacyLogoPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func (f *fixture) ssrLegacy(w http.ResponseWriter, r *http.Request, user string) bool {
	p := r.URL.Path
	switch {
	case strings.HasSuffix(p, "/images/logo.png") || p == "/images/logo.png":
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(legacyLogoPNG)
		return true
	case strings.HasSuffix(p, "/other.php") || p == "/other.php":
		dir := strings.TrimSuffix(p, "/other.php")
		if dir == "" {
			dir = ""
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"/><title>Legacy other</title></head>
<body>
  <h1>Legacy other</h1>
  <p>Signed in via GateDock as <strong>%s</strong></p>
  <p><img id="legacy-logo" src="%s/images/logo.png" alt="logo" width="16" height="16"/></p>
  <p><a id="legacy-next" href="%s/next.php">Next page</a></p>
</body>
</html>`, html.EscapeString(user), html.EscapeString(dir), html.EscapeString(dir))
		return true
	case strings.HasSuffix(p, "/next.php") || p == "/next.php":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"/><title>Legacy next</title></head>
<body>
  <h1>Legacy next</h1>
  <p>Signed in via GateDock as <strong>%s</strong></p>
</body>
</html>`, html.EscapeString(user))
		return true
	default:
		return false
	}
}

func (f *fixture) ssrHome(w http.ResponseWriter, r *http.Request, user string) {
	message := ""
	echoed := ""
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		message = strings.TrimSpace(r.FormValue("message"))
		echoed = message
		w.Header().Set("X-GateDock-Audit-Note", "fixture echoed "+message)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"/><title>SSR Fixture</title></head>
<body>
  <h1>SSR Fixture</h1>
  <p>Signed in via GateDock as <strong>%s</strong></p>
  <form method="POST" action="./">
    <label>Message <input name="message" value="%s" required></label>
    <button type="submit">Echo</button>
  </form>
  %s
  <p>
    <button type="button" id="ssr-open-modal">Open modal record</button>
    <button type="button" id="ssr-open-a">Open record A</button>
    <button type="button" id="ssr-open-b">Open record B</button>
    <button type="button" id="ssr-open-forbidden">Open forbidden Page</button>
  </p>
  <p id="ssr-last-close" hidden></p>
  <script src="/_gatedock/gatedock.js"></script>
  <script>
    function showClose(result) {
      var el = document.getElementById("ssr-last-close");
      el.hidden = false;
      el.textContent = result && result.changed ? "closed:changed" : "closed:unchanged";
    }
    document.getElementById("ssr-open-modal").onclick = function () {
      window.gatedock.openWindow("/apps/fixture-ssr/record-a", { modal: true, size: "medium" }).then(showClose);
    };
    document.getElementById("ssr-open-a").onclick = function () {
      window.gatedock.openWindow("/apps/fixture-ssr/record-a", { size: "medium" }).then(showClose);
    };
    document.getElementById("ssr-open-b").onclick = function () {
      window.gatedock.openWindow("/apps/fixture-ssr/record-b", { size: "small" }).then(showClose);
    };
    document.getElementById("ssr-open-forbidden").onclick = function () {
      window.gatedock.openWindow("/apps/iam/", { size: "medium" });
    };
  </script>
</body>
</html>`, html.EscapeString(user), html.EscapeString(message), echoBlock(echoed))
}

func (f *fixture) ssrRecord(w http.ResponseWriter, r *http.Request, user string) {
	title := "SSR record A"
	if r.URL.Path == "/record-b" {
		title = "SSR record B"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"/><title>%s</title></head>
<body>
  <h1>%s</h1>
  <p>Signed in via GateDock as <strong>%s</strong></p>
  <p><button type="button" id="ssr-save-close">Save and close</button></p>
  <script src="/_gatedock/gatedock.js"></script>
  <script>
    if (window.gatedock) {
      window.gatedock.setTitle(%q);
      document.getElementById("ssr-save-close").onclick = function () {
        window.gatedock.closeWindow({ changed: true });
      };
    }
  </script>
</body>
</html>`, html.EscapeString(title), html.EscapeString(title), html.EscapeString(user), title)
}

func (f *fixture) ssrEdit(w http.ResponseWriter, user string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"/><title>SSR edit</title></head>
<body>
  <h1>SSR edit</h1>
  <p>Signed in via GateDock as <strong>%s</strong></p>
  <label>Note <input id="ssr-note"></label>
  <script src="/_gatedock/gatedock.js"></script>
  <script>
    if (window.gatedock) {
      window.gatedock.setTitle("SSR edit");
      document.getElementById("ssr-note").addEventListener("input", function () {
        window.gatedock.setDirty();
      });
    }
  </script>
</body>
</html>`, html.EscapeString(user))
}

func echoBlock(echoed string) string {
	if echoed == "" {
		return ""
	}
	return `<p class="echo">Echo: <strong>` + html.EscapeString(echoed) + `</strong></p>`
}

const mountedModule = `
function showClose(element, result) {
  const el = element.querySelector("[data-last-close]");
  if (!el) return;
  el.hidden = false;
  el.textContent = result && result.changed ? "closed:changed" : "closed:unchanged";
}

function mountHome(element, context, prefix) {
  element.innerHTML = ` + "`" + `
    <div class="e2e-mounted-fixture">
      <h1>Mounted Fixture</h1>
      <p>Self-contained E2E mounted Docked App.</p>
      <form>
        <label>A <input name="a" type="number" step="any" value="2" required></label>
        <label>B <input name="b" type="number" step="any" value="3" required></label>
        <button type="submit">Add</button>
      </form>
      <p class="result" hidden></p>
      <p class="error" role="alert" hidden></p>
      <p>
        <button type="button" data-open-modal>Open modal record</button>
        <button type="button" data-open-a>Open record A</button>
        <button type="button" data-open-b>Open record B</button>
        <button type="button" data-open-edit>Open dirty editor</button>
        <button type="button" data-open-forbidden>Open forbidden Page</button>
      </p>
      <p data-last-close hidden></p>
      <p>
        <label>Preference note <input data-pref-note></label>
        <button type="button" data-pref-save>Save preference</button>
        <button type="button" data-pref-clear>Clear preference</button>
      </p>
      <p>Saved preference: <strong data-pref-value></strong></p>
    </div>
  ` + "`" + `;
  const form = element.querySelector("form");
  const result = element.querySelector(".result");
  const error = element.querySelector(".error");
  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    error.hidden = true;
    result.hidden = true;
    const a = Number(form.elements.a.value);
    const b = Number(form.elements.b.value);
    try {
      const res = await fetch(prefix + "/api/add", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ a, b }),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(typeof body.error === "string" ? body.error : ("HTTP " + res.status));
      }
      result.hidden = false;
      result.innerHTML = body.a + " + " + body.b + " = <strong>" + body.sum + "</strong>";
    } catch (e) {
      error.hidden = false;
      error.textContent = e instanceof Error ? e.message : "Request failed";
    }
  });
  const open = (path, opts) => {
    if (!context || typeof context.openWindow !== "function") return;
    Promise.resolve(context.openWindow(path, opts)).then((closed) => showClose(element, closed));
  };
  element.querySelector("[data-open-modal]").addEventListener("click", () => {
    open(prefix + "/record-a", { modal: true, size: "medium" });
  });
  element.querySelector("[data-open-a]").addEventListener("click", () => {
    open(prefix + "/record-a", { size: "medium" });
  });
  element.querySelector("[data-open-b]").addEventListener("click", () => {
    open(prefix + "/record-b", { size: "small" });
  });
  element.querySelector("[data-open-edit]").addEventListener("click", () => {
    open(prefix + "/edit", { size: "medium" });
  });
  element.querySelector("[data-open-forbidden]").addEventListener("click", () => {
    open("/apps/iam/", { size: "medium" });
  });
  const prefValue = element.querySelector("[data-pref-value]");
  const prefNote = element.querySelector("[data-pref-note]");
  const showPref = (value) => {
    prefValue.textContent = value == null || value === "" ? "(none)" : String(value);
  };
  if (context && context.preferences && typeof context.preferences.get === "function") {
    Promise.resolve(context.preferences.get("note")).then(showPref).catch(() => showPref(null));
  } else {
    showPref(null);
  }
  element.querySelector("[data-pref-save]").addEventListener("click", () => {
    if (!context || !context.preferences) return;
    Promise.resolve(context.preferences.set("note", prefNote.value)).then(showPref);
  });
  element.querySelector("[data-pref-clear]").addEventListener("click", () => {
    if (!context || !context.preferences) return;
    Promise.resolve(context.preferences.delete("note")).then(() => {
      prefNote.value = "";
      showPref(null);
    });
  });
}

function mountRecord(element, context, path) {
  const title = path.indexOf("record-b") >= 0 ? "Mounted record B" : "Mounted record A";
  element.innerHTML = ` + "`" + `
    <div class="e2e-mounted-window">
      <h1></h1>
      <p>Window path: <code class="window-path"></code></p>
      <p><button type="button" data-save-close>Save and close</button></p>
    </div>
  ` + "`" + `;
  element.querySelector("h1").textContent = title;
  element.querySelector(".window-path").textContent = path;
  if (context && typeof context.setTitle === "function") context.setTitle(title);
  element.querySelector("[data-save-close]").addEventListener("click", () => {
    if (context && typeof context.closeWindow === "function") {
      context.closeWindow({ changed: true });
    }
  });
}

function mountEdit(element, context) {
  element.innerHTML = ` + "`" + `
    <div class="e2e-mounted-window">
      <h1>Mounted editor</h1>
      <label>Note <input data-note></label>
    </div>
  ` + "`" + `;
  if (context && typeof context.setTitle === "function") context.setTitle("Mounted editor");
  element.querySelector("[data-note]").addEventListener("input", () => {
    if (context && typeof context.setDirty === "function") context.setDirty();
  });
}

export function mount(element, context) {
  const prefix = (context && context.mountPrefix) ? context.mountPrefix.replace(/\/$/, "") : "";
  const path = (context && context.path) ? context.path : "/";
  if (path.indexOf("/record-") === 0) {
    mountRecord(element, context, path);
    return;
  }
  if (path === "/edit") {
    mountEdit(element, context);
    return;
  }
  if (path === "/ledger" || path === "/reports/monthly" || path === "/orphan") {
    const titles = { "/ledger": "Ledger", "/reports/monthly": "Monthly Report", "/orphan": "Orphan Nested" };
    element.innerHTML = '<div class="e2e-mounted-fixture"><h1></h1><p>Nested navigation fixture Page.</p></div>';
    element.querySelector("h1").textContent = titles[path];
    return;
  }
  mountHome(element, context, prefix);
}

export function unmount(element) {
  element.replaceChildren();
}
`

const opsConsoleModule = `
const boot = window.gatedock || {};
const consoleId = boot.console || "default";
const root = document.getElementById("root");

async function load() {
  const meRes = await fetch("/api/console/me?console=" + encodeURIComponent(consoleId), {
    credentials: "same-origin",
    headers: { Accept: "application/json" },
  });
  const navRes = await fetch("/api/console/nav?console=" + encodeURIComponent(consoleId), {
    credentials: "same-origin",
    headers: { Accept: "application/json" },
  });
  const me = meRes.ok ? await meRes.json() : null;
  const nav = navRes.ok ? await navRes.json() : [];
  const title = boot.display_name || "Ops Console";
  document.title = title;
  const items = (nav || []).map((item) => {
    const label = item.label || item.app_id;
    return "<li data-app-id=\"" + (item.app_id || "") + "\">" + label + "</li>";
  }).join("");
  root.innerHTML =
    "<main aria-label=\"Ops Console\">" +
    "<h1>" + title + "</h1>" +
    "<p>Signed in as " + ((me && (me.display_name || me.username)) || "anonymous") + "</p>" +
    "<nav aria-label=\"Console navigation\"><ul>" + items + "</ul></nav>" +
    "</main>";
}

load().catch((err) => {
  root.textContent = "Ops Console failed: " + err;
});
`

const otherModule = `
export function mount(element, context) {
  element.innerHTML = "<h1>Other Module</h1><p data-page-path>" + (context && context.path ? context.path : "") + "</p>";
}
export function unmount(element) {
  element.replaceChildren();
}
`

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
