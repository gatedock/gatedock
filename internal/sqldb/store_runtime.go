package sqldb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/iam"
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
	if t.PrincipalID == "" {
		t.PrincipalID = t.OwnerID
	}
	if t.OwnerID == "" {
		t.OwnerID = t.PrincipalID
	}
	if t.ID == "" {
		t.ID = iam.NewTokenID()
	}
	var exp, rev, used, scopes any
	if t.ExpiresAt != nil {
		exp = fmtTime(*t.ExpiresAt)
	}
	if t.RevokedAt != nil {
		rev = fmtTime(*t.RevokedAt)
	}
	if t.LastUsedAt != nil {
		used = fmtTime(*t.LastUsedAt)
	}
	if strings.TrimSpace(t.ScopesJSON) != "" && t.ScopesJSON != "null" {
		scopes = t.ScopesJSON
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now()
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		_, err := s.txExec(ctx, tx, `
INSERT INTO api_tokens (id, principal_id, name, description, token_prefix, token_hash, scopes_json, expires_at, revoked_at, last_used_at, created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, t.PrincipalID, t.Name, t.Description, t.Prefix, t.TokenHash, scopes, exp, rev, used, nullStr(t.CreatedBy), fmtTime(t.CreatedAt))
		return err
	})
}

func (s *DB) GetTokenByHash(ctx context.Context, hash string) (*store.APIToken, error) {
	return s.scanToken(s.queryRow(ctx, `
SELECT t.id, t.name, t.description, t.token_hash, t.token_prefix, t.principal_id, t.scopes_json, t.scopes_updated_at, t.expires_at, t.revoked_at, t.last_used_at, t.created_at, t.created_by, p.type
FROM api_tokens t JOIN principals p ON p.id = t.principal_id WHERE t.token_hash=?`, hash))
}

func (s *DB) GetToken(ctx context.Context, id string) (*store.APIToken, error) {
	return s.scanToken(s.queryRow(ctx, `
SELECT t.id, t.name, t.description, t.token_hash, t.token_prefix, t.principal_id, t.scopes_json, t.scopes_updated_at, t.expires_at, t.revoked_at, t.last_used_at, t.created_at, t.created_by, p.type
FROM api_tokens t JOIN principals p ON p.id = t.principal_id WHERE t.id=?`, id))
}

func (s *DB) scanToken(row *sql.Row) (*store.APIToken, error) {
	var t store.APIToken
	var exp, rev, used, scopes, scopesUpdated, createdBy, description sql.NullString
	var created string
	err := row.Scan(&t.ID, &t.Name, &description, &t.TokenHash, &t.Prefix, &t.PrincipalID, &scopes, &scopesUpdated, &exp, &rev, &used, &created, &createdBy, &t.OwnerType)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.OwnerID = t.PrincipalID
	t.Description = deref(description)
	t.ScopesJSON = deref(scopes)
	t.CreatedBy = deref(createdBy)
	t.ScopesUpdatedAt = parseTimePtr(scopesUpdated)
	t.ExpiresAt = parseTimePtr(exp)
	t.RevokedAt = parseTimePtr(rev)
	t.LastUsedAt = parseTimePtr(used)
	t.CreatedAt = parseTime(created)
	return &t, nil
}

func (s *DB) ListTokens(ctx context.Context, filter store.TokenFilter) ([]store.APIToken, error) {
	q := `SELECT t.id, t.name, t.description, t.token_hash, t.token_prefix, t.principal_id, t.scopes_json, t.scopes_updated_at, t.expires_at, t.revoked_at, t.last_used_at, t.created_at, t.created_by, p.type
FROM api_tokens t JOIN principals p ON p.id = t.principal_id WHERE 1=1`
	var args []any
	if filter.OwnerType != "" {
		q += ` AND p.type=?`
		args = append(args, normalizePrincipalType(filter.OwnerType))
	}
	if filter.OwnerID != "" {
		q += ` AND t.principal_id=?`
		args = append(args, filter.OwnerID)
	}
	if !filter.IncludeRevoked {
		q += ` AND t.revoked_at IS NULL`
	}
	q += ` ORDER BY t.created_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.APIToken
	for rows.Next() {
		var t store.APIToken
		var exp, rev, used, scopes, scopesUpdated, createdBy, description sql.NullString
		var created string
		if err := rows.Scan(&t.ID, &t.Name, &description, &t.TokenHash, &t.Prefix, &t.PrincipalID, &scopes, &scopesUpdated, &exp, &rev, &used, &created, &createdBy, &t.OwnerType); err != nil {
			return nil, err
		}
		t.OwnerID = t.PrincipalID
		t.Description = deref(description)
		t.ScopesJSON = deref(scopes)
		t.CreatedBy = deref(createdBy)
		t.ScopesUpdatedAt = parseTimePtr(scopesUpdated)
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

func (s *DB) DeleteToken(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `DELETE FROM api_tokens WHERE id=?`, id)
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

func (s *DB) UpdateTokenScopes(ctx context.Context, id, scopesJSON string, updatedAt time.Time) error {
	var scopes any
	if strings.TrimSpace(scopesJSON) != "" && scopesJSON != "null" {
		scopes = scopesJSON
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		res, err := s.txExec(ctx, tx, `UPDATE api_tokens SET scopes_json=?, scopes_updated_at=? WHERE id=? AND revoked_at IS NULL`, scopes, fmtTime(updatedAt), id)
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
INSERT INTO docked_apps (id, base_url, metadata_url, metadata_etag, nav_label_override, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, app_version, default_ui_mode, provides_json, requires_json, packages_json,
  last_discovery_at, healthy, health_failures, health_message, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.BaseURL, nullIfEmpty(a.MetadataURL), nullIfEmpty(a.MetadataETag), a.NavLabelOverride, a.CategoryOverride, boolInt(a.Core), boolInt(a.Enabled),
			a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON, a.AppVersion, defaultUIMode(a.DefaultUIMode), jsonOrEmptyArray(a.ProvidesJSON), jsonOrEmptyArray(a.RequiresJSON), jsonOrEmptyArray(a.PackagesJSON),
			last, boolInt(a.Healthy), a.HealthFailures, a.HealthMessage,
			fmtTime(a.CreatedAt), fmtTime(a.UpdatedAt))
		if err != nil {
			return err
		}
		return s.upsertAppPrincipalTx(ctx, tx, a)
	})
}

func (s *DB) GetDockedApp(ctx context.Context, id string) (*store.DockedApp, error) {
	row := s.queryRow(ctx, `
SELECT id, base_url, metadata_url, metadata_etag, nav_label_override, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, app_version, default_ui_mode, provides_json, requires_json, packages_json,
  last_discovery_at, healthy, health_failures, health_message, created_at, updated_at
FROM docked_apps WHERE id=?`, id)
	return scanDockedApp(row)
}

func scanDockedApp(row *sql.Row) (*store.DockedApp, error) {
	var a store.DockedApp
	var core, enabled, healthy int
	var last, metadataURL, metadataETag sql.NullString
	var created, updated string
	err := row.Scan(&a.ID, &a.BaseURL, &metadataURL, &metadataETag, &a.NavLabelOverride, &a.CategoryOverride,
		&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &a.AppVersion, &a.DefaultUIMode, &a.ProvidesJSON, &a.RequiresJSON, &a.PackagesJSON,
		&last, &healthy, &a.HealthFailures, &a.HealthMessage, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.MetadataURL = metadataURL.String
	a.MetadataETag = metadataETag.String
	a.Core = core != 0
	a.Enabled = enabled != 0
	a.Healthy = healthy != 0
	a.LastDiscoveryAt = parseTimePtr(last)
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return &a, nil
}

func (s *DB) ListDockedApps(ctx context.Context) ([]store.DockedApp, error) {
	rows, err := s.query(ctx, `
SELECT id, base_url, metadata_url, metadata_etag, nav_label_override, category_override, core, enabled,
  discovery_json, permissions_json, openapi_json, app_version, default_ui_mode, provides_json, requires_json, packages_json,
  last_discovery_at, healthy, health_failures, health_message, created_at, updated_at
FROM docked_apps ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.DockedApp
	for rows.Next() {
		var a store.DockedApp
		var core, enabled, healthy int
		var last, metadataURL, metadataETag sql.NullString
		var created, updated string
		if err := rows.Scan(&a.ID, &a.BaseURL, &metadataURL, &metadataETag, &a.NavLabelOverride, &a.CategoryOverride,
			&core, &enabled, &a.DiscoveryJSON, &a.PermissionsJSON, &a.OpenAPIJSON, &a.AppVersion, &a.DefaultUIMode, &a.ProvidesJSON, &a.RequiresJSON, &a.PackagesJSON,
			&last, &healthy, &a.HealthFailures, &a.HealthMessage, &created, &updated); err != nil {
			return nil, err
		}
		a.MetadataURL = metadataURL.String
		a.MetadataETag = metadataETag.String
		a.Core = core != 0
		a.Enabled = enabled != 0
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
UPDATE docked_apps SET base_url=?, metadata_url=?, metadata_etag=?, nav_label_override=?, category_override=?,
  core=?, enabled=?, discovery_json=?, permissions_json=?, openapi_json=?, app_version=?, default_ui_mode=?,
  provides_json=?, requires_json=?, packages_json=?, last_discovery_at=?, healthy=?, health_failures=?, health_message=?, updated_at=?
WHERE id=?`,
			a.BaseURL, nullIfEmpty(a.MetadataURL), nullIfEmpty(a.MetadataETag), a.NavLabelOverride, a.CategoryOverride,
			boolInt(a.Core), boolInt(a.Enabled), a.DiscoveryJSON, a.PermissionsJSON, a.OpenAPIJSON,
			a.AppVersion, defaultUIMode(a.DefaultUIMode), jsonOrEmptyArray(a.ProvidesJSON), jsonOrEmptyArray(a.RequiresJSON), jsonOrEmptyArray(a.PackagesJSON), last,
			boolInt(a.Healthy), a.HealthFailures, a.HealthMessage, fmtTime(a.UpdatedAt), a.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return store.ErrNotFound
		}
		return s.upsertAppPrincipalTx(ctx, tx, a)
	})
}

func (s *DB) DeleteDockedApp(ctx context.Context, id string) error {
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		if _, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE type=? AND managed_by=?`, store.PrincipalRole, id); err != nil {
			return err
		}
		if _, err := s.txExec(ctx, tx, `DELETE FROM principals WHERE id=? AND type=?`, id, store.PrincipalApp); err != nil {
			return err
		}
		_, err := s.txExec(ctx, tx, `DELETE FROM docked_apps WHERE id=?`, id)
		return err
	})
}

func appPrincipalEnabled() bool {
	// Disable is computed at snapshot time from docked_apps.enabled.
	// The stored App principal stays enabled so re-enabling needs no flag flip.
	return true
}

func (s *DB) upsertAppPrincipalTx(ctx context.Context, tx *sqlx.Tx, a *store.DockedApp) error {
	if a == nil || a.ID == "" {
		return fmt.Errorf("app id required")
	}
	var typ string
	err := tx.QueryRowContext(ctx, s.rebind(`SELECT type FROM principals WHERE id=?`), a.ID).Scan(&typ)
	enabled := s.enabledArg(appPrincipalEnabled())
	ts := fmtTime(now())
	created := fmtTime(a.CreatedAt)
	if created == "" {
		created = ts
	}
	if err == sql.ErrNoRows {
		_, err = s.txExec(ctx, tx, `
INSERT INTO principals (id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at)
VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, NULL, ?, ?)`,
			a.ID, store.PrincipalApp, a.ID, a.ID, enabled, nullStr(a.BaseURL), created, ts)
		return err
	}
	if err != nil {
		return err
	}
	if typ != store.PrincipalApp {
		return fmt.Errorf("principal id %s is already used", a.ID)
	}
	_, err = s.txExec(ctx, tx, `UPDATE principals SET slug=?, display_name=?, description=?, enabled=?, updated_at=? WHERE id=? AND type=?`,
		a.ID, a.ID, nullStr(a.BaseURL), enabled, ts, a.ID, store.PrincipalApp)
	return err
}

// EnsureAppPrincipals inserts or updates an IAM principal for every Docked App.
// Grants, tokens, and membership edges all key off principals(id).
func (s *DB) EnsureAppPrincipals(ctx context.Context) error {
	apps, err := s.ListDockedApps(ctx)
	if err != nil {
		return err
	}
	if len(apps) == 0 {
		return nil
	}
	return s.withTx(ctx, func(tx *sqlx.Tx) error {
		changed := false
		for i := range apps {
			need, err := s.appPrincipalNeedsUpsertTx(ctx, tx, &apps[i])
			if err != nil {
				return err
			}
			if !need {
				continue
			}
			if err := s.upsertAppPrincipalTx(ctx, tx, &apps[i]); err != nil {
				return err
			}
			changed = true
		}
		if !changed {
			return nil
		}
		return s.bumpPolicy(ctx, tx)
	})
}

func (s *DB) appPrincipalNeedsUpsertTx(ctx context.Context, tx *sqlx.Tx, a *store.DockedApp) (bool, error) {
	var typ, slug, display string
	var enabled sqlBool
	var desc sql.NullString
	err := tx.QueryRowContext(ctx, s.rebind(`SELECT type, slug, display_name, enabled, description FROM principals WHERE id=?`), a.ID).
		Scan(&typ, &slug, &display, &enabled, &desc)
	if err == sql.ErrNoRows {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if typ != store.PrincipalApp {
		return false, fmt.Errorf("principal id %s is already used", a.ID)
	}
	wantDesc := a.BaseURL
	gotDesc := ""
	if desc.Valid {
		gotDesc = desc.String
	}
	if slug != a.ID || display != a.ID || enabled.B != appPrincipalEnabled() || gotDesc != wantDesc {
		return true, nil
	}
	return false, nil
}

func (s *DB) ensureAppPrincipal(ctx context.Context, appID string) error {
	app, err := s.GetDockedApp(ctx, appID)
	if err != nil {
		return err
	}
	return s.withPolicyTx(ctx, func(tx *sqlx.Tx) error {
		return s.upsertAppPrincipalTx(ctx, tx, app)
	})
}

func (s *DB) ensurePrincipalExists(ctx context.Context, principalID string) error {
	_, err := s.GetPrincipal(ctx, principalID)
	if err == nil {
		return nil
	}
	if err != store.ErrNotFound {
		return err
	}
	if err := s.ensureAppPrincipal(ctx, principalID); err != nil {
		if err == store.ErrNotFound {
			return store.ErrNotFound
		}
		return err
	}
	return nil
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

func (s *DB) GetUserPreference(ctx context.Context, userID, namespace, key string) (*store.UserPreference, error) {
	var (
		p   store.UserPreference
		raw string
		ts  string
	)
	err := s.queryRow(ctx, `
SELECT namespace, `+s.keyCol()+`, value_json, updated_at FROM user_preferences
WHERE user_id=? AND namespace=? AND `+s.keyCol()+`=?`, userID, namespace, key).
		Scan(&p.Namespace, &p.Key, &raw, &ts)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Value = json.RawMessage(raw)
	p.UpdatedAt = parseTime(ts)
	return &p, nil
}

func (s *DB) PutUserPreference(ctx context.Context, userID, namespace, key string, value json.RawMessage) error {
	if namespace == "" {
		return fmt.Errorf("namespace required")
	}
	if key == "" {
		return fmt.Errorf("preference key required")
	}
	if len(value) == 0 {
		value = json.RawMessage("null")
	}
	if !json.Valid(value) {
		return fmt.Errorf("invalid JSON for key %q", key)
	}
	_, err := s.exec(ctx, s.dialect.PreferencesUpsertSQL(s.keyCol()), userID, namespace, key, string(value), fmtTime(now()))
	return err
}

func (s *DB) DeleteUserPreference(ctx context.Context, userID, namespace, key string) error {
	res, err := s.exec(ctx, `DELETE FROM user_preferences WHERE user_id=? AND namespace=? AND `+s.keyCol()+`=?`, userID, namespace, key)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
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
		e.OnBehalfOf, e.AppID, e.Method, e.Path, e.Status, e.Outcome, e.SourceIP, e.LatencyMS, e.AuditNote, e.EventType, e.DetailJSON, e.Channel, e.Console,
	}
	insert := `
INSERT INTO audit_events (timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, outcome, source_ip, latency_ms, audit_note, event_type, detail_json, channel, console)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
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

func auditStatusClassRange(class string) (min, max int, ok bool) {
	switch strings.ToLower(strings.TrimSpace(class)) {
	case "2xx":
		return 200, 299, true
	case "3xx":
		return 300, 399, true
	case "4xx":
		return 400, 499, true
	case "5xx":
		return 500, 599, true
	default:
		return 0, 0, false
	}
}

func auditSortColumn(sort string) string {
	switch sort {
	case "timestamp", "event_type", "actor_username", "caller_type", "channel", "console", "app_id", "method", "path",
		"status", "outcome", "audit_note", "source_ip", "token_id", "on_behalf_of", "id":
		return sort
	default:
		return "id"
	}
}

func auditCursorArg(col, value string) any {
	if col == "status" || col == "id" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return value
		}
		return n
	}
	return value
}

