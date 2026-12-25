import { useEffect, useState } from "react";
import { api } from "../api";
import type { MintedToken, Token } from "../types";
import { Button } from "../shared/Button";
import { Table } from "../shared/Table";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";

export function TokensTab() {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [shownOnce, setShownOnce] = useState<string | null>(null);

  async function load() {
    const list = await api<Token[]>("/api/admin/tokens?owner_type=user");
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
      const res = await api<MintedToken>("/api/admin/tokens", {
        method: "POST",
        body: JSON.stringify({
          name,
          owner_type: "user",
          scopes: [{ app_id: "calc-api", category: "Routes", path: "/api/*" }],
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
      await api(`/api/admin/tokens/${id}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to revoke token");
    }
  }

  if (error) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <div>
        <Button variant="primary" onClick={() => void createPat()}>
          Create PAT
        </Button>
      </div>
      {shownOnce ? (
        <p>
          Token (shown once): <code>{shownOnce}</code>
        </p>
      ) : null}
      {tokens.length === 0 ? (
        <EmptyState>No API tokens yet.</EmptyState>
      ) : (
        <Table
          columns={[
            { header: "Name", cell: (t) => t.name },
            { header: "Prefix", cell: (t) => t.prefix },
            { header: "Created", cell: (t) => String(t.created_at ?? "") },
            {
              header: "Actions",
              cell: (t) => (
                <Button
                  onClick={(e) => {
                    e.stopPropagation();
                    void revoke(t.id);
                  }}
                >
                  Revoke
                </Button>
              ),
            },
          ]}
          rows={tokens}
          rowKey={(t) => t.id}
        />
      )}
    </div>
  );
}
