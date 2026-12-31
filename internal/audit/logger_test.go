package audit_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestRecordSQLiteOnlyQuietDefault(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	l := audit.New(audit.Options{Store: st})
	l.Record(context.Background(), &store.AuditEvent{
		RequestID: "r1", AppID: "demo", Method: "GET", Path: "/apps/demo/",
		Status: 200, Outcome: "allow", SourceIP: "127.0.0.1", EventType: "request",
	})
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].RequestID != "r1" {
		t.Fatalf("events=%+v", events)
	}
}

func TestRecordSurvivesCanceledContext(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	l := audit.New(audit.Options{Store: st})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l.Record(ctx, &store.AuditEvent{
		RequestID: "canceled-client", AppID: "demo", Method: "GET", Path: "/apps/demo/big.js",
		Status: 200, Outcome: "allow", EventType: "request",
	})
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].RequestID != "canceled-client" {
		t.Fatalf("expected SQLite insert despite canceled request context, got %+v", events)
	}
}

func TestFileSinkJSONLFields(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	dir := t.TempDir()
	path := filepath.Join(dir, "audit.jsonl")
	l := audit.New(audit.Options{Store: st, File: path, Buffer: 8})
	ctx, cancel := context.WithCancel(context.Background())
	l.Start(ctx)
	t.Cleanup(func() {
		cancel()
		l.Close()
	})

	l.Record(context.Background(), &store.AuditEvent{
		RequestID: "req-42", AppID: "demo", Method: "GET", Path: "/apps/demo/x",
		Status: 403, Outcome: "deny",
		SourceIP: "10.0.0.1", CallerType: store.CallerPAT, TokenID: "tok_abc",
		ActorUserID: "u1", ActorUsername: "alice", AuditNote: "missing_permission: /Routes/demo/x",
		EventType: "request", Channel: store.ChannelAPI,
	})
	raw := waitFileNonEmpty(t, path)
	line := strings.TrimSpace(string(raw))
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("json: %v line=%s", err, line)
	}
	if m["request_id"] != "req-42" || m["outcome"] != "deny" || m["reason"] != store.DenyMissingPermission {
		t.Fatalf("%v", m)
	}
	if m["client_ip"] != "10.0.0.1" || m["auth_type"] != store.CallerPAT {
		t.Fatalf("%v", m)
	}
	if m["token_id"] != "tok_abc" || m["audit_note"] != "missing_permission: /Routes/demo/x" {
		t.Fatalf("%v", m)
	}
	if m["channel"] != store.ChannelAPI {
		t.Fatalf("channel=%v", m["channel"])
	}
	if _, ok := m["console"]; !ok {
		t.Fatalf("missing console field: %v", m)
	}
}

func TestFileSinkReopen(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	dir := t.TempDir()
	path := filepath.Join(dir, "audit.jsonl")
	l := audit.New(audit.Options{Store: st, File: path, Buffer: 16})
	ctx, cancel := context.WithCancel(context.Background())
	l.Start(ctx)
	t.Cleanup(func() {
		cancel()
		l.Close()
	})

	l.Record(context.Background(), &store.AuditEvent{RequestID: "a", EventType: "request", Outcome: "allow"})
	waitFileNonEmpty(t, path)

	rotated := path + ".1"
	if err := os.Rename(path, rotated); err != nil {
		t.Fatal(err)
	}
	l.ReopenFile()
	l.Record(context.Background(), &store.AuditEvent{RequestID: "b", EventType: "request", Outcome: "allow"})
	waitFileNonEmpty(t, path)

	oldRaw, _ := os.ReadFile(rotated)
	newRaw, _ := os.ReadFile(path)
	if !strings.Contains(string(oldRaw), `"request_id":"a"`) {
		t.Fatalf("rotated=%s", oldRaw)
	}
	if !strings.Contains(string(newRaw), `"request_id":"b"`) {
		t.Fatalf("new=%s", newRaw)
	}
}

func TestSinkDropWhenFull(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// Buffer 1, never start worker → second enqueue drops.
	dir := t.TempDir()
	path := filepath.Join(dir, "audit.jsonl")
	l := audit.New(audit.Options{Store: st, File: path, Buffer: 1})
	l.Record(context.Background(), &store.AuditEvent{RequestID: "1", EventType: "request"})
	l.Record(context.Background(), &store.AuditEvent{RequestID: "2", EventType: "request"})
	if l.Dropped() == 0 {
		t.Fatal("expected drops when sink buffer full and worker not draining")
	}
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("len=%d", len(events))
	}
}

