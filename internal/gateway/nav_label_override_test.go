package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

func TestNavLabelOverrideSaveSanitizeAndNav(t *testing.T) {
	srv, _, _ := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Voice",
				"defaultUIMode": "server-rendered",
				"navigation": []map[string]any{
					{"category": "Voice", "label": "Phones", "path": "/", "order": 10},
				},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(upstream.Close)

	created := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin,
		`{"id":"voice-east","base_url":"`+upstream.URL+`","nav_label_override":"{label}<sup style=\"color: red;\">dev</sup><script>alert(1)</script>"}`)
	if created.Code != 200 {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	var app store.DockedApp
	if err := json.Unmarshal(created.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(app.NavLabelOverride), "script") {
		t.Fatalf("stored override still has script: %q", app.NavLabelOverride)
	}
	if !strings.Contains(app.NavLabelOverride, "{label}") || !strings.Contains(app.NavLabelOverride, "dev") {
		t.Fatalf("stored override=%q", app.NavLabelOverride)
	}

	nav := doJSON(t, h, http.MethodGet, "/api/console/nav", admin, "")
	if nav.Code != 200 {
		t.Fatalf("nav: %d %s", nav.Code, nav.Body.String())
	}
	var items []map[string]any
	if err := json.Unmarshal(nav.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it["app_id"] != "voice-east" {
			continue
		}
		found = true
		label, _ := it["label"].(string)
		text, _ := it["label_text"].(string)
		if strings.Contains(strings.ToLower(label), "script") {
			t.Fatalf("nav label has script: %q", label)
		}
		if !strings.Contains(label, "Phones") || !strings.Contains(label, "dev") {
			t.Fatalf("nav label=%q", label)
		}
		if text != "Phonesdev" {
			t.Fatalf("label_text=%q", text)
		}
	}
	if !found {
		t.Fatal("voice-east missing from nav")
	}

	xss := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/voice-east", admin,
		`{"nav_label_override":"{label}<img src=x onerror=alert(1)><span style=\"color: expression(alert(1))\">x</span>"}`)
	if xss.Code != 200 {
		t.Fatalf("patch xss: %d %s", xss.Code, xss.Body.String())
	}
	if err := json.Unmarshal(xss.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(app.NavLabelOverride)
	for _, bad := range []string{"onerror", "<img", "expression"} {
		if strings.Contains(lower, bad) {
			t.Fatalf("patched override still has %q: %q", bad, app.NavLabelOverride)
		}
	}

	tooLong := doJSON(t, h, http.MethodPatch, "/apps/inventory/api/apps/voice-east", admin,
		`{"nav_label_override":"`+strings.Repeat("a", 501)+`"}`)
	if tooLong.Code != 400 {
		t.Fatalf("length: want 400, got %d %s", tooLong.Code, tooLong.Body.String())
	}
}
