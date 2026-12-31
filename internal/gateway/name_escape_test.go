package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/store"
)

const nastyPrincipalName = `<img src=x onerror=alert(1)>'"\=HYPERLINK("x")`

func TestPrincipalNameAPIValidationAndCSVNeutralize(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)

	bad := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, "{\"name\":\"bad\\nname\"}")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("control name: %d %s", bad.Code, bad.Body.String())
	}
	if !strings.Contains(bad.Body.String(), "control or invisible") {
		t.Fatalf("expected clear 400, got %s", bad.Body.String())
	}

	created := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, mustJSON(t, map[string]string{
		"name": nastyPrincipalName, "description": "nasty",
	}))
	if created.Code != 200 {
		t.Fatalf("create nasty group: %d %s", created.Code, created.Body.String())
	}
	var group store.Group
	if err := json.Unmarshal(created.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	if group.Name != nastyPrincipalName {
		t.Fatalf("stored name %q", group.Name)
	}

	dup := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, mustJSON(t, map[string]string{
		"name": strings.ToUpper(nastyPrincipalName),
	}))
	if dup.Code != http.StatusBadRequest {
		t.Fatalf("duplicate: %d %s", dup.Code, dup.Body.String())
	}

	role := doJSON(t, h, http.MethodPost, "/apps/iam/api/roles", admin, `{"name":"iam:shadow","label":"Shadow"}`)
	if role.Code != http.StatusBadRequest {
		t.Fatalf("reserved prefix: %d %s", role.Code, role.Body.String())
	}

	formula := doJSON(t, h, http.MethodPost, "/apps/iam/api/groups", admin, `{"name":"=HYPERLINK(\"x\")"}`)
	if formula.Code != 200 {
		t.Fatalf("formula group: %d %s", formula.Code, formula.Body.String())
	}

	note := "created group"
	csv := doJSON(t, h, http.MethodGet, "/apps/audit/api/events.csv?audit_note="+url.QueryEscape(note)+"&columns=audit_note", admin, "")
	if csv.Code != 200 {
		t.Fatalf("csv: %d %s", csv.Code, csv.Body.String())
	}
	body := csv.Body.String()
	if !strings.Contains(body, "onerror=alert(1)") {
		t.Fatalf("csv missing nasty name: %q", body)
	}
	if !strings.Contains(body, `"`) {
		t.Fatalf("csv should RFC 4180-quote notes that contain quotes: %q", body)
	}
	if !strings.Contains(body, `=HYPERLINK`) {
		t.Fatalf("csv missing formula group note: %q", body)
	}
	_ = st
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
