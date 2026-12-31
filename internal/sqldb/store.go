package sqldb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

func now() time.Time { return time.Now().UTC() }
func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t
}
func parseTimePtr(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	t := parseTime(s.String)
	return &t
}
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *DB) enabledArg(b bool) any {
	if s.dialect != nil && s.dialect.Name() == "postgres" {
		return b
	}
	return boolInt(b)
}

// sqlBool scans INTEGER 0/1 and BOOLEAN values into a Go bool.
type sqlBool struct {
	B bool
}

func (b *sqlBool) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		b.B = false
	case bool:
		b.B = v
	case int64:
		b.B = v != 0
	case int32:
		b.B = v != 0
	case int:
		b.B = v != 0
	case []byte:
		s := string(v)
		b.B = s == "1" || s == "t" || s == "true" || s == "TRUE"
	case string:
		b.B = v == "1" || v == "t" || v == "true" || v == "TRUE"
	default:
		return fmt.Errorf("cannot scan %T into bool", src)
	}
	return nil
}
func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
func deref(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func (s *DB) txExec(ctx context.Context, tx *sqlx.Tx, query string, args ...any) (sql.Result, error) {
	return tx.ExecContext(ctx, s.rebind(query), args...)
}
