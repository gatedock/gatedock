import { useEffect, useState } from "react";
import { api } from "../api";
import type { EffectiveGrant, User } from "../types";
import { Badge, DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";

export function UsersTab() {
  const [users, setUsers] = useState<User[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<User | null>(null);
  const [grants, setGrants] = useState<EffectiveGrant[] | null>(null);
  const [grantError, setGrantError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<User[]>("/apps/iam/api/users")
      .then((list) => {
        if (!cancelled) setUsers(list ?? []);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load users");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  async function openUser(user: User) {
    setSelected(user);
    setGrants(null);
    setGrantError(null);
    try {
      const list = await api<EffectiveGrant[]>(`/apps/iam/api/users/${user.id}/grants`);
      setGrants(list ?? []);
    } catch (e: unknown) {
      setGrantError(e instanceof Error ? e.message : "Failed to load grants");
    }
  }

  if (error) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <p className="gd-muted">
        Click a user to see effective grants. Inherited grants are greyed with tooltips.
      </p>
      {users.length === 0 ? (
        <EmptyState>No users yet.</EmptyState>
      ) : (
        <DataGrid
          gridId="iam.users"
          exportCsv={{ filename: "iam-users.csv" }}
          columns={[
            { id: "username", header: "Username", value: "username" },
            { id: "email", header: "Email", value: "email" },
            { id: "name", header: "Name", value: "display_name" },
            {
              id: "status",
              header: "Status",
              value: (u) => (u.disabled ? "disabled" : "active"),
              filter: { type: "select", options: ["active", "disabled"] },
              cell: (u) => (
                <Badge tone={u.disabled ? "danger" : "success"}>
                  {u.disabled ? "disabled" : "active"}
                </Badge>
              ),
            },
          ]}
          rows={users}
          rowKey={(u) => u.id}
          onRowClick={(u) => {
            void openUser(u);
          }}
        />
      )}
      {selected ? (
        <div>
          <h3>
            {selected.username} — effective grants
          </h3>
          {grantError ? <ErrorState message={grantError} /> : null}
          {grants && grants.length === 0 ? (
            <EmptyState>This user has no effective grants.</EmptyState>
          ) : null}
          {grants && grants.length > 0 ? (
            <DataGrid
              gridId="iam.users.grants"
              columns={[
                { id: "path", header: "Path", value: "path" },
                { id: "category", header: "Category", value: "category" },
                { id: "app", header: "App", value: "app_id" },
                {
                  id: "source",
                  header: "Source",
                  value: (g) => (g.inherited ? g.inherited_from || g.source_name : "direct"),
                  cell: (g) =>
                    g.inherited ? (
                      <span
                        className="gd-inherited gd-tooltip"
                        title={`Inherited from ${g.inherited_from || g.source_name}`}
                      >
                        {g.inherited_from || g.source_name}
                      </span>
                    ) : (
                      "direct"
                    ),
                },
              ]}
              rows={grants}
              rowKey={(g, i) => `${g.app_id}:${g.category}:${g.path}:${i}`}
              rowClassName={(g) => (g.inherited ? "gd-inherited" : undefined)}
            />
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
