import { useEffect, useState } from "react";
import { api } from "../api";
import type {
  DockedApp,
  Grant,
  PermissionCategory,
  PermissionsCatalog,
  Role,
} from "../types";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";

type ListItem = {
  path: string;
  label: string;
  grantId?: string;
};

/**
 * Dual-listbox permission assignment by app + role + category.
 * Inherited grants are not shown here: this tab edits grants on a role.
 */
export function GrantsTab() {
  const [apps, setApps] = useState<DockedApp[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [appId, setAppId] = useState("");
  const [roleId, setRoleId] = useState("");
  const [categories, setCategories] = useState<PermissionCategory[]>([]);
  const [category, setCategory] = useState("Routes");
  const [available, setAvailable] = useState<ListItem[]>([]);
  const [granted, setGranted] = useState<ListItem[]>([]);
  const [selectedAvail, setSelectedAvail] = useState<string[]>([]);
  const [selectedGranted, setSelectedGranted] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let cancelled = false;
    Promise.all([api<DockedApp[]>("/apps/inventory/api/apps"), api<Role[]>("/apps/iam/api/roles")])
      .then(([appList, roleList]) => {
        if (cancelled) return;
        const nextApps = appList ?? [];
        const nextRoles = roleList ?? [];
        setApps(nextApps);
        setRoles(nextRoles);
        if (nextApps[0]) setAppId(nextApps[0].id);
        if (nextRoles[0]) setRoleId(nextRoles[0].id);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load grants UI");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!appId || !roleId) return;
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
        const grants = await api<Grant[]>(
          `/apps/iam/api/grants?principal_type=role&principal_id=${encodeURIComponent(roleId)}&app_id=${encodeURIComponent(appId)}&category=${encodeURIComponent(activeName)}`,
        );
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
        const grantedPaths = new Set((grants ?? []).map((g) => g.path));
        setAvailable(
          nodes
            .filter((n) => !grantedPaths.has(compose(n.path)) && !grantedPaths.has(n.path))
            .map((n) => ({ path: compose(n.path), label: `${n.label} (${compose(n.path)})` })),
        );
        setGranted(
          (grants ?? []).map((g) => ({
            path: g.path,
            label: g.path,
            grantId: g.id,
          })),
        );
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
  }, [appId, roleId, category, reload]);

  function toggle(list: string[], path: string): string[] {
    return list.includes(path) ? list.filter((p) => p !== path) : [...list, path];
  }

  async function grantSelected() {
    for (const path of selectedAvail) {
      await api("/apps/iam/api/grants", {
        method: "POST",
        body: JSON.stringify({
          principal_type: "role",
          principal_id: roleId,
          path,
        }),
      });
    }
    setReload((n) => n + 1);
  }

  async function revokeSelected() {
    for (const path of selectedGranted) {
      const item = granted.find((g) => g.path === path);
      if (item?.grantId) {
        await api(`/apps/iam/api/grants?id=${encodeURIComponent(item.grantId)}`, {
          method: "DELETE",
        });
      }
    }
    setReload((n) => n + 1);
  }

  if (error && apps.length === 0) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <p className="gd-muted">
        Dual-listbox permission assignment by category. Inherited grants appear greyed.
      </p>
      {error ? <ErrorState message={error} /> : null}
      <div className="gd-toolbar">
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
          Role{" "}
          <Select value={roleId} onChange={(e) => setRoleId(e.target.value)}>
            {roles.map((r) => (
              <option key={r.id} value={r.id}>
                {r.label || r.name}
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
          <Button variant="primary" onClick={() => void grantSelected()}>
            Grant →
          </Button>
          <Button onClick={() => void revokeSelected()}>← Revoke</Button>
        </div>
        <div className="gd-col">
          <h3>Granted</h3>
          <div className="gd-listbox">
            {granted.map((item) => (
              <button
                key={item.grantId || item.path}
                type="button"
                className={selectedGranted.includes(item.path) ? "sel" : undefined}
                onClick={() => setSelectedGranted((cur) => toggle(cur, item.path))}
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
