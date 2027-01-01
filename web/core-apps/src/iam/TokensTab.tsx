import { useEffect, useMemo, useState } from "react";
import { TokenDeleteButton, TokenListCard, tokenStatus } from "@gatedock/ui";
import { api } from "../api";
import type { Token } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";
import type { IAMAccess } from "./access";
import { typeLabel } from "./principals";

type TokensTabProps = {
  access: IAMAccess;
};

const TYPE_FILTERS = [
  { value: "all", label: "All" },
  { value: "user", label: "User" },
  { value: "service_account", label: "Service Account" },
  { value: "app", label: "App" },
] as const;

function useDebouncedValue(value: string, delayMs: number): string {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), delayMs);
    return () => window.clearTimeout(timer);
  }, [value, delayMs]);
  return debounced;
}

/** List of every token. Creation lives in Account Settings and principal dialogs. */
export function TokensTab({ access }: TokensTabProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [type, setType] = useState("all");
  const [query, setQuery] = useState("");
  const debouncedQuery = useDebouncedValue(query, 250);

  async function load() {
    const list = await api<Token[]>("/apps/iam/api/tokens");
    setTokens(list ?? []);
  }

  useEffect(() => {
    load()
      .then(() => setLoaded(true))
      .catch((e: unknown) => {
        setError(e instanceof Error ? e.message : "Failed to load tokens");
        setLoaded(true);
      });
  }, []);

  const filtered = useMemo(() => {
    const q = debouncedQuery.trim().toLowerCase();
    return tokens.filter((token) => {
      if (type !== "all" && token.owner_type !== type) return false;
      if (!q) return true;
      const principal = (token.owner_name || token.owner_id || "").toLowerCase();
      const prefix = (token.prefix || "").toLowerCase();
      return principal.includes(q) || prefix.includes(q);
    });
  }, [tokens, type, debouncedQuery]);

  async function revoke(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to revoke token");
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: string) {
    if (!window.confirm("Delete this token? It cannot be recovered.")) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}/delete`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to delete token");
    } finally {
      setBusy(false);
    }
  }

  if (error && tokens.length === 0) return <ErrorState message={error} />;

  return (
    <div className="gd-stack">
      <p className="gd-muted">All tokens across users, service accounts, and apps. This list never creates tokens.</p>
      <div className="gd-toolbar">
        <label>
          Principal type{" "}
          <Select aria-label="Principal type" value={type} onChange={(e) => setType(e.target.value)}>
            {TYPE_FILTERS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </Select>
        </label>
        <input
          aria-label="Search tokens"
          placeholder="Search principal name or token prefix"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>
      {error ? <p className="gd-muted">{error}</p> : null}
      {!loaded ? (
        <p className="gd-muted">Loading tokens…</p>
      ) : tokens.length === 0 ? (
        <EmptyState>No API tokens yet.</EmptyState>
      ) : filtered.length === 0 ? (
        <EmptyState>No matching tokens.</EmptyState>
      ) : (
        <ul className="gd-token-list">
          {filtered.map((token) => {
            const active = tokenStatus(token) === "Active";
            return (
              <TokenListCard
                key={token.id}
                name={token.name}
                description={token.description}
                prefix={token.prefix}
                createdAt={token.created_at}
                expiresAt={token.expires_at}
                lastUsedAt={token.last_used_at}
                revokedAt={token.revoked_at}
                showPrincipal
                principalType={typeLabel(token.owner_type || "")}
                principalName={token.owner_name || token.owner_id}
                actions={
                  access.permissions.tokens_revoke ? (
                    active ? (
                      <Button disabled={busy} onClick={() => void revoke(token.id)}>
                        Revoke
                      </Button>
                    ) : (
                      <TokenDeleteButton name={token.name} disabled={busy} onClick={() => void remove(token.id)} />
                    )
                  ) : null
                }
              />
            );
          })}
        </ul>
      )}
    </div>
  );
}
