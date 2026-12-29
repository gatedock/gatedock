import { useEffect, useState } from "react";
import { api } from "../api";
import type { Group } from "../types";
import { DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";

export function GroupsTab() {
  const [groups, setGroups] = useState<Group[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<Group[]>("/apps/iam/api/groups")
      .then((list) => {
        if (!cancelled) setGroups(list ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load groups");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (error) return <ErrorState message={error} />;
  if (groups.length === 0) return <EmptyState>No groups yet.</EmptyState>;

  return (
    <DataGrid
      gridId="iam.groups"
      exportCsv={{ filename: "iam-groups.csv" }}
      columns={[
        { id: "name", header: "Name", cell: (g) => g.name, accessor: (g) => g.name },
        { id: "description", header: "Description", cell: (g) => g.description, accessor: (g) => g.description },
      ]}
      rows={groups}
      rowKey={(g) => g.id}
    />
  );
}
