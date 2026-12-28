ALTER TABLE docked_apps ADD COLUMN app_version TEXT NOT NULL DEFAULT '';
ALTER TABLE docked_apps ADD COLUMN default_ui_mode TEXT NOT NULL DEFAULT 'server-rendered';
ALTER TABLE docked_apps ADD COLUMN provides_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE docked_apps ADD COLUMN requires_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE docked_apps ADD COLUMN packages_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE docked_apps ADD COLUMN health_url TEXT NOT NULL DEFAULT '';
