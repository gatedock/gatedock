-- Seed the built-in App Administrator role for existing installs.
-- Fresh installs also run this after 0001; EnsureBuiltInRoles repairs identity and grants.
INSERT INTO principals (
  id, type, slug, display_name, email, enabled, managed_by, description, last_login_at, created_at, updated_at
) VALUES (
  'rol_system_app_admin', 'role', 'system:app-admin', 'App Administrator', NULL, TRUE, 'system',
  'Built-in immutable role that docks and manages apps in App Inventory and hands out access to Docked Apps. Cannot administer IAM beyond that.',
  NULL, '2027-01-02T00:00:00Z', '2027-01-02T00:00:00Z'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a01', 'rol_system_app_admin', '/Routes/inventory/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/Routes/inventory/*')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a02', 'rol_system_app_admin', '/Routes/iam/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/Routes/iam/*')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a03', 'rol_system_app_admin', '/IAM/Directory/Read', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Directory/Read')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a04', 'rol_system_app_admin', '/IAM/Grants/Routes/*', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Grants/Routes/*')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a05', 'rol_system_app_admin', '/IAM/Groups/Create', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Groups/Create')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a06', 'rol_system_app_admin', '/IAM/Groups/ModifyMembers', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Groups/ModifyMembers')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a07', 'rol_system_app_admin', '/IAM/Groups/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Groups/ModifyRoles')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a08', 'rol_system_app_admin', '/IAM/Users/ModifyGroups', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Users/ModifyGroups')
ON CONFLICT (id) DO NOTHING;

INSERT INTO grants (id, principal_id, path, expires_at, created_by, note, created_at)
SELECT 'grt_00000000000000000000000000000a09', 'rol_system_app_admin', '/IAM/Users/ModifyRoles', NULL, NULL, NULL, '2027-01-02T00:00:00Z'
WHERE EXISTS (SELECT 1 FROM principals WHERE id='rol_system_app_admin')
  AND NOT EXISTS (SELECT 1 FROM grants WHERE principal_id='rol_system_app_admin' AND path='/IAM/Users/ModifyRoles')
ON CONFLICT (id) DO NOTHING;
