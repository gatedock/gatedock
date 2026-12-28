// Package audit writes SIEM-ready JSON audit events.
package audit

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

const defaultSinkBuffer = 1024

// Options configures optional off-box sinks. SQLite remains the always-on store.
type Options struct {
	Store  store.Store
	File   string // append JSON lines; empty disables
	Stdout bool   // JSON lines to stdout; off by default
	Buffer int    // sink channel capacity; drops when full
}

// Logger persists audit events to SQLite and optionally streams JSONL to sinks.
type Logger struct {
	store  store.Store
	stdout io.Writer
	file   *fileSink

	ch     chan []byte
	wg     sync.WaitGroup
	closed atomic.Bool
	drops  atomic.Uint64
}

// New creates a Logger. Call Start to run the sink worker (and optional SIGHUP reopen).
func New(opts Options) *Logger {
	buf := opts.Buffer
	if buf <= 0 {
		buf = defaultSinkBuffer
	}
	l := &Logger{
		store: opts.Store,
	}
	if opts.Stdout {
		l.stdout = os.Stdout
	}
	if opts.File != "" {
		fs, err := openFileSink(opts.File)
		if err != nil {
			log.Printf("audit file sink: open %q: %v (continuing without file sink)", opts.File, err)
		} else {
			l.file = fs
		}
	}
	if l.stdout != nil || l.file != nil {
		l.ch = make(chan []byte, buf)
	}
	return l
}

// Start runs the non-blocking sink worker until ctx is cancelled, then Close.
func (l *Logger) Start(ctx context.Context) {
	if l.ch == nil {
		return
	}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		l.sinkLoop(ctx)
	}()
}

func (l *Logger) sinkLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// Drain remaining without blocking forever.
			for {
				select {
				case line, ok := <-l.ch:
					if !ok {
						return
					}
					l.writeSinks(line)
				default:
					return
				}
			}
		case line, ok := <-l.ch:
			if !ok {
				return
			}
			l.writeSinks(line)
		}
	}
}

func (l *Logger) writeSinks(line []byte) {
	if l.stdout != nil {
		if _, err := l.stdout.Write(line); err != nil {
			log.Printf("audit stdout sink: %v", err)
		} else if _, err := l.stdout.Write([]byte{'\n'}); err != nil {
			log.Printf("audit stdout sink: %v", err)
		}
	}
	if l.file != nil {
		if err := l.file.WriteLine(line); err != nil {
			log.Printf("audit file sink: %v", err)
		}
	}
}

// ReopenFile reopens the audit file (e.g. after SIGHUP / logrotate without copytruncate).
func (l *Logger) ReopenFile() {
	if l.file == nil {
		return
	}
	if err := l.file.Reopen(); err != nil {
		log.Printf("audit file sink reopen: %v", err)
	}
}

// Close stops the sink worker and closes the file sink.
func (l *Logger) Close() {
	if !l.closed.CompareAndSwap(false, true) {
		return
	}
	if l.ch != nil {
		close(l.ch)
	}
	l.wg.Wait()
	if l.file != nil {
		_ = l.file.Close()
	}
}

// Dropped returns how many sink lines were dropped because the buffer was full.
func (l *Logger) Dropped() uint64 {
	return l.drops.Load()
}

// Record inserts one audit event into SQLite and enqueues JSONL for optional sinks.
// SQLite and sink failures are logged; they never return to the caller.
// The request context may already be canceled (client disconnect); SQLite insert
// uses WithoutCancel so audit rows are not dropped after a successful response.
func (l *Logger) Record(ctx context.Context, e *store.AuditEvent) {
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	if e.EventType == "" {
		e.EventType = "request"
	}
	if l.store != nil {
		if err := l.store.InsertAudit(context.WithoutCancel(ctx), e); err != nil {
			log.Printf("audit insert: %v", err)
		}
	}
	line, err := marshalEvent(e)
	if err != nil {
		log.Printf("audit marshal: %v", err)
		return
	}
	l.enqueue(line)
}

func (l *Logger) enqueue(line []byte) {
	if l.ch == nil || l.closed.Load() {
		return
	}
	select {
	case l.ch <- line:
	default:
		n := l.drops.Add(1)
		if n == 1 || n%100 == 0 {
			log.Printf("audit sink buffer full; dropped %d line(s)", n)
		}
	}
}

func marshalEvent(e *store.AuditEvent) ([]byte, error) {
	payload := map[string]any{
		"timestamp":         e.Timestamp.Format(time.RFC3339Nano),
		"request_id":        e.RequestID,
		"parent_request_id": e.ParentRequestID,
		"actor_user_id":     e.ActorUserID,
		"actor_username":    e.ActorUsername,
		"auth_type":         e.CallerType,
		"token_id":          e.TokenID,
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
		"client_ip":    e.SourceIP,
		"source_ip":    e.SourceIP,
		"latency_ms":   e.LatencyMS,
		"audit_note":   e.AuditNote,
		"event_type":   e.EventType,
	}
	if e.DenyReason != "" {
		payload["deny_reason"] = e.DenyReason
	}
	if e.DetailJSON != "" {
		var detail any
		if json.Unmarshal([]byte(e.DetailJSON), &detail) == nil {
			payload["detail"] = detail
		}
	}
	return json.Marshal(payload)
}

// IAM records an IAM mutation (event_type=iam).
// note is the human-readable audit_note shown in the Audit Log; action stays on Path.
func (l *Logger) IAM(ctx context.Context, actorUserID, actorUsername, action, note string, detail any) {
	dj, _ := json.Marshal(detail)
	if note == "" {
		note = action
	}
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
		AuditNote:     note,
	})
}

// Auth records a control-plane auth event (login, login.failed, logout).
func (l *Logger) Auth(ctx context.Context, actorUserID, actorUsername, action, clientIP string, detail any) {
	dj, _ := json.Marshal(detail)
	decision := "allow"
	status := 200
	if action == "login.failed" {
		decision = "deny"
		status = 401
	}
	l.Record(ctx, &store.AuditEvent{
		ActorUserID:   actorUserID,
		ActorUsername: actorUsername,
		CallerType:    store.CallerUser,
		AppID:         "auth",
		Method:        "AUTH",
		Path:          action,
		Status:        status,
		Decision:      decision,
		SourceIP:      clientIP,
		EventType:     "auth",
		DetailJSON:    string(dj),
		AuditNote:     action,
	})
}
