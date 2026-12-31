package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func latestAudit(t *testing.T, st store.Store, filter store.AuditFilter) store.AuditEvent {
	t.Helper()
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	events, err := st.ListAudit(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatalf("no audit events for %+v", filter)
	}
	return events[0]
}

func TestAuditChannelConsoleWebAPIAndMCP(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()

	loginRR := doJSON(t, h, http.MethodPost, "/api/auth/login", nil, `{"username":"admin","password":"admin","return":"/"}`)
	if loginRR.Code != 200 {
		t.Fatalf("login: %d %s", loginRR.Code, loginRR.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range loginRR.Result().Cookies() {
		if c.Name == "gatedock_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("no session cookie")
	}
	loginEvent := latestAudit(t, st, store.AuditFilter{EventType: "auth", Path: "login", Limit: 5})
	if loginEvent.Channel != store.ChannelWeb || loginEvent.Console != "default" {
		t.Fatalf("login channel=%q console=%q", loginEvent.Channel, loginEvent.Console)
	}

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","script_module":"/apps/inventory/ui/inventory.js"}`)
	if create.Code != 200 {
		t.Fatalf("create console: %d %s", create.Code, create.Body.String())
	}

	pins := doJSON(t, h, http.MethodPut, "/api/console/pins?console=ops", cookie, `[{"app_id":"iam","path":"/","label":"IAM"}]`)
	if pins.Code != 200 {
		t.Fatalf("pins: %d %s", pins.Code, pins.Body.String())
	}
	pinEvent := latestAudit(t, st, store.AuditFilter{AppID: "console", Path: "pins.update", Limit: 5})
	if pinEvent.Channel != store.ChannelWeb || pinEvent.Console != "default" {
		t.Fatalf("console pins channel=%q console=%q", pinEvent.Channel, pinEvent.Console)
	}

	web := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?limit=1", cookie, "")
	if web.Code != 200 {
		t.Fatalf("audit events: %d %s", web.Code, web.Body.String())
	}
	webEvent := latestAudit(t, st, store.AuditFilter{AppID: "audit", Limit: 10})
	if webEvent.Channel != store.ChannelWeb {
		t.Fatalf("core api channel=%q path=%q", webEvent.Channel, webEvent.Path)
	}

	upstream := startNavFixture(t, "Channel API", "Channel API", "")
	createApp := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"channel-api","base_url":"`+upstream.URL+`"}`)
	if createApp.Code != 200 {
		t.Fatalf("create app: %d %s", createApp.Code, createApp.Body.String())
	}
	token, _ := mintPAT(t, h, cookie, `[{"path":"/Routes/channel-api/*"}]`)
	req := httptest.NewRequest(http.MethodGet, "/apps/channel-api/api/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("pat proxy: %d %s", rr.Code, rr.Body.String())
	}
	apiEvent := latestAudit(t, st, store.AuditFilter{AppID: "channel-api", Limit: 10})
	if apiEvent.Channel != store.ChannelAPI || apiEvent.Console != "" {
		t.Fatalf("pat channel=%q console=%q", apiEvent.Channel, apiEvent.Console)
	}

	mcp := postMCP(t, h, token, nil, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if mcp.Code != 200 && mcp.Code != 401 && mcp.Code != 403 {
		t.Fatalf("mcp: %d %s", mcp.Code, mcp.Body.String())
	}
	mcpEvent := latestAudit(t, st, store.AuditFilter{AppID: "mcp", Limit: 10})
	if mcpEvent.Channel != store.ChannelMCP {
		// initialize may be attributed to mcp even on deny
		events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, e := range events {
			if e.Channel == store.ChannelMCP {
				found = true
				if e.Console != "" {
					t.Fatalf("mcp console=%q", e.Console)
				}
				break
			}
		}
		if !found {
			t.Fatalf("mcp channel missing; last=%+v", mcpEvent)
		}
	} else if mcpEvent.Console != "" {
		t.Fatalf("mcp console=%q", mcpEvent.Console)
	}
}

func TestAuditChannelDefaultAppAndLoginReturn(t *testing.T) {
	_, h, cookie, _, st := setupDefaultAppConsole(t)
	req := defaultAppGET("/desk/download/report.csv", "")
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("default app: %d %s", rr.Code, rr.Body.String())
	}
	event := latestAudit(t, st, store.AuditFilter{AppID: "legacy", Limit: 10})
	if event.Channel != store.ChannelWeb || event.Console != "desk" {
		t.Fatalf("default app channel=%q console=%q path=%q", event.Channel, event.Console, event.Path)
	}

	loginRR := doJSON(t, h, http.MethodPost, "/api/auth/login", nil, `{"username":"admin","password":"admin","return":"/desk/reports"}`)
	if loginRR.Code != 200 {
		t.Fatalf("login: %d %s", loginRR.Code, loginRR.Body.String())
	}
	loginEvent := latestAudit(t, st, store.AuditFilter{EventType: "auth", Path: "login", Limit: 5})
	if loginEvent.Channel != store.ChannelWeb || loginEvent.Console != "desk" {
		t.Fatalf("login return channel=%q console=%q", loginEvent.Channel, loginEvent.Console)
	}
}

func TestAuditConsoleRefererAndDirect(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	cookie := login(t, h)

	create := doJSON(t, h, http.MethodPost, "/apps/inventory/api/consoles", cookie,
		`{"id":"ops","display_name":"Ops","prefix":"/ops","script_module":"/apps/inventory/ui/inventory.js"}`)
	if create.Code != 200 {
		t.Fatalf("create console: %d %s", create.Code, create.Body.String())
	}

	upstream := startNavFixture(t, "Console Fetch", "Console Fetch", "")
	createApp := doJSON(t, h, http.MethodPost, "/apps/inventory/api/apps", cookie,
		`{"id":"console-fetch","base_url":"`+upstream.URL+`"}`)
	if createApp.Code != 200 {
		t.Fatalf("create app: %d %s", createApp.Code, createApp.Body.String())
	}

	fetch := func(referer string) store.AuditEvent {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/apps/console-fetch/api/ping", nil)
		req.AddCookie(cookie)
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatalf("mounted fetch: %d %s", rr.Code, rr.Body.String())
		}
		return latestAudit(t, st, store.AuditFilter{AppID: "console-fetch", Limit: 10})
	}

	sameOrigin := fetch("https://example.com/ops/apps/console-fetch/")
	if sameOrigin.Channel != store.ChannelWeb || sameOrigin.Console != "ops" {
		t.Fatalf("same-origin referer channel=%q console=%q", sameOrigin.Channel, sameOrigin.Console)
	}

	crossOrigin := fetch("https://evil.example/ops/apps/console-fetch/")
	if crossOrigin.Channel != store.ChannelWeb || crossOrigin.Console != store.ConsoleDirect {
		t.Fatalf("cross-origin referer channel=%q console=%q", crossOrigin.Channel, crossOrigin.Console)
	}

	noReferer := fetch("")
	if noReferer.Channel != store.ChannelWeb || noReferer.Console != store.ConsoleDirect {
		t.Fatalf("no referer channel=%q console=%q", noReferer.Channel, noReferer.Console)
	}

	_, deskHandler, deskCookie, _, deskStore := setupDefaultAppConsole(t)
	prefixed := defaultAppGET("/desk/download/report.csv", "")
	prefixed.AddCookie(deskCookie)
	prefixedRR := httptest.NewRecorder()
	deskHandler.ServeHTTP(prefixedRR, prefixed)
	if prefixedRR.Code != 200 {
		t.Fatalf("prefixed path: %d %s", prefixedRR.Code, prefixedRR.Body.String())
	}
	prefixedEvent := latestAudit(t, deskStore, store.AuditFilter{AppID: "legacy", Limit: 10})
	if prefixedEvent.Channel != store.ChannelWeb || prefixedEvent.Console != "desk" {
		t.Fatalf("prefixed path channel=%q console=%q path=%q", prefixedEvent.Channel, prefixedEvent.Console, prefixedEvent.Path)
	}

	token, _ := mintPAT(t, h, cookie, `[{"path":"/Routes/console-fetch/*"}]`)
	bearer := httptest.NewRequest(http.MethodGet, "/apps/console-fetch/api/ping", nil)
	bearer.Header.Set("Authorization", "Bearer "+token)
	bearer.Header.Set("Referer", "https://example.com/ops/")
	bearerRR := httptest.NewRecorder()
	h.ServeHTTP(bearerRR, bearer)
	if bearerRR.Code != 200 {
		t.Fatalf("bearer: %d %s", bearerRR.Code, bearerRR.Body.String())
	}
	bearerEvent := latestAudit(t, st, store.AuditFilter{AppID: "console-fetch", Limit: 10})
	if bearerEvent.Channel != store.ChannelAPI || bearerEvent.Console != "" {
		t.Fatalf("bearer channel=%q console=%q", bearerEvent.Channel, bearerEvent.Console)
	}
}

func TestAuditChannelSystemRotation(t *testing.T) {
	srv, _, st := setup(t)
	srv.Signer.SetClock(func() time.Time { return time.Now().UTC().Add(91 * 24 * time.Hour) })
	if err := srv.Signer.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	events, err := st.ListAudit(context.Background(), store.AuditFilter{AppID: "iam", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Channel == store.ChannelSystem && (e.Path == "assertion.rotate" || e.Path == "assertion.prepublish" || e.Path == "assertion.retire") {
			found = true
			if e.Console != "" {
				t.Fatalf("system console=%q", e.Console)
			}
			break
		}
	}
	if !found {
		t.Fatalf("missing system rotation event: %+v", events)
	}
}

func TestAuditChannelAndCallerTypeFilters(t *testing.T) {
	srv, _, st := setup(t)
	h := srv.Handler()
	admin := login(t, h)
	ctx := context.Background()
	note := "channel-filter-" + time.Now().UTC().Format("150405.000000000")
	insert := func(caller, channel, console, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUsername: "admin", CallerType: caller,
			Channel: channel, Console: console, AppID: "demo", Method: "GET", Path: "/x",
			Status: 200, Outcome: "allow", AuditNote: note + suffix, EventType: "request",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(store.CallerUser, store.ChannelWeb, "ops", "-ops")
	insert(store.CallerPAT, store.ChannelAPI, "", "-api")
	insert(store.CallerUser, store.ChannelWeb, store.ConsoleDirect, "-direct")
	insert(store.CallerService, store.ChannelWeb, "default", "-default")

	user := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&caller_type=user,pat", admin, "")
	if user.Code != 200 {
		t.Fatalf("caller filter: %d %s", user.Code, user.Body.String())
	}
	var userPage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(user.Body.Bytes(), &userPage); err != nil {
		t.Fatal(err)
	}
	if userPage.Total != 3 {
		t.Fatalf("user+pat total=%d", userPage.Total)
	}

	ops := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&console=ops", admin, "")
	if ops.Code != 200 {
		t.Fatalf("console filter: %d %s", ops.Code, ops.Body.String())
	}
	var consolePage struct {
		Events []store.AuditEvent `json:"events"`
		Total  int                `json:"total"`
	}
	if err := json.Unmarshal(ops.Body.Bytes(), &consolePage); err != nil {
		t.Fatal(err)
	}
	if consolePage.Total != 1 || consolePage.Events[0].Console != "ops" {
		t.Fatalf("console=ops total=%d events=%+v", consolePage.Total, consolePage.Events)
	}

	web := doJSON(t, h, http.MethodGet, "/apps/audit/api/events?audit_note="+note+"&channel=web", admin, "")
	var webPage struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(web.Body.Bytes(), &webPage); err != nil {
		t.Fatal(err)
	}
	if webPage.Total != 3 {
		t.Fatalf("channel=web total=%d", webPage.Total)
	}

	facets := doJSON(t, h, http.MethodGet, "/apps/audit/api/events/facets?field=console&audit_note="+note, admin, "")
	if facets.Code != 200 {
		t.Fatalf("console facets: %d %s", facets.Code, facets.Body.String())
	}
	var facetBody struct {
		Values []string `json:"values"`
	}
	if err := json.Unmarshal(facets.Body.Bytes(), &facetBody); err != nil {
		t.Fatal(err)
	}
	if len(facetBody.Values) != 3 {
		t.Fatalf("console facets=%v", facetBody.Values)
	}

	callerFacets := doJSON(t, h, http.MethodGet, "/apps/audit/api/events/facets?field=caller_type&audit_note="+note, admin, "")
	if callerFacets.Code != 200 {
		t.Fatalf("caller facets: %d %s", callerFacets.Code, callerFacets.Body.String())
	}
}
