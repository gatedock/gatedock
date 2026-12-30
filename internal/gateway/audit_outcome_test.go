package gateway_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/store"
)

func TestStatusReasonAndNoteFill(t *testing.T) {
	if got := audit.StatusReason("404 File Not Found", 404); got != "File Not Found" {
		t.Fatalf("custom phrase: %q", got)
	}
	if got := audit.StatusReason("404", 404); got != "Not Found" {
		t.Fatalf("fallback: %q", got)
	}
	if got := audit.FillFailureNote("", 200, "200 OK"); got != "" {
		t.Fatalf("2xx fill: %q", got)
	}
	if got := audit.FillFailureNote("app note", 404, "404 File Not Found"); got != "app note" {
		t.Fatalf("app note wins: %q", got)
	}
	if got := audit.FillFailureNote("", 404, "404 File Not Found"); got != "File Not Found" {
		t.Fatalf("filled: %q", got)
	}
}

func TestHTTPAuditOutcomeTable(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" || r.URL.Path == "/.well-known/gatedock" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5", "name": "Outcome", "defaultUIMode": "api-only",
				"permissions": []map[string]string{{"path": "/Routes/{app-id}", "label": "App"}},
			})
			return
		}
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("X-GateDock-Audit-Note", "http-ok")
			w.WriteHeader(200)
		case "/client":
			w.WriteHeader(404)
		case "/client-note":
			w.Header().Set("X-GateDock-Audit-Note", "missing widget")
			w.WriteHeader(404)
		case "/fail":
			w.Header().Set("X-GateDock-Audit-Note", "db down")
			w.WriteHeader(500)
		case "/fail-bare":
			w.WriteHeader(503)
		default:
			w.WriteHeader(200)
		}
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"outcome-http","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	if rr := doJSON(t, h, http.MethodGet, "/apps/outcome-http/ok", admin, ""); rr.Code != 200 {
		t.Fatalf("allow: %d", rr.Code)
	}
	assertAudit(t, st, "outcome-http", "/apps/outcome-http/ok", "allow", "http-ok")

	if rr := doJSON(t, h, http.MethodGet, "/apps/outcome-http/client-note", admin, ""); rr.Code != 404 {
		t.Fatalf("app 4xx: %d", rr.Code)
	}
	assertAudit(t, st, "outcome-http", "/apps/outcome-http/client-note", "allow", "missing widget")

	if rr := doJSON(t, h, http.MethodGet, "/apps/outcome-http/fail", admin, ""); rr.Code != 500 {
		t.Fatalf("app 5xx: %d", rr.Code)
	}
	assertAudit(t, st, "outcome-http", "/apps/outcome-http/fail", "error", "db down")

	anon := doJSON(t, h, http.MethodGet, "/apps/outcome-http/ok", nil, "")
	if anon.Code != http.StatusUnauthorized && anon.Code != http.StatusFound {
		t.Fatalf("unauth: %d", anon.Code)
	}
	assertAuditNotePrefix(t, st, "outcome-http", "deny", store.DenyUnauthenticated)

	seedLocalUser(t, st, "outcome-user", "pw")
	user := loginAs(t, h, "outcome-user", "pw")
	denied := doJSON(t, h, http.MethodGet, "/apps/outcome-http/ok", user, "")
	if denied.Code != http.StatusForbidden {
		t.Fatalf("missing permission: %d", denied.Code)
	}
	assertAuditNotePrefix(t, st, "outcome-http", "deny", store.DenyMissingPermission)

	unknown := doJSON(t, h, http.MethodGet, "/apps/no-such-outcome/x", admin, "")
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown app: %d", unknown.Code)
	}
	assertAuditNotePrefix(t, st, "no-such-outcome", "deny", "unknown_app: no-such-outcome")

	bad := doJSON(t, h, http.MethodGet, "/apps/outcome-http/%2e%2e/iam", admin, "")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad path: %d", bad.Code)
	}
	assertAuditNotePrefix(t, st, "outcome-http", "deny", store.DenyBadPath)

	upstream.Close()
	down := doJSON(t, h, http.MethodGet, "/apps/outcome-http/ok", admin, "")
	if down.Code != http.StatusBadGateway && down.Code != http.StatusGatewayTimeout {
		t.Fatalf("unreachable: %d", down.Code)
	}
	assertAuditNotePrefix(t, st, "outcome-http", "error", store.ErrorUpstreamUnreachable)
}

