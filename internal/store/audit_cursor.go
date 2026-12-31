package store

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// AuditCursor is the keyset position of the last row in a page.
type AuditCursor struct {
	Sort  string `json:"s"`
	Desc  bool   `json:"d"`
	Value string `json:"v"`
	ID    int64  `json:"i"`
}

func auditSortColumn(sort string) string {
	switch sort {
	case "timestamp", "event_type", "actor_username", "app_id", "method", "path",
		"status", "outcome", "audit_note", "source_ip", "token_id", "on_behalf_of", "channel", "console", "id":
		return sort
	default:
		return "id"
	}
}

func auditSortDesc(filter AuditFilter) bool {
	if filter.Sort == "" {
		return true
	}
	return filter.Desc
}

// AuditCursorValue returns the sort-column value encoded in a cursor.
func AuditCursorValue(event AuditEvent, sort string) string {
	switch auditSortColumn(sort) {
	case "timestamp":
		return event.Timestamp.UTC().Format(time.RFC3339Nano)
	case "event_type":
		return event.EventType
	case "actor_username":
		return event.ActorUsername
	case "source_ip":
		return event.SourceIP
	case "token_id":
		return event.TokenID
	case "on_behalf_of":
		return event.OnBehalfOf
	case "app_id":
		return event.AppID
	case "method":
		return event.Method
	case "path":
		return event.Path
	case "status":
		return strconv.Itoa(event.Status)
	case "outcome":
		return event.Outcome
	case "audit_note":
		return event.AuditNote
	case "channel":
		return event.Channel
	case "console":
		return event.Console
	default:
		return strconv.FormatInt(event.ID, 10)
	}
}

// EncodeAuditCursor builds an opaque cursor for the last event in a page.
func EncodeAuditCursor(filter AuditFilter, event AuditEvent) string {
	sort := auditSortColumn(filter.Sort)
	payload, _ := json.Marshal(AuditCursor{
		Sort:  sort,
		Desc:  auditSortDesc(filter),
		Value: AuditCursorValue(event, sort),
		ID:    event.ID,
	})
	return base64.RawURLEncoding.EncodeToString(payload)
}

// DecodeAuditCursor parses an opaque cursor and checks it matches the current sort.
func DecodeAuditCursor(raw string, filter AuditFilter) (AuditCursor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return AuditCursor{}, fmt.Errorf("empty cursor")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return AuditCursor{}, fmt.Errorf("invalid cursor")
	}
	var cursor AuditCursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return AuditCursor{}, fmt.Errorf("invalid cursor")
	}
	if cursor.ID <= 0 || cursor.Sort == "" {
		return AuditCursor{}, fmt.Errorf("invalid cursor")
	}
	if cursor.Sort != auditSortColumn(filter.Sort) || cursor.Desc != auditSortDesc(filter) {
		return AuditCursor{}, fmt.Errorf("invalid cursor")
	}
	return cursor, nil
}
