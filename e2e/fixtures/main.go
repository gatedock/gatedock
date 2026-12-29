// Command fixture is a self-contained Docked App used only by Playwright E2E.
// One binary serves all three UI Modes; no npm build or PHP runtime is required.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func main() {
	mode := flag.String("mode", "mounted", "UI Mode: mounted, server-rendered, or api-only")
	addr := flag.String("listen", ":8091", "listen address")
	key := flag.String("discovery-key", "dev-secret", "App Discovery shared secret")
	flag.Parse()

	app := &fixture{mode: *mode, key: *key}
	if err := app.validate(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock/metadata.json", app.requireKey(app.metadata))
	mux.HandleFunc("/permissions/accounting.json", app.requireKey(app.accountingChildren))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	switch app.mode {
	case "mounted":
		mux.HandleFunc("/ui/fixture-mounted.js", app.mountedJS)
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

type fixture struct {
	mode string
	key  string
}

func (f *fixture) validate() error {
	switch f.mode {
	case "mounted", "server-rendered", "api-only":
		return nil
	default:
		return fmt.Errorf("unknown mode %q", f.mode)
	}
}

func (f *fixture) requireKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if f.key != "" && r.Header.Get("X-GateDock-Discovery-Key") != f.key {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (f *fixture) accountingChildren(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, []map[string]string{
		{"path": "/Accounting/800101", "label": "Account 800101"},
	})
}

func (f *fixture) metadata(w http.ResponseWriter, r *http.Request) {
	switch f.mode {
	case "mounted":
		writeJSON(w, map[string]any{
			"discoveryVersion": "0.5",
			"name":             "Mounted Fixture",
			"version":          "0.1.0",
			"defaultUIMode":    "mounted",
			"entry":            "/ui/fixture-mounted.js",
			"navigation": []map[string]any{{
				"category":           "E2E Fixtures",
				"label":              "Mounted Fixture",
				"path":               "/",
				"requiredPermission": "/Routes/{app-id}/Use",
				"order":              10,
			}},
			"permissions": []map[string]string{
				{"path": "/Routes/{app-id}/Use", "label": "Use fixture"},
				{"path": "/Accounting", "label": "Accounting", "childrenEndpoint": "/permissions/accounting.json"},
			},
			"roles": []map[string]any{
				{"slug": "user", "name": "Fixture User", "permissions": []string{"/Routes/{app-id}/Use"}},
				{"slug": "viewer", "name": "Fixture Viewer", "permissions": []string{"/Routes/{app-id}/Use"}},
			},
			"routes": []map[string]any{
				{"path": "/api/*", "methods": []string{"GET", "POST"}, "requires": "/Routes/{app-id}/Use", "scripts": true},
				{"path": "/ui/*", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/Use"},
				{"path": "/*", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/Use"},
			},
			"health": "/healthz",
		})
	case "server-rendered":
		writeJSON(w, map[string]any{
			"discoveryVersion": "0.5",
			"name":             "SSR Fixture",
			"version":          "0.1.0",
			"defaultUIMode":    "server-rendered",
			"navigation": []map[string]any{{
				"category":           "E2E Fixtures",
				"label":              "SSR Fixture",
				"path":               "/",
				"requiredPermission": "/Routes/{app-id}/Use",
				"order":              20,
			}},
			"permissions": []map[string]string{{"path": "/Routes/{app-id}/Use", "label": "Use fixture"}},
			"roles": []map[string]any{{
				"slug": "user", "name": "Fixture User", "permissions": []string{"/Routes/{app-id}/Use"},
			}},
			"routes": []map[string]any{
				{"path": "/*", "methods": []string{"GET", "POST"}, "requires": "/Routes/{app-id}/Use"},
			},
			"health": "/healthz",
		})
	case "api-only":
		writeJSON(w, map[string]any{
			"discoveryVersion": "0.5",
			"name":             "Fixture API",
			"version":          "0.1.0",
			"defaultUIMode":    "api-only",
			"permissions":      []map[string]string{{"path": "/Routes/{app-id}/Use", "label": "Use fixture"}},
			"openapi":          "/openapi.json",
			"roles": []map[string]any{{
				"slug": "user", "name": "Fixture API User", "permissions": []string{"/Routes/{app-id}/Use"},
			}},
			"routes": []map[string]any{
				{"path": "/api/add", "methods": []string{"GET", "POST"}, "requires": "/Routes/{app-id}/Use", "scripts": true},
				{"path": "/openapi.json", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/Use"},
				{"path": "/healthz", "methods": []string{"GET"}, "requires": "/Routes/{app-id}/Use"},
			},
			"health": "/healthz",
		})
	}
}

func (f *fixture) mountedJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(mountedModule))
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

func (f *fixture) openapi(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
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
	})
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
		http.NotFound(w, r)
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
  mountHome(element, context, prefix);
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
