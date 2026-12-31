package sqldb

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Target is a parsed database connection.
type Target struct {
	Dialect string
	Driver  string
	DSN     string
	// SQLitePath is the filesystem path for SQLite targets (empty for :memory:).
	SQLitePath string
}

// ParseURL accepts a database URL or a bare SQLite filesystem path.
//
// Supported forms:
//   - gatedock.db, /data/gatedock.db, :memory:
//   - sqlite://gatedock.db, sqlite:///data/gatedock.db, sqlite://:memory:
//   - postgres://... / postgresql://...
//   - mysql://user:pass@host:3306/dbname
func ParseURL(raw string) (Target, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Target{}, fmt.Errorf("database URL is empty")
	}

	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://"):
		dsn := raw
		if strings.HasPrefix(lower, "postgresql://") {
			dsn = "postgres://" + raw[len("postgresql://"):]
		}
		return Target{Dialect: "postgres", Driver: "pgx", DSN: dsn}, nil
	case strings.HasPrefix(lower, "mysql://"):
		dsn, err := mysqlDSN(raw)
		if err != nil {
			return Target{}, err
		}
		return Target{Dialect: "mysql", Driver: "mysql", DSN: dsn}, nil
	case strings.HasPrefix(lower, "sqlite:"):
		path, err := sqlitePathFromURL(raw)
		if err != nil {
			return Target{}, err
		}
		return sqliteTarget(path), nil
	case strings.Contains(raw, "://"):
		return Target{}, fmt.Errorf("unsupported database URL scheme in %q", raw)
	default:
		return sqliteTarget(raw), nil
	}
}

func sqliteTarget(path string) Target {
	dsn := path
	if !strings.Contains(path, "?") {
		// Apply on every connection. SQLite foreign keys default off, and
		// database/sql may open more than one connection over the pool lifetime.
		dsn = path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	sqlitePath := path
	if path == ":memory:" {
		sqlitePath = ""
	}
	return Target{Dialect: "sqlite", Driver: "sqlite", DSN: dsn, SQLitePath: sqlitePath}
}

func sqlitePathFromURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("sqlite URL: %w", err)
	}
	if u.Scheme != "sqlite" {
		return "", fmt.Errorf("sqlite URL: unexpected scheme %q", u.Scheme)
	}
	// sqlite://:memory:
	if u.Host == ":memory:" || u.Opaque == ":memory:" {
		return ":memory:", nil
	}
	if u.Path == "/:memory:" || u.Path == ":memory:" {
		return ":memory:", nil
	}
	// sqlite:///data/gatedock.db → /data/gatedock.db
	if strings.HasPrefix(u.Path, "/") && u.Host == "" {
		if u.Path == "/" {
			return "", fmt.Errorf("sqlite URL missing path")
		}
		return u.Path, nil
	}
	// sqlite://gatedock.db → host is the relative path
	if u.Host != "" && (u.Path == "" || u.Path == "/") {
		return u.Host, nil
	}
	if u.Host != "" && u.Path != "" {
		return u.Host + u.Path, nil
	}
	if u.Opaque != "" {
		return u.Opaque, nil
	}
	return "", fmt.Errorf("sqlite URL missing path")
}

func mysqlDSN(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("mysql URL: %w", err)
	}
	if u.User == nil {
		return "", fmt.Errorf("mysql URL missing user")
	}
	user := u.User.Username()
	pass, _ := u.User.Password()
	host := u.Host
	if host == "" {
		return "", fmt.Errorf("mysql URL missing host")
	}
	if !strings.Contains(host, ":") {
		host = net.JoinHostPort(host, "3306")
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return "", fmt.Errorf("mysql URL missing database name")
	}
	q := u.Query()
	if q.Get("parseTime") == "" {
		q.Set("parseTime", "false")
	}
	if q.Get("charset") == "" {
		q.Set("charset", "utf8mb4")
	}
	if q.Get("multiStatements") == "" {
		q.Set("multiStatements", "false")
	}
	auth := user
	if pass != "" || strings.Contains(raw, ":@") || u.User.String() != user {
		auth = user + ":" + pass
	}
	return fmt.Sprintf("%s@tcp(%s)/%s?%s", auth, host, dbName, q.Encode()), nil
}