func TestHTTPAuditNoteFill(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, ".well-known") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"discoveryVersion":"0.5","name":"Phrase","defaultUIMode":"api-only","permissions":[{"path":"/Routes/{app-id}","label":"App"}]}`))
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Errorf("hijack unsupported")
			return
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		defer conn.Close()
		switch r.URL.Path {
		case "/custom":
			_, _ = buf.WriteString("HTTP/1.1 404 File Not Found\r\nContent-Length: 0\r\n\r\n")
		case "/bare":
			_, _ = buf.WriteString("HTTP/1.1 404\r\nContent-Length: 0\r\n\r\n")
		case "/ok":
			_, _ = buf.WriteString("HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n")
		default:
			_, _ = buf.WriteString("HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\n\r\n")
		}
		_ = buf.Flush()
	})}
	go func() { _ = server.Serve(ln) }()
	t.Cleanup(func() {
		_ = server.Close()
		_ = ln.Close()
	})

	base := "http://" + ln.Addr().String()
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"phrase-http","base_url":"`+base+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}

	if rr := doJSON(t, h, http.MethodGet, "/apps/phrase-http/custom", admin, ""); rr.Code != 404 {
		t.Fatalf("custom: %d %s", rr.Code, rr.Body.String())
	}
	assertAudit(t, st, "phrase-http", "/apps/phrase-http/custom", "allow", "File Not Found")

	if rr := doJSON(t, h, http.MethodGet, "/apps/phrase-http/bare", admin, ""); rr.Code != 404 {
		t.Fatalf("bare: %d %s", rr.Code, rr.Body.String())
	}
	assertAudit(t, st, "phrase-http", "/apps/phrase-http/bare", "allow", "Not Found")

	if rr := doJSON(t, h, http.MethodGet, "/apps/phrase-http/ok", admin, ""); rr.Code != 200 {
		t.Fatalf("ok: %d", rr.Code)
	}
	assertAudit(t, st, "phrase-http", "/apps/phrase-http/ok", "allow", "")
}

