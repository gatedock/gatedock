package sqldb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gatedock/gatedock/internal/store"
	"github.com/jmoiron/sqlx"
)

// --- Sessions ---

func (s *DB) CreateSession(ctx context.Context, sess *store.Session) error {
	_, err := s.exec(ctx, `
INSERT INTO sessions (id, user_id, created_at, expires_at, last_seen, ip, user_agent)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sess.ID, sess.UserID, fmtTime(sess.CreatedAt), fmtTime(sess.ExpiresAt), fmtTime(sess.LastSeen), sess.IP, sess.UserAgent)
	return err
}

func (s *DB) GetSession(ctx context.Context, id string) (*store.Session, error) {
	var sess store.Session
	var created, expires, lastSeen string
	err := s.queryRow(ctx, `SELECT id, user_id, created_at, expires_at, last_seen, ip, user_agent FROM sessions WHERE id=?`, id).
		Scan(&sess.ID, &sess.UserID, &created, &expires, &lastSeen, &sess.IP, &sess.UserAgent)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sess.CreatedAt = parseTime(created)
	sess.ExpiresAt = parseTime(expires)
	sess.LastSeen = parseTime(lastSeen)
	return &sess, nil
}

func (s *DB) TouchSession(ctx context.Context, id string, lastSeen time.Time) error {
	_, err := s.exec(ctx, `UPDATE sessions SET last_seen=? WHERE id=?`, fmtTime(lastSeen), id)
	return err
}

func (s *DB) DeleteSession(ctx context.Context, id string) error {
	_, err := s.exec(ctx, `DELETE FROM sessions WHERE id=?`, id)
	return err
}

func (s *DB) DeleteUserSessions(ctx context.Context, userID string) error {
	_, err := s.exec(ctx, `DELETE FROM sessions WHERE user_id=?`, userID)
	return err
}

// --- Tokens ---

func (s *DB) CreateToken(ctx context.Context, t *store.APIToken) error {
	var exp, rev, used any
	if t.ExpiresAt != nil {
		exp = fmtTime(*t.ExpiresAt)
	}
	if t.RevokedAt != nil {
		rev = fmtTime(*t.RevokedAt)
	}
	if t.LastUsedAt != nil {
		used = fmtTime(*t.LastUsedAt)
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO api_tokens (id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, t.Name, t.TokenHash, t.Prefix, t.OwnerType, t.OwnerID, t.ScopesJSON, exp, rev, used, fmtTime(t.CreatedAt), t.CreatedBy)
		return err
	})
}

func (s *DB) GetTokenByHash(ctx context.Context, hash string) (*store.APIToken, error) {
	return s.scanToken(s.queryRow(ctx, `
SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by
FROM api_tokens WHERE token_hash=?`, hash))
}

func (s *DB) GetToken(ctx context.Context, id string) (*store.APIToken, error) {
	return s.scanToken(s.queryRow(ctx, `
SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by
FROM api_tokens WHERE id=?`, id))
}

func (s *DB) scanToken(row *sql.Row) (*store.APIToken, error) {
	var t store.APIToken
	var exp, rev, used sql.NullString
	var created string
	err := row.Scan(&t.ID, &t.Name, &t.TokenHash, &t.Prefix, &t.OwnerType, &t.OwnerID, &t.ScopesJSON, &exp, &rev, &used, &created, &t.CreatedBy)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.ExpiresAt = parseTimePtr(exp)
	t.RevokedAt = parseTimePtr(rev)
	t.LastUsedAt = parseTimePtr(used)
	t.CreatedAt = parseTime(created)
	return &t, nil
}

func (s *DB) ListTokens(ctx context.Context, filter store.TokenFilter) ([]store.APIToken, error) {
	q := `SELECT id, name, token_hash, prefix, owner_type, owner_id, scopes_json, expires_at, revoked_at, last_used_at, created_at, created_by FROM api_tokens WHERE 1=1`
	var args []any
	if filter.OwnerType != "" {
		q += ` AND owner_type=?`
		args = append(args, filter.OwnerType)
	}
	if filter.OwnerID != "" {
		q += ` AND owner_id=?`
		args = append(args, filter.OwnerID)
	}
	if !filter.IncludeRevoked {
		q += ` AND revoked_at IS NULL`
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.APIToken
	for rows.Next() {
		var t store.APIToken
		var exp, rev, used sql.NullString
		var created string
		if err := rows.Scan(&t.ID, &t.Name, &t.TokenHash, &t.Prefix, &t.OwnerType, &t.OwnerID, &t.ScopesJSON, &exp, &rev, &used, &created, &t.CreatedBy); err != nil {
			return nil, err
		}
		t.ExpiresAt = parseTimePtr(exp)
		t.RevokedAt = parseTimePtr(rev)
		t.LastUsedAt = parseTimePtr(used)
		t.CreatedAt = parseTime(created)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *DB) RevokeToken(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE api_tokens SET revoked_at=? WHERE id=? AND revoked_at IS NULL`, fmtTime(now()), id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}

func (s *DB) TouchToken(ctx context.Context, id string, lastUsed time.Time) error {
	_, err := s.exec(ctx, `UPDATE api_tokens SET last_used_at=? WHERE id=?`, fmtTime(lastUsed), id)
	return err
}

// --- Docked Apps ---

func (s *DB) CreateDockedApp(ctx context.Context, a *store.DockedApp) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now()
	}
	a.UpdatedAt = now()
	var last any
	if a.LastDiscoveryAt != nil {
		last = fmtTime(*a.LastDiscoveryAt)
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO docked_apps (id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.BaseURL, a.DiscoveryPath, a.DiscoveryKey, a.NavPrefix, a.CategoryOverride, boolInt(a.Core), boolInt(a.Enabled),
			a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON, last, boolInt(a.Stale), boolInt(a.Healthy), a.HealthMessage,
			fmtTime(a.CreatedAt), fmtTime(a.UpdatedAt))
		return err
	})
}

