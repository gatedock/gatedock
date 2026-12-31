package sqldb

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestListAuditTimeRange(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	assertListAuditTimeRange(t, st)
}

func assertListAuditTimeRange(t *testing.T, st *DB) {
	t.Helper()
	ctx := context.Background()
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	note := "timerange-" + t.Name() + "-" + time.Now().UTC().Format("150405.000000000")

	insert := func(ts time.Time, user, app, decision, path, eventNote string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: ts, ActorUserID: user, ActorUsername: user, AppID: app,
			Outcome: decision, Path: path, AuditNote: eventNote, EventType: "request",
		}); err != nil {
			t.Fatal(err)
		}
	}

	insert(base.Add(-2*time.Hour), "u-old", "app-a", "allow", "/old", note+"-old")
	insert(base.Add(-30*time.Minute), "u-mid", "app-a", "deny", "/mid", note+"-mid")
	insert(base, "u-new", "app-b", "allow", "/new", note+"-new")
	insert(base.Add(15*time.Minute), "u-new", "app-a", "allow", "/later", note+"-later")

	notes := func(events []store.AuditEvent) []string {
		var out []string
		for _, e := range events {
			if len(e.AuditNote) >= len(note) && e.AuditNote[:len(note)] == note {
				out = append(out, e.AuditNote)
			}
		}
		return out
	}

	all, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got := notes(all); len(got) != 4 {
		t.Fatalf("unfiltered notes=%v", got)
	}

	window, err := st.ListAudit(ctx, store.AuditFilter{
		AuditNote: note, Since: base.Add(-30 * time.Minute), Until: base, Limit: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := notes(window)
	if len(got) != 2 {
		t.Fatalf("since/until window notes=%v", got)
	}

	composed, err := st.ListAudit(ctx, store.AuditFilter{
		AuditNote: note, AppID: "app-a", Outcome: "deny",
		Since: base.Add(-time.Hour), Until: base.Add(time.Hour), Limit: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := notes(composed); len(got) != 1 || got[0] != note+"-mid" {
		t.Fatalf("composed filters notes=%v", got)
	}

	paged, err := st.ListAudit(ctx, store.AuditFilter{
		AuditNote: note, Since: base.Add(-3 * time.Hour), Until: base.Add(time.Hour),
		Limit: 2, Offset: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := notes(paged); len(got) != 2 {
		t.Fatalf("paged notes=%v", got)
	}

	onlySince, err := st.ListAudit(ctx, store.AuditFilter{
		AuditNote: note, Since: base, Limit: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := notes(onlySince); len(got) != 2 {
		t.Fatalf("since-only notes=%v", got)
	}
}

func TestListAuditPrincipalAndIP(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	note := "principal-ip-" + time.Now().UTC().Format("150405.000000000")
	insert := func(user, ip, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), ActorUsername: user, SourceIP: ip,
			AuditNote: note + suffix, EventType: "request", Outcome: "allow",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("alice", "10.1.2.3", "-a")
	insert("bob", "192.168.0.4", "-b")

	byUser, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, Username: "ali", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(byUser) != 1 || byUser[0].ActorUsername != "alice" {
		t.Fatalf("username filter: %+v", byUser)
	}
	byIP, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, SourceIP: "192.168", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(byIP) != 1 || byIP[0].SourceIP != "192.168.0.4" {
		t.Fatalf("ip filter: %+v", byIP)
	}
}

func TestListAuditStatusClassAndExactStatus(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	note := "status-class-" + time.Now().UTC().Format("150405.000000000")
	insert := func(status int, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), Status: status, AuditNote: note + suffix,
			EventType: "request", Outcome: "allow", Method: "GET",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(200, "-ok")
	insert(404, "-miss")
	insert(503, "-err")

	class, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, StatusClass: "4xx", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(class) != 1 || class[0].Status != 404 {
		t.Fatalf("status class: %+v", class)
	}
	exact, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, Status: "503", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(exact) != 1 || exact[0].Status != 503 {
		t.Fatalf("exact status: %+v", exact)
	}
}

func TestDistinctAuditMethods(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	note := "facet-method-" + time.Now().UTC().Format("150405.000000000")
	now := time.Now().UTC()
	insert := func(method, suffix string, ts time.Time) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: ts, Method: method, AuditNote: note + suffix,
			EventType: "request", Outcome: "allow", Status: 200,
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert("POST", "-post", now)
	insert("GET", "-get", now)
	insert("POST", "-post2", now)
	insert("", "-empty", now)
	insert("PUT", "-old", now.Add(-2*time.Hour))

	all, err := st.DistinctAuditValues(ctx, "method", store.AuditFilter{AuditNote: note})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[0] != "GET" || all[1] != "POST" || all[2] != "PUT" {
		t.Fatalf("all methods: %v", all)
	}
	window, err := st.DistinctAuditValues(ctx, "method", store.AuditFilter{
		AuditNote: note, Since: now.Add(-time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(window) != 2 || window[0] != "GET" || window[1] != "POST" {
		t.Fatalf("window methods: %v", window)
	}
	if _, err := st.DistinctAuditValues(ctx, "status", store.AuditFilter{AuditNote: note}); err == nil {
		t.Fatal("expected unsupported facet field")
	}
}

func TestListAuditChannelAndCallerType(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	note := "channel-store-" + time.Now().UTC().Format("150405.000000000")
	insert := func(caller, channel, console, suffix string) {
		t.Helper()
		if err := st.InsertAudit(ctx, &store.AuditEvent{
			Timestamp: time.Now().UTC(), CallerType: caller, Channel: channel, Console: console,
			AuditNote: note + suffix, EventType: "request", Outcome: "allow",
		}); err != nil {
			t.Fatal(err)
		}
	}
	insert(store.CallerUser, store.ChannelWeb, "ops", "-ops")
	insert(store.CallerPAT, store.ChannelAPI, "", "-api")
	insert(store.CallerService, store.ChannelWeb, store.ConsoleDirect, "-direct")

	got, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, Console: "ops", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Console != "ops" {
		t.Fatalf("console filter=%+v", got)
	}
	users, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: note, CallerType: "user,pat", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 {
		t.Fatalf("caller_type filter=%d", len(users))
	}
	channels, err := st.DistinctAuditValues(ctx, "channel", store.AuditFilter{AuditNote: note})
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 2 {
		t.Fatalf("channel facets=%v", channels)
	}
	consoles, err := st.DistinctAuditValues(ctx, "console", store.AuditFilter{AuditNote: note})
	if err != nil {
		t.Fatal(err)
	}
	if len(consoles) != 2 {
		t.Fatalf("console facets=%v", consoles)
	}
}
