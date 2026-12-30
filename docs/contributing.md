# Contributing

Until the first release, GateDock has no incremental schema migrations. Dev starts a fresh database on every restart. Schema changes edit `internal/sqldb/migrations/{sqlite,postgres,mysql}/0001_init.sql` directly. After the first release, later numbered migrations can be added beside that base schema.
