import { useEffect, useState } from "react";
import { api } from "../api";
import type { Token } from "../types";
import { Button } from "../shared/Button";
import { DataGrid, RelativeTime, tokenStatus } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import type { IAMAccess } from "./access";

type TokensTabProps = {
  access: IAMAccess;
};

/** Read-only list of every token. Creation lives in Account Settings and principal dialogs. */
export function TokensTab({ access }: TokensTabProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    const list = await api<Token[]>("/apps/iam/api/tokens");
    setTokens(list ?? []);
  }

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load tokens");
    });
  }, []);

  async function revoke(id: string) {
    try {
      await api(`/apps/iam/api/tokens/${id}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to revoke token");
    }
  }

  if (error) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <p className="gd-muted">All tokens across users, service accounts, and apps. This list never creates tokens.</p>
      {tokens.length === 0 ? (
        <EmptyState>No API tokens yet.</EmptyState>
      ) : (
        <DataGrid
          gridId="iam.tokens"
          exportCsv={{ filename: "iam-tokens.csv" }}
          columns={[
            { id: "owner_type", header: "Owner type", value: "owner_type" },
            { id: "owner_id", header: "Owner", value: "owner_id" },
            { id: "name", header: "Name", value: "name" },
            { id: "description", header: "Description", value: (t) => t.description || "" },
            { id: "prefix", header: "Prefix", value: "prefix" },
            {
              id: "created",
              header: "Created",
              value: "created_at",
              cell: (t) => <RelativeTime value={t.created_at} />,
            },
            {
              id: "expires",
              header: "Expires",
              value: (t) => t.expires_at || "Never",
              cell: (t) => (t.expires_at ? <RelativeTime value={t.expires_at} /> : "Never expires"),
            },
            {
              id: "last_used",
              header: "Last used",
              value: (t) => t.last_used_at || "",
              cell: (t) => <RelativeTime value={t.last_used_at} />,
            },
            {
              id: "status",
              header: "Status",
              value: (t) => tokenStatus(t),
            },
            {
              id: "actions",
              header: "Actions",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (t) =>
                access.permissions.tokens_revoke && !t.revoked_at ? (
                  <Button
                    onClick={(e) => {
                      e.stopPropagation();
                      void revoke(t.id);
                    }}
                  >
                    Revoke
                  </Button>
                ) : null,
            },
          ]}
          rows={tokens}
          rowKey={(t) => t.id}
        />
      )}
    </div>
  );
}
