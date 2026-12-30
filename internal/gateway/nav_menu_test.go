package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNavSubMenuAttachFallbackAndEmptyHidden(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	books := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Books",
				"defaultUIMode": "server-rendered",
				"navigation": []map[string]any{
					{"category": "Finance", "label": "Accounting", "menu": "Accounting", "order": 10},
					{"category": "Finance", "label": "Reports", "menu": "Accounting/Reports", "order": 11},
					{"category": "Finance", "label": "Ledger", "path": "/ledger", "menu": "Accounting", "order": 12},
					{"category": "Finance", "label": "Secret Report", "path": "/secret", "menu": "Accounting/Reports", "order": 13},
				},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(books.Close)

	payroll := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/gatedock/metadata.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":          "Payroll",
				"defaultUIMode": "server-rendered",
				"navigation": []map[string]any{
					{"category": "Finance", "label": "Monthly", "path": "/monthly", "menu": "Accounting/Reports", "order": 20},
					{"category": "Finance", "label": "Orphan Nested", "path": "/orphan", "menu": "Missing/Path", "order": 21},
					{"category": "Finance", "label": "Empty Folder", "menu": "EmptyFolder", "order": 22},
				},
			})
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(payroll.Close)

	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"nav-books","base_url":"`+books.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create books: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", admin, `{"id":"nav-payroll","base_url":"`+payroll.URL+`"}`); rr.Code != 200 {
		t.Fatalf("create payroll: %d %s", rr.Code, rr.Body.String())
	}

	adminNav := fetchNav(t, h, admin)
	if navItemMenu(adminNav, "Ledger") != "Accounting" {
		t.Fatalf("Ledger should attach under Accounting: %+v", adminNav)
	}
	if navItemMenu(adminNav, "Monthly") != "Accounting/Reports" {
		t.Fatalf("Monthly should attach under shared Reports sub-menu: %+v", adminNav)
	}
	if navItemMenu(adminNav, "Orphan Nested") != "" {
		t.Fatalf("unmatched menu should fall back to category: %+v", adminNav)
	}
	if !navHasLabel(t, h, admin, "Accounting") || !navHasLabel(t, h, admin, "Reports") {
		t.Fatal("declared sub-menus with visible children should appear")
	}
	if navHasLabel(t, h, admin, "Empty Folder") {
		t.Fatal("empty sub-menu should be hidden")
	}

	user := seedLocalUser(t, st, "nav-menu-user", "pw")
	cookie := loginAs(t, h, "nav-menu-user", "pw")
	grant := func(path string) {
		t.Helper()
		rr := doJSON(t, h, http.MethodPost, "/apps/iam/api/grants", admin,
			`{"principal_type":"user","principal_id":"`+user.ID+`","path":"`+path+`"}`)
		if rr.Code != 200 {
			t.Fatalf("grant %s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
	grant("/Routes/nav-books/ledger")
	grant("/Routes/nav-payroll/orphan")

	userNav := fetchNav(t, h, cookie)
	if navItemMenu(userNav, "Ledger") != "Accounting" {
		t.Fatalf("Ledger should stay attached: %+v", userNav)
	}
	if !navHasLabel(t, h, cookie, "Accounting") {
		t.Fatal("Accounting should show when Ledger is visible")
	}
	if navHasLabel(t, h, cookie, "Reports") || navHasLabel(t, h, cookie, "Secret Report") || navHasLabel(t, h, cookie, "Monthly") {
		t.Fatal("Reports sub-menu must hide when the user cannot see its Pages")
	}
	if !navHasLabel(t, h, cookie, "Orphan Nested") {
		t.Fatal("unmatched page should still appear at the category")
	}
}

func navItemMenu(items []map[string]any, label string) string {
	for _, it := range items {
		if got, _ := it["label"].(string); got == label {
			menu, _ := it["menu"].(string)
			return menu
		}
	}
	return ""
}
