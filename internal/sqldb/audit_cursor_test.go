package sqldb

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestListAuditCursorStableAcrossInserts(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	note := "cursor-stable-" + time.Now().UTC().Format("150405.000000000")
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	insert := func(ts time.Time, suffix string) store.AuditEvent {
		t.Helper()
		ev := store.AuditEvent{
			Timestamp: ts, ActorUserID: "admin", ActorUsername: "admin",
			AppID: "iam", Method: "POST", Path: "user.create", Status: 200,
			Decision: "allow", AuditNote: note + suffix, EventType: "iam",
		}
		if err := st.InsertAudit(ctx, &ev); err != nil {
			t.Fatal(err)
		}
		listed, err := st.ListAudit(ctx, store.AuditFilter{AuditNote: ev.AuditNote, Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(listed) != 1 {
			t.Fatalf("inserted %s: %+v", suffix, listed)
		}
		return listed[0]
	}

	first := insert(base.Add(3*time.Minute), "-a")
	second := insert(base.Add(2*time.Minute), "-b")
	third := insert(base.Add(1*time.Minute), "-c")
	fourth := insert(base, "-d")

	filter := store.AuditFilter{AuditNote: note, Limit: 2, Sort: "timestamp", Desc: true}
	page1, err := st.ListAudit(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 2 || page1[0].ID != first.ID || page1[1].ID != second.ID {
		t.Fatalf("page1=%v", ids(page1))
	}

	insert(base.Add(4*time.Minute), "-newer")
	insert(base.Add(90*time.Second), "-mid")

	seen := map[int64]bool{page1[0].ID: true, page1[1].ID: true}
	cursorFrom := page1[1]
	for {
		filter.Cursor = store.EncodeAuditCursor(filter, cursorFrom)
		page, err := st.ListAudit(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(page) == 0 {
			break
		}
		for _, ev := range page {
			if seen[ev.ID] {
				t.Fatalf("duplicate id %d", ev.ID)
			}
			seen[ev.ID] = true
		}
		cursorFrom = page[len(page)-1]
		if len(page) < filter.Limit {
			break
		}
	}
	for _, id := range []int64{first.ID, second.ID, third.ID, fourth.ID} {
		if !seen[id] {
			t.Fatalf("cursor walk skipped id %d; seen=%v", id, seen)
		}
	}
}

func ids(events []store.AuditEvent) []int64 {
	out := make([]int64, len(events))
	for i, ev := range events {
		out[i] = ev.ID
	}
	return out
}
