CREATE INDEX IF NOT EXISTS idx_audit_ts_id ON audit_events(timestamp, id);