func TestAuthAndIAMEvents(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	l := audit.New(audit.Options{Store: st})
	l.Auth(context.Background(), "u1", "admin", "login", "POST", "127.0.0.1", map[string]string{"method": "local"})
	l.Auth(context.Background(), "", "nobody", "login.failed", "POST", "127.0.0.1", nil)
	l.Auth(context.Background(), "u1", "admin", "logout", "", "127.0.0.1", nil)
	l.IAM(context.Background(), "u1", "admin", "token.create", `created token "ci" (tok_1)`, map[string]string{"token_id": "t1"})
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	var iamNote, iamPath string
	for _, e := range events {
		types[e.EventType] = true
		if e.EventType == "iam" {
			iamNote = e.AuditNote
			iamPath = e.Path
		}
	}
	if !types["auth"] || !types["iam"] {
		t.Fatalf("%+v", events)
	}
	if iamPath != "token.create" || iamNote != `created token "ci" (tok_1)` {
		t.Fatalf("iam path=%q note=%q", iamPath, iamNote)
	}
	for _, e := range events {
		if e.EventType == "iam" && e.AppID != "iam" {
			t.Fatalf("iam app_id=%q", e.AppID)
		}
		if e.EventType == "auth" {
			if e.AppID != "auth" {
				t.Fatalf("auth app_id=%q", e.AppID)
			}
			if e.AuditNote == "" || e.AuditNote == e.Path {
				t.Fatalf("auth note should be readable, got %q for %s", e.AuditNote, e.Path)
			}
			if e.Path == "logout" {
				if e.Method != "" {
					t.Fatalf("auth event with no HTTP request should have empty method, got %q", e.Method)
				}
			} else if e.Method != "POST" {
				t.Fatalf("auth method=%q, want POST", e.Method)
			}
			if e.Method == "AUTH" {
				t.Fatalf("auth method must not be AUTH")
			}
		}
		if e.EventType == "iam" && e.Method != "" {
			t.Fatalf("iam helper without an HTTP request should leave method empty, got %q", e.Method)
		}
	}
}

func TestSanitizeRedactsSecrets(t *testing.T) {
	in := `minted gd_abcDEF123 and Bearer gd_abcDEF123 jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.sig password=hunter2`
	got := audit.Sanitize(in)
	for _, leak := range []string{"gd_abcDEF123", "hunter2", "eyJhbGciOiJIUzI1NiJ9"} {
		if strings.Contains(got, leak) {
			t.Fatalf("leaked %q in %q", leak, got)
		}
	}
}

func TestRecordSanitizesSecrets(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	l := audit.New(audit.Options{Store: st})
	l.Record(context.Background(), &store.AuditEvent{
		AuditNote:  "used gd_supersecrettokenvalue",
		DetailJSON: `{"token":"gd_supersecrettokenvalue"}`,
		EventType:  "request",
	})
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("%+v", events)
	}
	if strings.Contains(events[0].AuditNote, "gd_supersecrettokenvalue") || strings.Contains(events[0].DetailJSON, "gd_supersecrettokenvalue") {
		t.Fatalf("secret persisted: %+v", events[0])
	}
}

func TestDeleteAuditBefore(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	old := &store.AuditEvent{
		Timestamp: time.Now().UTC().Add(-48 * time.Hour),
		RequestID: "old", EventType: "request", Outcome: "allow",
	}
	fresh := &store.AuditEvent{
		Timestamp: time.Now().UTC(),
		RequestID: "new", EventType: "request", Outcome: "allow",
	}
	if err := st.InsertAudit(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertAudit(context.Background(), fresh); err != nil {
		t.Fatal(err)
	}
	n, err := st.DeleteAuditBefore(context.Background(), time.Now().UTC().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("deleted=%d", n)
	}
	events, err := st.ListAudit(context.Background(), store.AuditFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].RequestID != "new" {
		t.Fatalf("%+v", events)
	}
}

func waitFileNonEmpty(t *testing.T, path string) []byte {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(path)
		if err == nil && len(b) > 0 {
			return b
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", path)
	return nil
}
