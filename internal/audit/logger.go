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

	loginConsole func(returnPath string) string
}

type auditChannelKey struct{}
type auditConsoleKey struct{}

// WithChannel stores the Gateway-derived audit channel on ctx.
func WithChannel(ctx context.Context, channel string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if channel == "" {
		return ctx
	}
	return context.WithValue(ctx, auditChannelKey{}, channel)
}

// ChannelFromContext returns the audit channel stored by WithChannel.
func ChannelFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	channel, _ := ctx.Value(auditChannelKey{}).(string)
	return channel
}

// WithConsole stores the Gateway-derived audit console on ctx.
func WithConsole(ctx context.Context, console string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if console == "" {
		return ctx
	}
	return context.WithValue(ctx, auditConsoleKey{}, console)
}

// ConsoleFromContext returns the audit console stored by WithConsole.
func ConsoleFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	console, _ := ctx.Value(auditConsoleKey{}).(string)
	return console
}

// SetLoginConsole maps a validated login return path to an audit console id or direct.
func (l *Logger) SetLoginConsole(fn func(returnPath string) string) {
	if l == nil {
		return
	}
	l.loginConsole = fn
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
	e.AuditNote = LimitNote(e.AuditNote)
	e.DetailJSON = Sanitize(e.DetailJSON)
	e.ActorUsername = Sanitize(e.ActorUsername)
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
		"outcome":      e.Outcome,
		"client_ip":    e.SourceIP,
		"source_ip":    e.SourceIP,
		"latency_ms":   e.LatencyMS,
		"audit_note":   e.AuditNote,
		"event_type":   e.EventType,
		"channel":      e.Channel,
		"console":      e.Console,
	}
	if reason := store.AuditReason(e.AuditNote); reason != "" {
		payload["reason"] = reason
	}
	if e.DetailJSON != "" {
		var detail any
		if json.Unmarshal([]byte(e.DetailJSON), &detail) == nil {
			payload["detail"] = detail
		}
	}
	return json.Marshal(payload)
}

// Control-plane app_id values used so Audit Log Viewer filters can find
// Gateway and Core Docked App events. Proxied Docked App traffic keeps the
// Docked App instance id.
const (
	AppIAM       = "iam"
	AppInventory = "inventory"
	AppAudit     = "audit"
	AppAuth      = "auth"
	AppConsole   = "console"
)

// ControlEvent is a Gateway-authored mutation or auth lifecycle record.
type ControlEvent struct {
	ActorUserID   string
	ActorUsername string
	CallerType    string
	TokenID       string
	AppID         string
	Method        string
	Action        string
	Note          string
	ClientIP      string
	RequestID     string
	Status        int
	Outcome       string
	EventType     string
	Detail        any
	Channel       string
	Console       string
}

// IAM records an IAM mutation (event_type=iam) with app_id=iam.
// note is the human-readable audit_note shown in the Audit Log; action stays on Path.
func (l *Logger) IAM(ctx context.Context, actorUserID, actorUsername, action, note string, detail any) {
	l.Control(ctx, ControlEvent{
		ActorUserID: actorUserID, ActorUsername: actorUsername,
		AppID: AppIAM, Action: action, Note: note,
		EventType: "iam", Detail: detail,
	})
}

// Control records one Gateway control-plane event (IAM, inventory, console, or auth).
func (l *Logger) Control(ctx context.Context, ev ControlEvent) {
	if ev.Note == "" {
		ev.Note = ev.Action
	}
	if ev.CallerType == "" {
		ev.CallerType = store.CallerUser
	}
	if ev.Status == 0 {
		ev.Status = 200
	}
	if ev.Outcome == "" {
		ev.Outcome = store.OutcomeAllow
	}
	if ev.EventType == "" {
		ev.EventType = "iam"
	}
	if ev.AppID == "" {
		ev.AppID = AppIAM
	}
	if ev.Channel == "" {
		ev.Channel = ChannelFromContext(ctx)
	}
	if ev.Console == "" {
		ev.Console = ConsoleFromContext(ctx)
	}
	dj, _ := json.Marshal(ev.Detail)
	l.Record(ctx, &store.AuditEvent{
		RequestID:     ev.RequestID,
		ActorUserID:   ev.ActorUserID,
		ActorUsername: ev.ActorUsername,
		CallerType:    ev.CallerType,
		TokenID:       ev.TokenID,
		AppID:         ev.AppID,
		Method:        ev.Method,
		Path:          ev.Action,
		Status:        ev.Status,
		Outcome:       ev.Outcome,
		SourceIP:      ev.ClientIP,
		EventType:     ev.EventType,
		DetailJSON:    string(dj),
		AuditNote:     ev.Note,
		Channel:       ev.Channel,
		Console:       ev.Console,
	})
}

// Auth records a control-plane auth event (login, login.failed, logout, auth.denied).
// method is the HTTP method of the request that produced the event, or empty
// when no HTTP request sits behind it.
func (l *Logger) Auth(ctx context.Context, actorUserID, actorUsername, action, method, clientIP string, detail any) {
	outcome := store.OutcomeAllow
	status := 200
	note := AuthNote(action, actorUsername, detail)
	if action == "login.failed" || action == "auth.denied" {
		outcome = store.OutcomeDeny
		status = 401
		reason := denyReasonFromDetail(detail)
		if reason == "" {
			reason = store.DenyUnauthenticated
		}
		note = store.ReasonNote(reason, note)
	}
	channel := ChannelFromContext(ctx)
	if channel == "" {
		channel = store.ChannelWeb
	}
	console := ConsoleFromContext(ctx)
	if console == "" && channel == store.ChannelWeb && action == "login" {
		console = l.resolveLoginConsole(detail)
	}
	if console == "" && channel == store.ChannelWeb {
		console = store.ConsoleDirect
	}
	if channel != store.ChannelWeb {
		console = ""
	}
	l.Control(ctx, ControlEvent{
		ActorUserID: actorUserID, ActorUsername: actorUsername,
		AppID: AppAuth, Method: method, Action: action,
		Note: note, ClientIP: clientIP,
		Status: status, Outcome: outcome,
		EventType: "auth", Detail: detail, Channel: channel, Console: console,
	})
}

func (l *Logger) resolveLoginConsole(detail any) string {
	if l == nil || l.loginConsole == nil {
		return ""
	}
	return l.loginConsole(returnPathFromDetail(detail))
}

func returnPathFromDetail(detail any) string {
	switch d := detail.(type) {
	case map[string]string:
		return d["return"]
	case map[string]any:
		if v, ok := d["return"].(string); ok {
			return v
		}
	}
	return ""
}

func denyReasonFromDetail(detail any) string {
	switch d := detail.(type) {
	case map[string]string:
		return d["deny_reason"]
	case map[string]any:
		if v, ok := d["deny_reason"].(string); ok {
			return v
		}
	}
	return ""
}
