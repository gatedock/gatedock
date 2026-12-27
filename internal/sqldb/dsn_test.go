package sqldb

import "testing"

func TestParseURLSQLite(t *testing.T) {
	cases := []struct {
		in, path string
	}{
		{"gatedock.db", "gatedock.db"},
		{"/data/gatedock.db", "/data/gatedock.db"},
		{":memory:", ":memory:"},
		{"sqlite://gatedock.db", "gatedock.db"},
		{"sqlite:///data/gatedock.db", "/data/gatedock.db"},
		{"sqlite://:memory:", ":memory:"},
	}
	for _, tc := range cases {
		got, err := ParseURL(tc.in)
		if err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got.Dialect != "sqlite" || got.Driver != "sqlite" {
			t.Fatalf("%s: %+v", tc.in, got)
		}
		if tc.path == ":memory:" {
			if got.SQLitePath != "" {
				t.Fatalf("%s: sqlite path %q", tc.in, got.SQLitePath)
			}
		} else if got.SQLitePath != tc.path {
			t.Fatalf("%s: sqlite path %q want %q", tc.in, got.SQLitePath, tc.path)
		}
	}
}

func TestParseURLPostgresAndMySQL(t *testing.T) {
	pg, err := ParseURL("postgresql://gatedock:secret@db:5432/gatedock?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if pg.Dialect != "postgres" || pg.DSN != "postgres://gatedock:secret@db:5432/gatedock?sslmode=disable" {
		t.Fatalf("%+v", pg)
	}

	my, err := ParseURL("mysql://gatedock:secret@db.example:3306/gatedock")
	if err != nil {
		t.Fatal(err)
	}
	if my.Dialect != "mysql" {
		t.Fatalf("%+v", my)
	}
	if my.DSN != "gatedock:secret@tcp(db.example:3306)/gatedock?charset=utf8mb4&multiStatements=false&parseTime=false" {
		t.Fatalf("dsn=%q", my.DSN)
	}
}

func TestParseURLRejectsUnknownScheme(t *testing.T) {
	if _, err := ParseURL("redis://localhost/0"); err == nil {
		t.Fatal("expected error")
	}
}
