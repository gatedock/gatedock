package sqldb

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/gatedock/gatedock/internal/store"
)

func stringListJSON(items []string) string {
	if items == nil {
		items = []string{}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseStringList(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil || items == nil {
		return []string{}
	}
	return items
}

func (s *DB) CreateWebConsole(ctx context.Context, c *store.WebConsole) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now()
	}
	c.UpdatedAt = now()
	_, err := s.exec(ctx, `
INSERT INTO web_consoles (id, display_name, prefix, script_module, stylesheet, enabled, nav_tags_include_json, nav_tags_exclude_json, allow_anonymous, default_app, direct_paths_json, builtin, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.DisplayName, c.Prefix, c.ScriptModule, c.Stylesheet, boolInt(c.Enabled),
		stringListJSON(c.NavTagsInclude), stringListJSON(c.NavTagsExclude),
		boolInt(c.AllowAnonymous), c.DefaultApp, stringListJSON(c.DirectPaths),
		boolInt(c.Builtin), fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt))
	return err
}

func scanWebConsole(scanner interface {
	Scan(dest ...any) error
}) (*store.WebConsole, error) {
	var c store.WebConsole
	var enabled, allowAnonymous, builtin int
	var includeJSON, excludeJSON, rawJSON, created, updated string
	err := scanner.Scan(&c.ID, &c.DisplayName, &c.Prefix, &c.ScriptModule, &c.Stylesheet, &enabled, &includeJSON, &excludeJSON, &allowAnonymous, &c.DefaultApp, &rawJSON, &builtin, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Enabled = enabled != 0
	c.AllowAnonymous = allowAnonymous != 0
	c.Builtin = builtin != 0
	c.NavTagsInclude = parseStringList(includeJSON)
	c.NavTagsExclude = parseStringList(excludeJSON)
	c.DirectPaths = parseStringList(rawJSON)
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

const webConsoleSelect = `
SELECT id, display_name, prefix, script_module, stylesheet, enabled, nav_tags_include_json, nav_tags_exclude_json, allow_anonymous, default_app, direct_paths_json, builtin, created_at, updated_at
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
UPDATE web_consoles SET display_name=?, prefix=?, script_module=?, stylesheet=?, enabled=?, nav_tags_include_json=?, nav_tags_exclude_json=?, allow_anonymous=?, default_app=?, direct_paths_json=?, builtin=?, updated_at=?
WHERE id=?`,
		c.DisplayName, c.Prefix, c.ScriptModule, c.Stylesheet, boolInt(c.Enabled),
		stringListJSON(c.NavTagsInclude), stringListJSON(c.NavTagsExclude),
		boolInt(c.AllowAnonymous), c.DefaultApp, stringListJSON(c.DirectPaths),
		boolInt(c.Builtin), fmtTime(c.UpdatedAt), c.ID)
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

// EnsureDefaultWebConsole seeds the built-in Web Console at / when missing.
func (s *DB) EnsureDefaultWebConsole(ctx context.Context) error {
	_, err := s.GetWebConsole(ctx, store.DefaultWebConsoleID)
	if err == nil {
		return nil
	}
	if err != store.ErrNotFound {
		return err
	}
	return s.CreateWebConsole(ctx, &store.WebConsole{
		ID:             store.DefaultWebConsoleID,
		DisplayName:    "GateDock Web Console",
		Prefix:         "/",
		Enabled:        true,
		NavTagsInclude: []string{},
		NavTagsExclude: []string{},
		DirectPaths:    []string{},
		Builtin:        true,
	})
}
