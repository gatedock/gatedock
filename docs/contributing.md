# Contributing

Schema changes after `0001_init.sql` go in a new numbered migration for each dialect (`internal/sqldb/migrations/{sqlite,postgres,mysql}/`). Do not edit `0001_init.sql` for incremental changes. Built-in IAM roles are also repaired at startup by `EnsureBuiltInRoles`, so existing installs receive new system roles even when the seed is data rather than a table change.