func TestMCPAuditOutcomeTable(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	mode := "ok"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, ".well-known"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"discoveryVersion": "0.5", "name": "MCP Outcome", "defaultUIMode": "api-only",
				"mcp_url": "/mcp",
				"permissions": []map[string]string{
					{"path": "/Routes/{app-id}/api/add", "label": "Add"},
					{"path": "/Routes/{app-id}/api/admin", "label": "Admin"},
				},
			})
		case r.URL.Path == "/healthz":
			w.WriteHeader(200)
		case r.URL.Path == "/mcp":
			body, _ := io.ReadAll(r.Body)
			var msg map[string]any
			_ = json.Unmarshal(body, &msg)
			if msg["method"] == "tools/list" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0", "id": 1,
					"result": map[string]any{"tools": []map[string]any{
						{"name": "add", "_meta": map[string]any{"gatedock": map[string]any{"path": "/api/add"}}},
						{"name": "admin_reset", "_meta": map[string]any{"gatedock": map[string]any{"path": "/api/admin"}}},
					}},
				})
				return
			}
			switch mode {
			case "note":
				w.Header().Set("X-GateDock-Audit-Note", "mcp-ok")
				writeMCPToolOK(w)
			case "client":
				w.WriteHeader(404)
			case "fail":
				w.Header().Set("X-GateDock-Audit-Note", "tool exploded")
				w.WriteHeader(500)
			default:
				writeMCPToolOK(w)
			}
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(upstream.Close)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"outcome-mcp","base_url":"`+upstream.URL+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	tok, _ := mintPAT(t, h, admin, `[{"app_id":"*","category":"Routes","path":"/*"}]`)

	mode = "note"
	if rr := postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"outcome-mcp__add","arguments":{}}}`); rr.Code != 200 {
		t.Fatalf("mcp allow: %d %s", rr.Code, rr.Body.String())
	}
	assertMCPAudit(t, st, "outcome-mcp", "outcome-mcp__add", "allow", "mcp-ok")

	mode = "client"
	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"outcome-mcp__add","arguments":{}}}`)
	assertMCPAudit(t, st, "outcome-mcp", "outcome-mcp__add", "allow", "Not Found")

	mode = "fail"
	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"outcome-mcp__add","arguments":{}}}`)
	assertMCPAudit(t, st, "outcome-mcp", "outcome-mcp__add", "error", "tool exploded")

	limited, _ := mintPAT(t, h, admin, `[{"app_id":"outcome-mcp","category":"Routes","path":"/Routes/outcome-mcp/api/add"}]`)
	_ = postMCP(t, h, limited, nil, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"outcome-mcp__admin_reset","arguments":{}}}`)
	assertMCPAuditPrefix(t, st, "outcome-mcp", "outcome-mcp__admin_reset", "deny", store.DenyMissingPermission)

	_ = postMCP(t, h, "", nil, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"outcome-mcp__add","arguments":{}}}`)
	assertMCPAuditPrefix(t, st, "mcp", "/mcp", "deny", store.DenyUnauthenticated)

	upstream.Close()
	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"outcome-mcp__add","arguments":{}}}`)
	assertMCPAuditPrefix(t, st, "outcome-mcp", "outcome-mcp__add", "error", store.ErrorUpstreamUnreachable)
}

func TestMCPAuditNoteFill(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go serveRawMCP(t, ln)
	t.Cleanup(func() { _ = ln.Close() })

	base := "http://" + ln.Addr().String()
	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"phrase-mcp","base_url":"`+base+`"}`)
	if create.Code != 200 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	tok, _ := mintPAT(t, h, admin, `[{"app_id":"*","category":"Routes","path":"/*"}]`)

	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"phrase-mcp__custom","arguments":{}}}`)
	assertMCPAudit(t, st, "phrase-mcp", "phrase-mcp__custom", "allow", "File Not Found")

	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"phrase-mcp__bare","arguments":{}}}`)
	assertMCPAudit(t, st, "phrase-mcp", "phrase-mcp__bare", "allow", "Not Found")

	_ = postMCP(t, h, tok, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"phrase-mcp__ok","arguments":{}}}`)
	assertMCPAudit(t, st, "phrase-mcp", "phrase-mcp__ok", "allow", "")
}

func serveRawMCP(t *testing.T, ln net.Listener) {
	t.Helper()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(conn net.Conn) {
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			req, err := http.ReadRequest(bufio.NewReader(conn))
			if err != nil {
				return
			}
			body, _ := io.ReadAll(req.Body)
			path := req.URL.Path
			switch {
			case strings.Contains(path, ".well-known"):
				writeRaw(conn, "200 OK", "application/json", `{"discoveryVersion":"0.5","name":"Phrase MCP","defaultUIMode":"api-only","mcp_url":"/mcp","permissions":[{"path":"/Routes/{app-id}","label":"App"}]}`)
			case path == "/healthz":
				writeRaw(conn, "200 OK", "text/plain", "ok")
			case path == "/mcp":
				var msg map[string]any
				_ = json.Unmarshal(body, &msg)
				if msg["method"] == "tools/list" {
					writeRaw(conn, "200 OK", "application/json", `{"jsonrpc":"2.0","id":1,"result":{"tools":[{"name":"custom","_meta":{"gatedock":{"path":"/custom"}}},{"name":"bare","_meta":{"gatedock":{"path":"/bare"}}},{"name":"ok","_meta":{"gatedock":{"path":"/ok"}}}]}}`)
					return
				}
				name := ""
				if params, ok := msg["params"].(map[string]any); ok {
					name, _ = params["name"].(string)
				}
				switch name {
				case "custom":
					writeRaw(conn, "404 File Not Found", "application/json", `{}`)
				case "bare":
					writeRaw(conn, "404", "application/json", `{}`)
				default:
					writeRaw(conn, "200 OK", "application/json", `{"jsonrpc":"2.0","id":1,"result":{"content":[]}}`)
				}
			default:
				writeRaw(conn, "404 Not Found", "text/plain", "")
			}
		}(conn)
	}
}

func writeRaw(conn net.Conn, status, contentType, body string) {
	_, _ = fmt.Fprintf(conn, "HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, contentType, len(body), body)
}

func writeMCPToolOK(w http.ResponseWriter) {
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0", "id": 1,
		"result": map[string]any{"content": []any{}},
	})
}

func assertAudit(t *testing.T, st store.Store, appID, path, outcome, note string) {
	t.Helper()
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: appID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Path == path && e.Outcome == outcome && e.AuditNote == note {
			return
		}
	}
	t.Fatalf("missing audit app=%s path=%s outcome=%s note=%q in %+v", appID, path, outcome, note, events)
}

func assertAuditNotePrefix(t *testing.T, st store.Store, appID, outcome, prefix string) {
	t.Helper()
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: appID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Outcome == outcome && (e.AuditNote == prefix || strings.HasPrefix(e.AuditNote, prefix)) {
			return
		}
	}
	t.Fatalf("missing audit app=%s outcome=%s note prefix %q in %+v", appID, outcome, prefix, events)
}

func assertMCPAudit(t *testing.T, st store.Store, appID, path, outcome, note string) {
	t.Helper()
	assertAudit(t, st, appID, path, outcome, note)
}

func assertMCPAuditPrefix(t *testing.T, st store.Store, appID, path, outcome, prefix string) {
	t.Helper()
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: appID, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Path == path && e.Outcome == outcome && (e.AuditNote == prefix || strings.HasPrefix(e.AuditNote, prefix)) {
			return
		}
	}
	t.Fatalf("missing mcp audit app=%s path=%s outcome=%s note prefix %q in %+v", appID, path, outcome, prefix, events)
}
