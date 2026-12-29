import { useEffect, useMemo, useState } from "react";
import { api } from "../api";
import type { GateDockContext } from "../gatedock";
import type { PermissionHolder } from "../types";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { PageHeader } from "../shared/PageHeader";
import { DataGrid } from "@gatedock/ui";

type HoldersResponse = {
  path: string;
  principals: PermissionHolder[];
};

type PermissionPrincipalsPageProps = {
  context: GateDockContext;
  permissionPath: string;
};

const TYPE_LABEL: Record<string, string> = {
  user: "User",
  group: "Group",
  role: "Role",
  service_account: "Service Account",
};

function typeLabel(t: string): string {
  return TYPE_LABEL[t] || t;
}

/** Routable IAM Page listing principals that hold one permission. */
export function PermissionPrincipalsPage({ context, permissionPath }: PermissionPrincipalsPageProps) {
  const [holders, setHolders] = useState<PermissionHolder[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (context.inWindow && typeof context.setTitle === "function") {
      context.setTitle(`Who has ${permissionPath}`);
    }
  }, [context, permissionPath]);

  useEffect(() => {
    let cancelled = false;
    setHolders(null);
    setError(null);
    const q = new URLSearchParams({ path: permissionPath });
    api<HoldersResponse>(`/apps/iam/api/permissions/holders?${q.toString()}`)
      .then((res) => {
        if (!cancelled) setHolders(res?.principals ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load principals");
      });
    return () => {
      cancelled = true;
    };
  }, [permissionPath]);

  const grouped = useMemo(() => {
    const order = ["user", "group", "role", "service_account"];
    const map = new Map<string, PermissionHolder[]>();
    for (const row of holders ?? []) {
      const bucket = map.get(row.principal_type) ?? [];
      bucket.push(row);
      map.set(row.principal_type, bucket);
    }
    return order
      .filter((t) => (map.get(t) ?? []).length > 0)
      .map((t) => [t, map.get(t) ?? []] as const)
      .concat(
        [...map.entries()].filter(([t]) => !order.includes(t)),
      );
  }, [holders]);

  return (
    <div className="gd-app">
      <PageHeader
        title="Permission holders"
        description={`Principals that have ${permissionPath}, and how they received it.`}
      />
      {error ? <ErrorState message={error} /> : null}
      {holders && holders.length === 0 ? (
        <EmptyState>No principals have this permission.</EmptyState>
      ) : null}
      {grouped.map(([type, rows]) => (
        <section key={type} className="gd-stack" style={{ marginBottom: "1rem" }}>
          <h3>{typeLabel(type)}s</h3>
          <DataGrid
            gridId={`iam.permission-holders.${type.replace(/[^A-Za-z0-9._-]/g, "-")}`}
            columns={[
              {
                id: "principal",
                header: "Principal",
                accessor: (r) => r.display_name || r.name,
                cell: (r) => r.display_name || r.name,
              },
              {
                id: "how",
                header: "How",
                accessor: (r) => r.reasons.map((reason) => reason.summary).join("; "),
                cell: (r) => (
                  <ul className="gd-reason-list">
                    {r.reasons.map((reason, i) => (
                      <li key={`${reason.grant_path}:${i}`}>
                        <span className="gd-badge">{reason.kind}</span> {reason.summary}
                      </li>
                    ))}
                  </ul>
                ),
              },
            ]}
            rows={rows}
            rowKey={(r) => r.principal_id}
          />
        </section>
      ))}
    </div>
  );
}

export function permissionPathFromContext(path: string): string | null {
  const raw = path.startsWith("/") ? path : `/${path}`;
  let url: URL;
  try {
    url = new URL(raw, "http://gatedock.local");
  } catch {
    return null;
  }
  if (!url.pathname.startsWith("/permissions")) return null;
  const fromQuery = url.searchParams.get("path");
  if (fromQuery) return fromQuery;
  return null;
}
