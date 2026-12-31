import { useEffect, useState } from "react";
import { api } from "../api";
import type { MintedToken, Token } from "../types";
import { Button } from "../shared/Button";
import { DataGrid } from "@gatedock/ui";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import type { IAMAccess } from "./access";

type TokensTabProps = {
  access: IAMAccess;
};

export function TokensTab({ access }: TokensTabProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [shownOnce, setShownOnce] = useState<string | null>(null);

  async function load() {
    const list = await api<Token[]>("/apps/iam/api/tokens?owner_type=user");
    setTokens(list ?? []);
  }

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load tokens");
    });
  }, []);

  async function createPat() {
    const name = window.prompt("Token name", "demo-pat");
    if (!name) return;
    try {
      const res = await api<MintedToken>("/apps/iam/api/tokens", {
        method: "POST",
        body: JSON.stringify({
          name,
          owner_type: "user",
          scopes: [{ path: "/Routes/sandbox/*" }],
          expires_in_days: 90,
        }),
      });
      setShownOnce(res.token);
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to create token");
    }
  }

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
      {access.full ? (
        <div>
          <Button variant="primary" onClick={() => void createPat()}>
            Create PAT
          </Button>
        </div>
      ) : null}
      {shownOnce ? (
        <p>
          Token (shown once): <code>{shownOnce}</code>
        </p>
      ) : null}
      {tokens.length === 0 ? (
        <EmptyState>No API tokens yet.</EmptyState>
      ) : (
        <DataGrid
          gridId="iam.tokens"
          exportCsv={{ filename: "iam-tokens.csv" }}
          columns={[
            { id: "name", header: "Name", value: "name" },
            { id: "prefix", header: "Prefix", value: "prefix" },
            { id: "created", header: "Created", value: "created_at" },
            {
              id: "actions",
              header: "Actions",
              value: () => null,
              sortable: false,
              filterable: false,
              cell: (t) =>
                access.permissions.tokens_revoke ? (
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