func (s *DB) auditWhere(filter store.AuditFilter) (string, []any) {
	q := ` WHERE 1=1`
	var args []any
	if filter.UserID != "" {
		q += ` AND actor_user_id=?`
		args = append(args, filter.UserID)
	}
	if filter.AppID != "" {
		q += ` AND app_id=?`
		args = append(args, filter.AppID)
	}
	if filter.Outcome != "" {
		q += ` AND outcome=?`
		args = append(args, filter.Outcome)
	}
	if filter.Path != "" {
		q += ` AND path LIKE ?` + likeEscapeSQL
		args = append(args, likeContains(filter.Path))
	}
	if filter.AuditNote != "" {
		q += ` AND audit_note LIKE ?` + likeEscapeSQL
		args = append(args, likeContains(filter.AuditNote))
	}
	if filter.EventType != "" {
		q += ` AND event_type=?`
		args = append(args, filter.EventType)
	}
	if filter.Method != "" {
		q += ` AND method=?`
		args = append(args, filter.Method)
	}
	if filter.Status != "" {
		if s.dialect.Name() == "mysql" {
			q += ` AND CAST(status AS CHAR) LIKE ?` + likeEscapeSQL
		} else {
			q += ` AND CAST(status AS TEXT) LIKE ?` + likeEscapeSQL
		}
		args = append(args, likeContains(filter.Status))
	}
	if min, max, ok := auditStatusClassRange(filter.StatusClass); ok {
		q += ` AND status>=? AND status<=?`
		args = append(args, min, max)
	}
	if filter.Username != "" {
		q += ` AND actor_username LIKE ?` + likeEscapeSQL
		args = append(args, likeContains(filter.Username))
	}
	if filter.SourceIP != "" {
		q += ` AND source_ip LIKE ?` + likeEscapeSQL
		args = append(args, likeContains(filter.SourceIP))
	}
	if types := splitAuditCSV(filter.CallerType); len(types) == 1 {
		q += ` AND caller_type=?`
		args = append(args, types[0])
	} else if len(types) > 1 {
		q += ` AND caller_type IN (` + placeholders(len(types)) + `)`
		for _, typ := range types {
			args = append(args, typ)
		}
	}
	if channel := strings.TrimSpace(filter.Channel); channel != "" {
		q += ` AND channel=?`
		args = append(args, channel)
	}
	if console := strings.TrimSpace(filter.Console); console != "" {
		q += ` AND console=?`
		args = append(args, console)
	}
	// Timestamps are stored as UTC RFC 3339 text on every dialect, so the same
	// string comparison used by retention also applies the time-range window.
	if !filter.Since.IsZero() {
		q += ` AND timestamp>=?`
		args = append(args, fmtTime(filter.Since))
	}
	if !filter.Until.IsZero() {
		q += ` AND timestamp<=?`
		args = append(args, fmtTime(filter.Until))
	}
	return q, args
}

