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
			Decision: decision, Path: path, AuditNote: eventNote, EventType: "request",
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
		AuditNote: note, AppID: "app-a", Decision: "deny",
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
