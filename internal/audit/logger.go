// Package audit writes SIEM-ready JSON audit events.
package audit

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

// Logger persists and streams audit events.
type Logger struct {
	Store  store.Store
	Stdout *log.Logger
}

// New creates a Logger that also emits JSON lines to stdout.
func New(st store.Store) *Logger {
	return &Logger{
		Store:  st,
		Stdout: log.New(os.Stdout, "", 0),
	}
}

// Record inserts and prints one audit event.
func (l *Logger) Record(ctx context.Context, e *store.AuditEvent) {
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	if e.EventType == "" {
		e.EventType = "request"
	}
	if err := l.Store.InsertAudit(ctx, e); err != nil {
		log.Printf("audit insert: %v", err)
	}
	payload := map[string]any{
		"timestamp":         e.Timestamp.Format(time.RFC3339Nano),
		"request_id":        e.RequestID,
		"parent_request_id": e.ParentRequestID,
		"actor": map[string]any{
			"user_id":     e.ActorUserID,
			"username":    e.ActorUsername,
			"caller_type": e.CallerType,
			"token_id":    e.TokenID,
		},
		"on_behalf_of": e.OnBehalfOf,
		"app_id":       e.AppID,
		"method":       e.Method,
		"path":         e.Path,
		"status":       e.Status,
		"decision":     e.Decision,
		"source_ip":    e.SourceIP,
		"latency_ms":   e.LatencyMS,
		"audit_note":   e.AuditNote,
		"event_type":   e.EventType,
	}
	if e.DetailJSON != "" {
		var detail any
		if json.Unmarshal([]byte(e.DetailJSON), &detail) == nil {
			payload["detail"] = detail
		}
	}
	b, _ := json.Marshal(payload)
	if l.Stdout != nil {
		l.Stdout.Println(string(b))
	}
}

// IAM records an IAM mutation.
func (l *Logger) IAM(ctx context.Context, actorUserID, actorUsername, action string, detail any) {
	dj, _ := json.Marshal(detail)
	l.Record(ctx, &store.AuditEvent{
		ActorUserID:   actorUserID,
		ActorUsername: actorUsername,
		CallerType:    store.CallerUser,
		AppID:         "iam",
		Method:        "IAM",
		Path:          action,
		Status:        200,
		Decision:      "allow",
		EventType:     "iam",
		DetailJSON:    string(dj),
		AuditNote:     action,
	})
}