func (s *DB) ListAudit(ctx context.Context, filter store.AuditFilter) ([]store.AuditEvent, error) {
	where, args := s.auditWhere(filter)
	col := auditSortColumn(filter.Sort)
	dir := "DESC"
	if filter.Sort != "" && !filter.Desc {
		dir = "ASC"
	}
	if filter.Cursor != "" {
		cursor, err := store.DecodeAuditCursor(filter.Cursor, filter)
		if err != nil {
			return nil, err
		}
		op := "<"
		if dir == "ASC" {
			op = ">"
		}
		if col == "id" {
			where += ` AND id ` + op + ` ?`
			args = append(args, cursor.ID)
		} else {
			where += ` AND (` + col + ` ` + op + ` ? OR (` + col + ` = ? AND id ` + op + ` ?))`
			arg := auditCursorArg(col, cursor.Value)
			args = append(args, arg, arg, cursor.ID)
		}
	}
	q := `SELECT id, timestamp, request_id, parent_request_id, actor_user_id, actor_username, caller_type, token_id,
  on_behalf_of, app_id, method, path, status, outcome, source_ip, latency_ms, audit_note, event_type, detail_json, channel, console
FROM audit_events` + where + ` ORDER BY ` + col + ` ` + dir
	if col != "id" {
		q += `, id ` + dir
	}
	if !filter.Unlimited {
		limit := filter.Limit
		if limit <= 0 {
			limit = 100
		}
		q += fmt.Sprintf(` LIMIT %d`, limit)
		if filter.Cursor == "" && filter.Offset > 0 {
			q += fmt.Sprintf(` OFFSET %d`, filter.Offset)
		}
	} else if filter.Cursor == "" && filter.Offset > 0 {
		q += fmt.Sprintf(` LIMIT 1000000 OFFSET %d`, filter.Offset)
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
			&e.OnBehalfOf, &e.AppID, &e.Method, &e.Path, &e.Status, &e.Outcome, &e.SourceIP, &e.LatencyMS, &e.AuditNote, &e.EventType, &e.DetailJSON, &e.Channel, &e.Console); err != nil {
			return nil, err
		}
		e.Timestamp = parseTime(ts)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *DB) CountAudit(ctx context.Context, filter store.AuditFilter) (int, error) {
	where, args := s.auditWhere(filter)
	var n int
	if err := s.queryRow(ctx, `SELECT COUNT(*) FROM audit_events`+where, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *DB) DistinctAuditValues(ctx context.Context, field string, filter store.AuditFilter) ([]string, error) {
	col, ok := store.AuditFacetColumn(field)
	if !ok {
		return nil, fmt.Errorf("unsupported facet field")
	}
	where, args := s.auditWhere(filter)
	q := `SELECT DISTINCT ` + col + ` FROM audit_events` + where + ` AND ` + col + ` <> '' ORDER BY ` + col
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, rows.Err()
}

func (s *DB) CountAuditCapped(ctx context.Context, filter store.AuditFilter, cap int) (int, bool, error) {
	if cap <= 0 {
		n, err := s.CountAudit(ctx, filter)
		return n, false, err
	}
	where, args := s.auditWhere(filter)
	q := fmt.Sprintf(`SELECT COUNT(*) FROM (SELECT 1 FROM audit_events%s LIMIT %d) capped`, where, cap+1)
	var n int
	if err := s.queryRow(ctx, q, args...).Scan(&n); err != nil {
		return 0, false, err
	}
	if n > cap {
		return cap, true, nil
	}
	return n, false, nil
}

func defaultUIMode(mode string) string {
	if mode == "" {
		return "server-rendered"
	}
	return mode
}

func jsonOrEmptyArray(s string) string {
	if s == "" {
		return "[]"
	}
	return s
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *DB) DeleteAuditBefore(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.exec(ctx, `DELETE FROM audit_events WHERE timestamp < ?`, fmtTime(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func splitAuditCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || seen[part] {
			continue
		}
		seen[part] = true
		out = append(out, part)
	}
	return out
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}
