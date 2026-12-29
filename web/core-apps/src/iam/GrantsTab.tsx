import { useEffect, useMemo, useState } from "react";
import { api } from "../api";
import type {
  DockedApp,
  EffectiveGrant,
  Grant,
  Group,
  PermissionCategory,
  PermissionsCatalog,
  Role,
  ServiceAccount,
  User,
} from "../types";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";

type PrincipalType = "role" | "group" | "user" | "service_account";

type ListItem = {
  path: string;
  label: string;
  grantId?: string;
  inherited?: boolean;
  inheritedFrom?: string;
};

const PRINCIPAL_TYPES: { value: PrincipalType; label: string }[] = [
  { value: "role", label: "Role" },
  { value: "group", label: "Group" },
  { value: "user", label: "User" },
  { value: "service_account", label: "Service Account" },
];

function isBuiltInRole(role: Role | undefined): boolean {
  return Boolean(role && (role.built_in || role.managed_by === "system"));
}

function isManagedRole(role: Role | undefined): boolean {
  return Boolean(role && !isBuiltInRole(role) && (role.managed_by || role.app_id || role.is_preset));
}

/**
 * Dual-listbox permission assignment for any principal type.
 * Inherited grants are shown greyed and read-only.
 */
export function GrantsTab() {
  const [apps, setApps] = useState<DockedApp[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [services, setServices] = useState<ServiceAccount[]>([]);
  const [principalType, setPrincipalType] = useState<PrincipalType>("role");
  const [principalId, setPrincipalId] = useState("");
  const [appId, setAppId] = useState("");
  const [categories, setCategories] = useState<PermissionCategory[]>([]);
  const [category, setCategory] = useState("Routes");
  const [available, setAvailable] = useState<ListItem[]>([]);
  const [granted, setGranted] = useState<ListItem[]>([]);
  const [selectedAvail, setSelectedAvail] = useState<string[]>([]);
  const [selectedGranted, setSelectedGranted] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [reload, setReload] = useState(0);

  const selectedRole = useMemo(
    () => (principalType === "role" ? roles.find((r) => r.id === principalId) : undefined),
    [principalType, roles, principalId],
  );
  const managed = isManagedRole(selectedRole);
  const managedBy = selectedRole?.managed_by || selectedRole?.app_id || "";
  const anonymousRole = isBuiltInRole(selectedRole) && (selectedRole?.slug === "system:anonymous" || selectedRole?.name === "anonymous");

  const pickerLabel =
    principalType === "role"
      ? "Role"
      : principalType === "group"
        ? "Group"
        : principalType === "user"
          ? "User"
          : "Service Account";

  const pickerOptions = useMemo(() => {
    if (principalType === "role") {
      return roles.map((r) => ({
        id: r.id,
        label: `${r.label || r.name}${
          isBuiltInRole(r) ? " (built-in)" : isManagedRole(r) ? ` (managed by ${r.managed_by || r.app_id})` : ""
        }`,
      }));
    }
    if (principalType === "group") {
      return groups.map((g) => ({ id: g.id, label: g.name }));
    }
    if (principalType === "user") {
      return users.map((u) => ({ id: u.id, label: u.username }));
    }
    return services.map((s) => ({ id: s.id, label: s.name }));
  }, [principalType, roles, groups, users, services]);

  useEffect(() => {
    let cancelled = false;
    Promise.all([
      api<DockedApp[]>("/apps/inventory/api/apps"),
      api<Role[]>("/apps/iam/api/roles"),
      api<Group[]>("/apps/iam/api/groups"),
      api<User[]>("/apps/iam/api/users"),
      api<ServiceAccount[]>("/apps/iam/api/service-accounts"),
    ])
      .then(([appList, roleList, groupList, userList, serviceList]) => {
        if (cancelled) return;
        const nextApps = appList ?? [];
        const nextRoles = roleList ?? [];
        setApps(nextApps);
        setRoles(nextRoles);
        setGroups(groupList ?? []);
        setUsers(userList ?? []);
        setServices(serviceList ?? []);
        if (nextApps[0]) setAppId(nextApps[0].id);
        if (nextRoles[0]) setPrincipalId(nextRoles[0].id);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load grants UI");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    const first = pickerOptions[0]?.id ?? "";
    if (!pickerOptions.some((o) => o.id === principalId)) {
      setPrincipalId(first);
    }
  }, [pickerOptions, principalId]);

  useEffect(() => {
    if (!appId || !principalId) return;
    let cancelled = false;

    async function refresh() {
      try {
        let catalog: PermissionsCatalog = { categories: [] };
        try {
          catalog = await api<PermissionsCatalog>(`/apps/iam/api/permissions/${appId}`);
        } catch {
          catalog = { categories: [] };
        }
        const cats =
          catalog.categories?.length > 0
            ? catalog.categories
            : [{ category: "Routes", children: [{ path: "/*", label: "All routes" }] }];
        if (cancelled) return;
        setCategories(cats);
        const active = cats.find((c) => c.category === category) ?? cats[0];
        const activeName = active?.category ?? "Routes";
        if (activeName !== category) {
          setCategory(activeName);
        }
        const nodes = active?.children ?? [{ path: "/*", label: "All" }];
        const [direct, effective] = await Promise.all([
          api<Grant[]>(
            `/apps/iam/api/grants?principal_type=${encodeURIComponent(principalType)}&principal_id=${encodeURIComponent(principalId)}`,
          ),
          api<EffectiveGrant[]>(
            `/apps/iam/api/grants?principal_id=${encodeURIComponent(principalId)}&effective=1`,
          ),
        ]);
        if (cancelled) return;
        const compose = (p: string) => {
          if (p.startsWith("/Routes/") || p === "/*") return p;
          if (activeName === "Routes") {
            if (p === "/*" || p === "*") return `/Routes/${appId}/*`;
            return `/Routes/${appId}${p.startsWith("/") ? p : `/${p}`}`;
          }
          if (p.startsWith(`/${activeName}`)) return p;
          return `/${activeName}${p.startsWith("/") ? p : `/${p}`}`;
        };
        const inCategory = (path: string) => {
          if (path === "/*") return true;
          if (activeName === "Routes") return path.startsWith("/Routes/");
          return path === `/${activeName}` || path.startsWith(`/${activeName}/`);
        };
        const directList = (direct ?? []).filter((g) => inCategory(g.path) || g.path === "/*");
        const inheritedList = (effective ?? []).filter(
          (g) => g.inherited && (inCategory(g.path) || g.path === "/*"),
        );
        const grantedPaths = new Set([
          ...directList.map((g) => g.path),
          ...inheritedList.map((g) => g.path),
        ]);
        setAvailable(
          nodes
            .filter((n) => !grantedPaths.has(compose(n.path)) && !grantedPaths.has(n.path))
            .map((n) => ({ path: compose(n.path), label: `${n.label} (${compose(n.path)})` })),
        );
        setGranted([
          ...directList.map((g) => ({
            path: g.path,
            label: g.path,
            grantId: g.id,
          })),
          ...inheritedList
            .filter((g) => !directList.some((d) => d.path === g.path))
            .map((g) => ({
              path: g.path,
              label: `${g.path} (inherited from ${g.inherited_from || g.source_name})`,
              inherited: true,
              inheritedFrom: g.inherited_from || g.source_name,
            })),
        ]);
        setSelectedAvail([]);
        setSelectedGranted([]);
        setError(null);
      } catch (e: unknown) {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to refresh grants");
      }
    }

    void refresh();
    return () => {
      cancelled = true;
    };
  }, [appId, principalId, principalType, category, reload]);

  function toggle(list: string[], path: string): string[] {
    return list.includes(path) ? list.filter((p) => p !== path) : [...list, path];
  }

  async function grantSelected() {
    if (managed) return;
    if (anonymousRole) {
      if (
        !window.confirm(
          "Granting a permission to Anonymous makes it public to signed-out visitors. Continue?",
        )
      ) {
        return;
      }
    }
    try {
      for (const path of selectedAvail) {
        await api("/apps/iam/api/grants", {
          method: "POST",
          body: JSON.stringify({
            principal_type: principalType,
            principal_id: principalId,
            path,
          }),
        });
      }
      setReload((n) => n + 1);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to grant permission");
    }
  }

  async function revokeSelected() {
    if (managed) return;
    try {
      for (const path of selectedGranted) {
        const item = granted.find((g) => g.path === path);
        if (item?.inherited || !item?.grantId) continue;
        await api(`/apps/iam/api/grants?id=${encodeURIComponent(item.grantId)}`, {
          method: "DELETE",
        });
      }
      setReload((n) => n + 1);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to revoke permission");
    }
  }

  if (error && apps.length === 0) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <p className="gd-muted">
        Dual-listbox permission assignment by category. Inherited grants appear greyed.
      </p>
      {error ? <ErrorState message={error} /> : null}
      {managed ? (
        <p className="gd-muted">
          Grants on this role are managed by {managedBy} and cannot be changed here.
        </p>
      ) : null}
      {anonymousRole ? (
        <p className="gd-muted">
          Warning: grants on Anonymous are public to signed-out visitors.
        </p>
      ) : null}
      <div className="gd-toolbar">
        <label>
          Principal Type{" "}
          <Select
            value={principalType}
            onChange={(e) => setPrincipalType(e.target.value as PrincipalType)}
          >
            {PRINCIPAL_TYPES.map((t) => (
              <option key={t.value} value={t.value}>
                {t.label}
              </option>
            ))}
          </Select>
        </label>
        <label>
          {pickerLabel}{" "}
          <Select value={principalId} onChange={(e) => setPrincipalId(e.target.value)}>
            {pickerOptions.map((o) => (
              <option key={o.id} value={o.id}>
                {o.label}
              </option>
            ))}
          </Select>
        </label>
        <label>
          App{" "}
          <Select value={appId} onChange={(e) => setAppId(e.target.value)}>
            {apps.map((a) => (
              <option key={a.id} value={a.id}>
                {a.id}
              </option>
            ))}
          </Select>
        </label>
        <label>
          Category{" "}
          <Select value={category} onChange={(e) => setCategory(e.target.value)}>
            {categories.map((c) => (
              <option key={c.category} value={c.category}>
                {c.category}
              </option>
            ))}
          </Select>
        </label>
      </div>
      <div className="gd-row">
        <div className="gd-col">
          <h3>Available</h3>
          <div className="gd-listbox">
            {available.map((item) => (
              <button
                key={item.path}
                type="button"
                className={selectedAvail.includes(item.path) ? "sel" : undefined}
                onClick={() => setSelectedAvail((cur) => toggle(cur, item.path))}
                disabled={managed}
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            gap: "0.5rem",
            justifyContent: "center",
          }}
        >
          <Button variant="primary" onClick={() => void grantSelected()} disabled={managed}>
            Grant →
          </Button>
          <Button onClick={() => void revokeSelected()} disabled={managed}>
            ← Revoke
          </Button>
        </div>
        <div className="gd-col">
          <h3>Granted</h3>
          <div className="gd-listbox">
            {granted.map((item) => (
              <button
                key={item.grantId || `${item.path}:${item.inherited ? "inh" : "dir"}`}
                type="button"
                className={[
                  selectedGranted.includes(item.path) ? "sel" : "",
                  item.inherited ? "inherited" : "",
                ]
                  .filter(Boolean)
                  .join(" ") || undefined}
                title={
                  item.inherited
                    ? `Inherited from ${item.inheritedFrom || "another principal"}`
                    : undefined
                }
                onClick={() => {
                  if (item.inherited) return;
                  setSelectedGranted((cur) => toggle(cur, item.path));
                }}
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
