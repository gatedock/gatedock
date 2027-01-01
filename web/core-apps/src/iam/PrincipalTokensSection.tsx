import { useEffect, useState } from "react";
import { api } from "../api";
import type { EffectiveGrant, MintedToken, Principal, Token } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { TokenCreateForm } from "./TokenCreateForm";
import type { IAMAccess } from "./access";

type PrincipalTokensSectionProps = {
  principal: Principal;
  access: IAMAccess;
};

function errorText(err: unknown): string {
  const raw = err instanceof Error ? err.message : "Request failed";
  try {
    const parsed = JSON.parse(raw) as { error?: string };
    if (parsed.error) return parsed.error;
  } catch {
    /* plain text */
  }
  return raw;
}

function canCreateFor(principal: Principal, access: IAMAccess): boolean {
  if (principal.type === "service_account") return access.permissions.service_accounts_manage_tokens;
  if (principal.type === "app") return access.permissions.tokens_create;
  return false;
}

function canListFor(principal: Principal, access: IAMAccess): boolean {
  if (access.permissions.tokens_read) return true;
  return canCreateFor(principal, access);
}

export function PrincipalTokensSection({ principal, access }: PrincipalTokensSectionProps) {
  const [tokens, setTokens] = useState<Token[]>([]);
  const [grants, setGrants] = useState<EffectiveGrant[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [creating, setCreating] = useState(false);
  const [shownOnce, setShownOnce] = useState<string | null>(null);
  const canList = canListFor(principal, access);
  const canCreate = canCreateFor(principal, access);
  const ownerType = principal.type === "app" ? "app" : "service_account";

  async function load() {
    if (!canList) return;
    const [list, effective] = await Promise.all([
      api<Token[]>(
        `/apps/iam/api/tokens?owner_type=${encodeURIComponent(ownerType)}&owner_id=${encodeURIComponent(principal.id)}`,
      ),
      api<EffectiveGrant[]>(`/apps/iam/api/grants?principal_id=${encodeURIComponent(principal.id)}&effective=1`),
    ]);
    setTokens(list ?? []);
    setGrants(effective ?? []);
  }

  useEffect(() => {
    setCreating(false);
    setShownOnce(null);
    setError(null);
    load().catch((e: unknown) => setError(errorText(e)));
  }, [principal.id, principal.type, canList]);

  async function createToken(body: {
    name: string;
    description: string;
    scopes: { path: string }[];
    expires_in_days: number;
  }) {
    setBusy(true);
    setError(null);
    try {
      const minted = await api<MintedToken>("/apps/iam/api/tokens", {
        method: "POST",
        body: JSON.stringify({
          ...body,
          owner_type: ownerType,
          owner_id: principal.id,
        }),
      });
      setShownOnce(minted.token);
      setCreating(false);
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
      await load();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  if (!canList && !canCreate) return null;

  return (
    <section className="gd-stack">
      <h3>Tokens</h3>
      {error ? <p className="gd-muted">{error}</p> : null}
      {shownOnce ? (
        <p>
          Token (shown once): <code>{shownOnce}</code>
        </p>
      ) : null}
      {canCreate && !creating ? (
        <div>
          <Button variant="primary" disabled={busy} onClick={() => setCreating(true)}>
            Create token
          </Button>
        </div>
      ) : null}
      {creating ? (
        <TokenCreateForm grants={grants} busy={busy} onCancel={() => setCreating(false)} onCreate={createToken} />
      ) : null}
      {tokens.length === 0 ? (
        <EmptyState>No tokens for this principal.</EmptyState>
      ) : (
        <div className="gd-scroll-table">
          <table className="gd-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Description</th>
                <th>Prefix</th>
                <th>Created</th>
                <th>Expires</th>
                <th>Status</th>
                <th> </th>
              </tr>
            </thead>
            <tbody>
              {tokens.map((token) => (
                <tr key={token.id}>
                  <td>{token.name}</td>
                  <td>{token.description || "—"}</td>
                  <td>
                    <code>{token.prefix}</code>
                  </td>
                  <td>{token.created_at}</td>
                  <td>{token.expires_at || "—"}</td>
                  <td>{token.revoked_at ? "Revoked" : "Active"}</td>
                  <td>
                    {access.permissions.tokens_revoke && !token.revoked_at ? (
                      <Button
                        disabled={busy}
                        onClick={(e) => {
                          e.stopPropagation();
                          void revoke(token.id);
                        }}
                      >
                        Revoke
                      </Button>
                    ) : null}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
