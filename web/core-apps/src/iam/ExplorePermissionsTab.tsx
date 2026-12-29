import { useEffect, useMemo, useState } from "react";
import { api } from "../api";
import type { GateDockContext } from "../gatedock";
import type { AssignablePermission } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { DataGrid } from "@gatedock/ui";

type CatalogResponse = {
  permissions: AssignablePermission[];
};

type ExplorePermissionsTabProps = {
  context: GateDockContext;
};

function principalsHref(path: string): string {
  return `/apps/iam/permissions?path=${encodeURIComponent(path)}`;
}

/** Browse every assignable permission and open who holds it. */
export function ExplorePermissionsTab({ context }: ExplorePermissionsTabProps) {
  const [permissions, setPermissions] = useState<AssignablePermission[] | null>(null);
  const [query, setQuery] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<CatalogResponse>("/apps/iam/api/permissions")
      .then((res) => {
        if (!cancelled) setPermissions(res?.permissions ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load permissions");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const filtered = useMemo(() => {
    const list = permissions ?? [];
    const q = query.trim().toLowerCase();
    if (!q) return list;
    return list.filter((p) => {
      const hay = `${p.path} ${p.label} ${p.category} ${(p.apps ?? []).join(" ")}`.toLowerCase();
      return hay.includes(q);
    });
  }, [permissions, query]);

  const groups = useMemo(() => {
    const map = new Map<string, AssignablePermission[]>();
    for (const perm of filtered) {
      const key = perm.category || "*";
      const bucket = map.get(key) ?? [];
      bucket.push(perm);
      map.set(key, bucket);
    }
    return [...map.entries()];
  }, [filtered]);

  function openHolders(path: string) {
    const href = principalsHref(path);
    if (typeof context.openWindow === "function") {
      void context.openWindow(href, { modal: true, size: "large" });
      return;
    }
    window.location.assign(href);
  }

  return (
    <div className="gd-stack">
      <h3>Explore Permissions</h3>
      <p className="gd-muted">
        Every assignable permission from GateDock and Docked Apps, grouped by category.
      </p>
      <div className="gd-toolbar">
        <input
          aria-label="Search permissions"
          placeholder="Search path, label, or app"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>
      {error ? <ErrorState message={error} /> : null}
      {permissions && filtered.length === 0 ? (
        <EmptyState>No permissions match this search.</EmptyState>
      ) : null}
      {groups.map(([category, rows]) => (
        <section key={category} className="gd-stack">
          <h4 className="gd-perm-category">{category === "*" ? "All" : `/${category}`}</h4>
          <DataGrid
            gridId={`iam.permissions.${category === "*" ? "all" : category.replace(/[^A-Za-z0-9._-]/g, "-")}`}
            exportCsv={{ filename: "iam-permissions.csv" }}
            columns={[
              { id: "path", header: "Permission", cell: (r) => r.path, accessor: (r) => r.path },
              { id: "label", header: "Label", cell: (r) => r.label, accessor: (r) => r.label },
              {
                id: "apps",
                header: "Apps",
                accessor: (r) => (r.apps && r.apps.length > 0 ? r.apps.join(", ") : "—"),
                cell: (r) => (r.apps && r.apps.length > 0 ? r.apps.join(", ") : "—"),
              },
              {
                id: "holders",
                header: "Holders",
                enableSorting: false,
                enableFilter: false,
                csv: () => "",
                cell: (r) => (
                  <Button
                    variant="primary"
                    aria-label={`Who has ${r.path}`}
                    onClick={() => openHolders(r.path)}
                  >
                    Who has this
                  </Button>
                ),
              },
            ]}
            rows={rows}
            rowKey={(r) => r.path}
          />
        </section>
      ))}
    </div>
  );
}
