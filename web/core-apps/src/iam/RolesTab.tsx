import { useEffect, useState } from "react";
import { api } from "../api";
import type { Role } from "../types";
import { Table } from "../shared/Table";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";

export function RolesTab() {
  const [roles, setRoles] = useState<Role[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<Role[]>("/apps/iam/api/roles")
      .then((list) => {
        if (!cancelled) setRoles(list ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load roles");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (error) return <ErrorState message={error} />;
  if (roles.length === 0) return <EmptyState>No roles yet.</EmptyState>;

  return (
    <Table
      columns={[
        { header: "Name", cell: (r) => r.name },
        { header: "Label", cell: (r) => r.label },
        { header: "App", cell: (r) => r.app_id || "—" },
        { header: "Preset", cell: (r) => (r.is_preset ? "yes" : "no") },
      ]}
      rows={roles}
      rowKey={(r) => r.id}
    />
  );
}
