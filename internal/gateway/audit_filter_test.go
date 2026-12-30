package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestAuditPrincipalAndIPFilters(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()
	note := "principal-ip-" + time.Now().UTC().Format("150405.000000000")

	insert := func(user, ip string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUserID: user, ActorUsername: user,
			CallerType: store.CallerUser, AppID: "iam", Method: "POST", Path: "user.create",
			Status: 200, Outcome: "allow", SourceIP: ip, AuditNote: note, EventType: "iam",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("alice", "10.0.0.8")
	insert("bob", "192.168.1.20")
	insert("alice", "10.0.0.9")

	principal := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&actor_username=ali", admin, "")
	if principal.Code != 200 {
		t.Fatalf("principal filter: %d %s", principal.Code, principal.Body.String())
	}
	var principalPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(principal.Body.Bytes(), &principalPage); err != nil {
		t.Fatal(err)
	}
	if principalPage.Total != 2 || len(principalPage.Events) != 2 {
		t.Fatalf("principal filter total=%d events=%d", principalPage.Total, len(principalPage.Events))
	}
	for _, e := range principalPage.Events {
		if e.ActorUsername != "alice" {
			t.Fatalf("principal filter leaked %+v", e)
		}
	}

	ip := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&source_ip=10.0.0", admin, "")
	if ip.Code != 200 {
		t.Fatalf("ip filter: %d %s", ip.Code, ip.Body.String())
	}
	var ipPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(ip.Body.Bytes(), &ipPage); err != nil {
		t.Fatal(err)
	}
	if ipPage.Total != 2 || len(ipPage.Events) != 2 {
		t.Fatalf("ip filter total=%d events=%d", ipPage.Total, len(ipPage.Events))
	}
	for _, e := range ipPage.Events {
		if e.SourceIP != "10.0.0.8" && e.SourceIP != "10.0.0.9" {
			t.Fatalf("ip filter leaked %+v", e)
		}
	}

	alias := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&principal=bob&ip=192.168", admin, "")
	if alias.Code != 200 {
		t.Fatalf("alias filter: %d %s", alias.Code, alias.Body.String())
	}
	var aliasPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(alias.Body.Bytes(), &aliasPage); err != nil {
		t.Fatal(err)
	}
	if aliasPage.Total != 1 || len(aliasPage.Events) != 1 || aliasPage.Events[0].ActorUsername != "bob" {
		t.Fatalf("alias filter: %+v", aliasPage)
	}
}

func TestAuditMethodAndStatusClassFilters(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()
	note := "method-status-" + time.Now().UTC().Format("150405.000000000")

	insert := func(method string, status int, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUserID: "admin", ActorUsername: "admin",
			CallerType: store.CallerUser, AppID: "demo", Method: method, Path: "/x",
			Status: status, Outcome: "allow", AuditNote: note + suffix, EventType: "request",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("GET", 200, "-get")
	insert("POST", 201, "-post")
	insert("POST", 404, "-miss")
	insert("PUT", 503, "-err")

	method := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&method=POST", admin, "")
	if method.Code != 200 {
		t.Fatalf("method filter: %d %s", method.Code, method.Body.String())
	}
	var methodPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(method.Body.Bytes(), &methodPage); err != nil {
		t.Fatal(err)
	}
	if methodPage.Total != 2 || len(methodPage.Events) != 2 {
		t.Fatalf("method filter total=%d events=%d", methodPage.Total, len(methodPage.Events))
	}
	for _, e := range methodPage.Events {
		if e.Method != "POST" {
			t.Fatalf("method filter leaked %+v", e)
		}
	}

	class := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&status_class=4xx", admin, "")
	if class.Code != 200 {
		t.Fatalf("status class filter: %d %s", class.Code, class.Body.String())
	}
	var classPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(class.Body.Bytes(), &classPage); err != nil {
		t.Fatal(err)
	}
	if classPage.Total != 1 || len(classPage.Events) != 1 || classPage.Events[0].Status != 404 {
		t.Fatalf("status class filter: %+v", classPage)
	}

	exact := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&status=201", admin, "")
	if exact.Code != 200 {
		t.Fatalf("exact status filter: %d %s", exact.Code, exact.Body.String())
	}
	var exactPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(exact.Body.Bytes(), &exactPage); err != nil {
		t.Fatal(err)
	}
	if exactPage.Total != 1 || len(exactPage.Events) != 1 || exactPage.Events[0].Status != 201 {
		t.Fatalf("exact status filter: %+v", exactPage)
	}

	bad := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?status_class=9xx", admin, "")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid status_class: %d %s", bad.Code, bad.Body.String())
	}
}

func TestAuditMethodFacets(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()
	note := "facet-" + time.Now().UTC().Format("150405.000000000")
	now := time.Now().UTC()

	insert := func(method, suffix string, ts time.Time) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: ts, ActorUserID: "admin", ActorUsername: "admin",
			CallerType: store.CallerUser, AppID: "demo", Method: method, Path: "/x",
			Status: 200, Outcome: "allow", AuditNote: note + suffix, EventType: "request",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("GET", "-get", now)
	insert("POST", "-post", now)
	insert("PUT", "-old", now.Add(-2*time.Hour))
	insert("", "-empty", now)

	since := now.Add(-time.Minute).Format(time.RFC3339Nano)
	rr := doJSON(t, h, http.MethodGet, "/apps/audit/api/events/facets?field=method&audit_note="+note+"&since="+since, admin, "")
	if rr.Code != 200 {
		t.Fatalf("facets: %d %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Field  string   `json:"field"`
		Values []string `json:"values"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Field != "method" || len(body.Values) != 2 || body.Values[0] != "GET" || body.Values[1] != "POST" {
		t.Fatalf("facets body: %+v", body)
	}

	filtered := doJSON(t, h, http.MethodGet, "/apps/audit/api/events/facets?field=method&audit_note="+note+"&since="+since+"&method=POST", admin, "")
	if filtered.Code != 200 {
		t.Fatalf("facets ignore method filter: %d %s", filtered.Code, filtered.Body.String())
	}
	if err := json.Unmarshal(filtered.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Values) != 2 {
		t.Fatalf("method facet should ignore the method filter: %+v", body)
	}

	badField := doJSON(t, h, http.MethodGet, "/apps/audit/api/events/facets?field=status", admin, "")
	if badField.Code != http.StatusBadRequest {
		t.Fatalf("unsupported field: %d %s", badField.Code, badField.Body.String())
	}
}
