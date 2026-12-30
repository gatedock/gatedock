package sqldb

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/gatedock/gatedock/internal/store"
)

func navAppIDsJSON(ids []string) string {
	if ids == nil {
		ids = []string{}
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseNavAppIDs(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil || ids == nil {
		return []string{}
	}
	return ids
}

func (s *DB) CreateWebConsole(ctx context.Context, c *store.WebConsole) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now()
	}
	c.UpdatedAt = now()
	_, err := s.exec(ctx, `
INSERT INTO web_consoles (id, display_name, prefix, entrypoint, css, enabled, nav_app_ids_json, allow_anonymous, builtin, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.DisplayName, c.Prefix, c.Entrypoint, c.CSS, boolInt(c.Enabled), navAppIDsJSON(c.NavAppIDs),
		boolInt(c.AllowAnonymous), boolInt(c.Builtin), fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt))
	return err
}

func scanWebConsole(scanner interface {
	Scan(dest ...any) error
}) (*store.WebConsole, error) {
	var c store.WebConsole
	var enabled, allowAnonymous, builtin int
	var navJSON, created, updated string
	err := scanner.Scan(&c.ID, &c.DisplayName, &c.Prefix, &c.Entrypoint, &c.CSS, &enabled, &navJSON, &allowAnonymous, &builtin, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Enabled = enabled != 0
	c.AllowAnonymous = allowAnonymous != 0
	c.Builtin = builtin != 0
	c.NavAppIDs = parseNavAppIDs(navJSON)
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

const webConsoleSelect = `
SELECT id, display_name, prefix, entrypoint, css, enabled, nav_app_ids_json, allow_anonymous, builtin, created_at, updated_at
FROM web_consoles`

func (s *DB) GetWebConsole(ctx context.Context, id string) (*store.WebConsole, error) {
	return scanWebConsole(s.queryRow(ctx, webConsoleSelect+` WHERE id=?`, id))
}

func (s *DB) GetWebConsoleByPrefix(ctx context.Context, prefix string) (*store.WebConsole, error) {
	return scanWebConsole(s.queryRow(ctx, webConsoleSelect+` WHERE prefix=?`, prefix))
}

func (s *DB) ListWebConsoles(ctx context.Context) ([]store.WebConsole, error) {
	rows, err := s.query(ctx, webConsoleSelect+` ORDER BY prefix, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.WebConsole
	for rows.Next() {
		c, err := scanWebConsole(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	if out == nil {
		out = []store.WebConsole{}
	}
	return out, rows.Err()
}

func (s *DB) UpdateWebConsole(ctx context.Context, c *store.WebConsole) error {
	c.UpdatedAt = now()
	res, err := s.exec(ctx, `
UPDATE web_consoles SET display_name=?, prefix=?, entrypoint=?, css=?, enabled=?, nav_app_ids_json=?, allow_anonymous=?, builtin=?, updated_at=?
WHERE id=?`,
		c.DisplayName, c.Prefix, c.Entrypoint, c.CSS, boolInt(c.Enabled), navAppIDsJSON(c.NavAppIDs),
		boolInt(c.AllowAnonymous), boolInt(c.Builtin), fmtTime(c.UpdatedAt), c.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *DB) DeleteWebConsole(ctx context.Context, id string) error {
	res, err := s.exec(ctx, `DELETE FROM web_consoles WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// EnsureDefaultWebConsole seeds the built-in Console at / when missing.
func (s *DB) EnsureDefaultWebConsole(ctx context.Context) error {
	_, err := s.GetWebConsole(ctx, store.DefaultWebConsoleID)
	if err == nil {
		return nil
	}
	if err != store.ErrNotFound {
		return err
	}
	return s.CreateWebConsole(ctx, &store.WebConsole{
		ID:          store.DefaultWebConsoleID,
		DisplayName: "GateDock Console",
		Prefix:      "/",
		Enabled:     true,
		NavAppIDs:   []string{},
		Builtin:     true,
	})
}
