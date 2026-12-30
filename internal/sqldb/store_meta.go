package sqldb

import (
	"context"
	"database/sql"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

// GetPolicyVersion returns the monotonic IAM/inventory policy counter.
func (s *DB) GetPolicyVersion(ctx context.Context) (int64, error) {
	var v int64
	err := s.queryRow(ctx, `SELECT policy_version FROM policy_meta WHERE id = 1`).Scan(&v)
	if err == sql.ErrNoRows {
		return 0, store.ErrNotFound
	}
	return v, err
}

// PutLoginState stores short-lived OIDC/SAML login state.
func (s *DB) PutLoginState(ctx context.Context, id, kind, payload string, expires time.Time) error {
	_, _ = s.DeleteExpiredLoginStates(ctx, now())
	_, err := s.exec(ctx, `
INSERT INTO login_states (id, kind, payload, expires_at) VALUES (?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET kind=excluded.kind, payload=excluded.payload, expires_at=excluded.expires_at`,
		id, kind, payload, fmtTime(expires))
	if err != nil && s.dialect.Name() == "mysql" {
		_, err = s.exec(ctx, `
INSERT INTO login_states (id, kind, payload, expires_at) VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE kind=VALUES(kind), payload=VALUES(payload), expires_at=VALUES(expires_at)`,
			id, kind, payload, fmtTime(expires))
	}
	return err
}

// GetLoginState returns a login state if it exists and has not expired.
func (s *DB) GetLoginState(ctx context.Context, id string) (*store.LoginState, error) {
	var st store.LoginState
	var exp string
	err := s.queryRow(ctx, `SELECT id, kind, payload, expires_at FROM login_states WHERE id=?`, id).
		Scan(&st.ID, &st.Kind, &st.Payload, &exp)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	st.ExpiresAt = parseTime(exp)
	if now().After(st.ExpiresAt) {
		_ = s.DeleteLoginState(ctx, id)
		return nil, store.ErrNotFound
	}
	return &st, nil
}

// TakeLoginState loads and deletes a login state (one-time use).
func (s *DB) TakeLoginState(ctx context.Context, id string) (*store.LoginState, error) {
	st, err := s.GetLoginState(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.DeleteLoginState(ctx, id)
	return st, nil
}

// DeleteLoginState removes one login state row.
func (s *DB) DeleteLoginState(ctx context.Context, id string) error {
	_, err := s.exec(ctx, `DELETE FROM login_states WHERE id=?`, id)
	return err
}

// ListLoginStates returns unexpired login states of a given kind.
func (s *DB) ListLoginStates(ctx context.Context, kind string) ([]store.LoginState, error) {
	rows, err := s.query(ctx, `SELECT id, kind, payload, expires_at FROM login_states WHERE kind=?`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.LoginState
	nowTs := now()
	for rows.Next() {
		var st store.LoginState
		var exp string
		if err := rows.Scan(&st.ID, &st.Kind, &st.Payload, &exp); err != nil {
			return nil, err
		}
		st.ExpiresAt = parseTime(exp)
		if nowTs.After(st.ExpiresAt) {
			continue
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// DeleteExpiredLoginStates removes login rows whose expiry is before t.
func (s *DB) DeleteExpiredLoginStates(ctx context.Context, t time.Time) (int64, error) {
	res, err := s.exec(ctx, `DELETE FROM login_states WHERE expires_at < ?`, fmtTime(t))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *DB) metaTableKey() string {
	return s.ident("key")
}

// GetMeta returns a gateway metadata value.
func (s *DB) GetMeta(ctx context.Context, key string) (string, error) {
	var v string
	err := s.queryRow(ctx, `SELECT value FROM gateway_meta WHERE `+s.metaTableKey()+`=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", store.ErrNotFound
	}
	return v, err
}

// PutMeta upserts a gateway metadata value.
func (s *DB) PutMeta(ctx context.Context, key, value string) error {
	k := s.metaTableKey()
	if s.dialect.Name() == "mysql" {
		_, err := s.exec(ctx, `INSERT INTO gateway_meta (`+k+`, value) VALUES (?, ?) ON DUPLICATE KEY UPDATE value=VALUES(value)`, key, value)
		return err
	}
	_, err := s.exec(ctx, `INSERT INTO gateway_meta (`+k+`, value) VALUES (?, ?) ON CONFLICT(`+k+`) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// EnsureMeta inserts key=value if absent and returns the stored value.
func (s *DB) EnsureMeta(ctx context.Context, key, value string) (string, error) {
	q := s.dialect.InsertIgnore("gateway_meta", s.metaTableKey()+", value", "?, ?", s.metaTableKey())
	if _, err := s.exec(ctx, q, key, value); err != nil {
		return "", err
	}
	return s.GetMeta(ctx, key)
}

// CompareAndSwapMeta replaces key with newValue only when the stored value equals oldValue.
func (s *DB) CompareAndSwapMeta(ctx context.Context, key, oldValue, newValue string) (bool, error) {
	res, err := s.exec(ctx, `UPDATE gateway_meta SET value=? WHERE `+s.metaTableKey()+`=? AND value=?`, newValue, key, oldValue)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}