func (s *DB) GetDockedApp(ctx context.Context, id string) (*store.DockedApp, error) {
	row := s.queryRow(ctx, `
SELECT id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at
FROM docked_apps WHERE id=?`, id)
	return scanDockedApp(row)
}

func scanDockedApp(row *sql.Row) (*store.DockedApp, error) {
	var a store.DockedApp
	var core, enabled, stale, healthy int
	var last sql.NullString
	var created, updated string
	err := row.Scan(&a.ID, &a.BaseURL, &a.DiscoveryPath, &a.DiscoveryKey, &a.NavPrefix, &a.CategoryOverride,
		&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &last, &stale, &healthy, &a.HealthMessage, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.Core = core != 0
	a.Enabled = enabled != 0
	a.Stale = stale != 0
	a.Healthy = healthy != 0
	a.LastDiscoveryAt = parseTimePtr(last)
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return &a, nil
}

func (s *DB) ListDockedApps(ctx context.Context) ([]store.DockedApp, error) {
	rows, err := s.query(ctx, `
SELECT id, base_url, discovery_path, discovery_key, nav_prefix, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, last_discovery_at, stale, healthy, health_message, created_at, updated_at
FROM docked_apps ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.DockedApp
	for rows.Next() {
		var a store.DockedApp
		var core, enabled, stale, healthy int
		var last sql.NullString
		var created, updated string
		if err := rows.Scan(&a.ID, &a.BaseURL, &a.DiscoveryPath, &a.DiscoveryKey, &a.NavPrefix, &a.CategoryOverride,
			&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &last, &stale, &healthy, &a.HealthMessage, &created, &updated); err != nil {
			return nil, err
		}
		a.Core = core != 0
		a.Enabled = enabled != 0
		a.Stale = stale != 0
		a.Healthy = healthy != 0
		a.LastDiscoveryAt = parseTimePtr(last)
		a.CreatedAt = parseTime(created)
		a.UpdatedAt = parseTime(updated)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *DB) UpdateDockedApp(ctx context.Context, a *store.DockedApp) error {
	a.UpdatedAt = now()
	var last any
	if a.LastDiscoveryAt != nil {
		last = fmtTime(*a.LastDiscoveryAt)
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `
UPDATE docked_apps SET base_url=?, discovery_path=?, discovery_key=?, nav_prefix=?, category_override=?,
  core=?, enabled=?, discovery_json=?, permissions_json=?, openapi_json=?, last_discovery_at=?, stale=?, healthy=?, health_message=?, updated_at=?
WHERE id=?`,
			a.BaseURL, a.DiscoveryPath, a.DiscoveryKey, a.NavPrefix, a.CategoryOverride,
			boolInt(a.Core), boolInt(a.Enabled), a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON, last,
			boolInt(a.Stale), boolInt(a.Healthy), a.HealthMessage, fmtTime(a.UpdatedAt), a.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}

func (s *DB) DeleteDockedApp(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `DELETE FROM docked_apps WHERE id=?`, id)
		return err
	})
}

// --- User preferences ---

func (s *DB) ListUserPreferences(ctx context.Context, userID, namespace string) ([]store.UserPreference, error) {
	var (
		rows *sql.Rows
		err  error
	)
	key := s.keyCol()
	if namespace == "" {
		rows, err = s.query(ctx, `
SELECT namespace, `+key+`, value_json, updated_at FROM user_preferences
WHERE user_id=? ORDER BY namespace, `+key, userID)
	} else {
		rows, err = s.query(ctx, `
SELECT namespace, `+key+`, value_json, updated_at FROM user_preferences
WHERE user_id=? AND namespace=? ORDER BY `+key, userID, namespace)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.UserPreference
	for rows.Next() {
		var (
			p   store.UserPreference
			raw string
			ts  string
		)
		if err := rows.Scan(&p.Namespace, &p.Key, &raw, &ts); err != nil {
			return nil, err
		}
		p.Value = json.RawMessage(raw)
		p.UpdatedAt = parseTime(ts)
		out = append(out, p)
	}
	if out == nil {
		out = []store.UserPreference{}
	}
	return out, rows.Err()
}

func (s *DB) UpsertUserPreferences(ctx context.Context, userID, namespace string, values map[string]json.RawMessage) error {
	if namespace == "" {
		return fmt.Errorf("namespace required")
	}
	if len(values) == 0 {
		return nil
	}
	return s.withTx(ctx, func(tx *sqlx.Tx) error {
		ts := fmtTime(now())
		q := s.dialect.PreferencesUpsertSQL(s.keyCol())
		for key, raw := range values {
			if key == "" {
				return fmt.Errorf("preference key required")
			}
			if len(raw) == 0 {
				raw = json.RawMessage("null")
			}
			if !json.Valid(raw) {
				return fmt.Errorf("invalid JSON for key %q", key)
			}
			if _, err := s.txExec(ctx, tx, q, userID, namespace, key, string(raw), ts); err != nil {
				return err
			}
		}
		return nil
	})
}

// --- Pins ---

func (s *DB) ListPins(ctx context.Context, userID string) ([]store.Pin, error) {
	rows, err := s.query(ctx, `SELECT app_id, path, label, category, pin_order FROM pins WHERE user_id=? ORDER BY pin_order, label`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Pin
	for rows.Next() {
		var p store.Pin
		if err := rows.Scan(&p.AppID, &p.Path, &p.Label, &p.Category, &p.Order); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *DB) SetPins(ctx context.Context, userID string, pins []store.Pin) error {
	return s.withTx(ctx, func(tx *sqlx.Tx) error {
		if _, err := s.txExec(ctx, tx, `DELETE FROM pins WHERE user_id=?`, userID); err != nil {
			return err
		}
		for i, p := range pins {
			order := p.Order
			if order == 0 {
				order = i
			}
			if _, err := s.txExec(ctx, tx, `INSERT INTO pins (user_id, app_id, path, label, category, pin_order) VALUES (?, ?, ?, ?, ?, ?)`,
				userID, p.AppID, p.Path, p.Label, p.Category, order); err != nil {
				return err
			}
		}
		return nil
	})
}

// --- Audit ---

func (s *DB) InsertAudit(ctx context.Context, e *store.AuditEvent) error {
	if e.Timestamp.IsZero() {
		e.Timestamp = now()
	}
	args := []any{
		fmtTime(e.Timestamp), e.RequestID, e.ParentRequestID, e.ActorUserID, e.ActorUsername, e.CallerType, e.TokenID,
		e.OnBehalfOf, e.AppID, e.Method, e.Path, e.Status, e.Decision, e.DenyReason, e.SourceIP, e.LatencyMS, e.AuditNote, e.EventType, e.DetailJSON,
	}
	insert := `
INSERT INTO audit_events (timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, decision, deny_reason, source_ip, latency_ms, audit_note, event_type, detail_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	if !s.dialect.SupportsLastInsertID() {
		var id int64
		if err := s.queryRow(ctx, insert+` RETURNING id`, args...).Scan(&id); err != nil {
			return err
		}
		e.ID = id
		return nil
	}
	res, err := s.exec(ctx, insert, args...)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	e.ID = id
	return nil
}

func (s *DB) ListAudit(ctx context.Context, filter store.AuditFilter) ([]store.AuditEvent, error) {
	q := `SELECT id, timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, decision, deny_reason, source_ip, latency_ms, audit_note, event_type, detail_json
FROM audit_events WHERE 1=1`
	var args []any
	if filter.UserID != "" {
		q += ` AND actor_user_id=?`
		args = append(args, filter.UserID)
	}
	if filter.AppID != "" {
		q += ` AND app_id=?`
		args = append(args, filter.AppID)
	}
	if filter.Decision != "" {
		q += ` AND decision=?`
		args = append(args, filter.Decision)
	}
	if filter.Path != "" {
		q += ` AND path LIKE ?`
		args = append(args, "%"+filter.Path+"%")
	}
	if filter.AuditNote != "" {
		q += ` AND audit_note LIKE ?`
		args = append(args, "%"+filter.AuditNote+"%")
	}
	q += ` ORDER BY id DESC`
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	q += fmt.Sprintf(` LIMIT %d`, limit)
	if filter.Offset > 0 {
		q += fmt.Sprintf(` OFFSET %d`, filter.Offset)
	}
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.AuditEvent
	for rows.Next() {
		var e store.AuditEvent
		var ts string
		if err := rows.Scan(&e.ID, &ts, &e.RequestID, &e.ParentRequestID, &e.ActorUserID, &e.ActorUsername, &e.CallerType, &e.TokenID,
			&e.OnBehalfOf, &e.AppID, &e.Method, &e.Path, &e.Status, &e.Decision, &e.DenyReason, &e.SourceIP, &e.LatencyMS, &e.AuditNote, &e.EventType, &e.DetailJSON); err != nil {
			return nil, err
		}
		e.Timestamp = parseTime(ts)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *DB) DeleteAuditBefore(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.exec(ctx, `DELETE FROM audit_events WHERE timestamp < ?`, fmtTime(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// --- Service accounts ---

func (s *DB) CreateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	if sa.CreatedAt.IsZero() {
		sa.CreatedAt = now()
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `INSERT INTO service_accounts (id, name, description, disabled, created_at) VALUES (?, ?, ?, ?, ?)`,
			sa.ID, sa.Name, sa.Description, boolInt(sa.Disabled), fmtTime(sa.CreatedAt))
		return err
	})
}

func (s *DB) GetServiceAccount(ctx context.Context, id string) (*store.ServiceAccount, error) {
	var sa store.ServiceAccount
	var disabled int
	var created string
	err := s.queryRow(ctx, `SELECT id, name, description, disabled, created_at FROM service_accounts WHERE id=?`, id).
		Scan(&sa.ID, &sa.Name, &sa.Description, &disabled, &created)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sa.Disabled = disabled != 0
	sa.CreatedAt = parseTime(created)
	return &sa, nil
}

func (s *DB) ListServiceAccounts(ctx context.Context) ([]store.ServiceAccount, error) {
	rows, err := s.query(ctx, `SELECT id, name, description, disabled, created_at FROM service_accounts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ServiceAccount
	for rows.Next() {
		var sa store.ServiceAccount
		var disabled int
		var created string
		if err := rows.Scan(&sa.ID, &sa.Name, &sa.Description, &disabled, &created); err != nil {
			return nil, err
		}
		sa.Disabled = disabled != 0
		sa.CreatedAt = parseTime(created)
		out = append(out, sa)
	}
	return out, rows.Err()
}

func (s *DB) UpdateServiceAccount(ctx context.Context, sa *store.ServiceAccount) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE service_accounts SET name=?, description=?, disabled=? WHERE id=?`,
			sa.Name, sa.Description, boolInt(sa.Disabled), sa.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return nil
	})
}
