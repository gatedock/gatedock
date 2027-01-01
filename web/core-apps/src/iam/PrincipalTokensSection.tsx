import { useEffect, useState } from "react";
import {
  TokenButton,
  TokenCreateForm,
  TokenDeleteButton,
  TokenListCard,
  TokenShownOnce,
  tokenStatus,
} from "@gatedock/ui";
import { api } from "../api";
import type { MintedToken, Principal, Token } from "../types";
import { EmptyState } from "../shared/EmptyState";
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
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [creating, setCreating] = useState(false);
  const [shownOnce, setShownOnce] = useState<string | null>(null);
  const canList = canListFor(principal, access);
  const canCreate = canCreateFor(principal, access);
  const ownerType = principal.type === "app" ? "app" : "service_account";

  async function load() {
    if (!canList) return;
    const list = await api<Token[]>(
      `/apps/iam/api/tokens?owner_type=${encodeURIComponent(ownerType)}&owner_id=${encodeURIComponent(principal.id)}`,
    );
    setTokens(list ?? []);
  }

  useEffect(() => {
    setCreating(false);
    setShownOnce(null);
    setError(null);
    load().catch((e: unknown) => setError(errorText(e)));
  }, [principal.id, principal.type, canList]);

  async function createToken(body: { name: string; description: string; expires_in_days: number | null }) {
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

  async function remove(id: string) {
    if (!window.confirm("Delete this token? It cannot be recovered.")) return;
    setBusy(true);
    setError(null);
    try {
      await api(`/apps/iam/api/tokens/${encodeURIComponent(id)}/delete`, { method: "DELETE" });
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
      {shownOnce ? <TokenShownOnce token={shownOnce} /> : null}
      {canCreate && !creating ? (
        <div>
          <TokenButton variant="primary" disabled={busy} onClick={() => setCreating(true)}>
            Create token
          </TokenButton>
        </div>
      ) : null}
      {creating ? (
        <TokenCreateForm
          busy={busy}
          helper={
            ownerType === "app"
              ? "This token always has the same permissions as this app."
              : "This token always has the same permissions as this service account."
          }
          onCancel={() => setCreating(false)}
          onCreate={createToken}
        />
      ) : null}
      {tokens.length === 0 ? (
        <EmptyState>No tokens for this principal.</EmptyState>
      ) : (
        <ul className="gd-token-list">
          {tokens.map((token) => {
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
                actions={
                  access.permissions.tokens_revoke ? (
                    active ? (
                      <TokenButton
                        disabled={busy}
                        onClick={(e) => {
                          e.stopPropagation();
                          void revoke(token.id);
                        }}
                      >
                        Revoke
                      </TokenButton>
                    ) : (
                      <TokenDeleteButton
                        name={token.name}
                        disabled={busy}
                        onClick={() => {
                          void remove(token.id);
                        }}
                      />
                    )
                  ) : null
                }
              />
            );
          })}
        </ul>
      )}
    </section>
  );
}
