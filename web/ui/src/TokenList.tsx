import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Ban, Pencil, Plus, Trash2 } from "lucide-react";
import { ConfirmDialog } from "./ConfirmDialog";
import { tokenStatus } from "./formatRelativeTime";
import { IconButton } from "./IconButton";
import { ensureGridStyles } from "./styles";
import { TokenListCard } from "./TokenListCard";
import type { TokenScopeInput } from "./tokenScopes";

export type TokenListItem = {
  id: string;
  name: string;
  description?: string;
  prefix: string;
  created_at: string;
  expires_at?: string | null;
  last_used_at?: string | null;
  revoked_at?: string | null;
  owner_type?: string;
  owner_name?: string;
  owner_id?: string;
  scopes?: TokenScopeInput[];
  scopes_updated_at?: string | null;
};

export type TokenListProps = {
  tokens: readonly TokenListItem[];
  busy?: boolean;
  canAct?: boolean;
  canRevoke?: boolean;
  canDelete?: boolean;
  showPrincipal?: boolean;
  showScopes?: boolean;
  principalType?: (token: TokenListItem) => string;
  empty?: ReactNode;
  heading?: ReactNode;
  headerNote?: ReactNode;
  canCreate?: boolean;
  onCreate?: () => void;
  createPanel?: ReactNode;
  onRevoke: (id: string) => void | Promise<void>;
  onDelete: (id: string) => void | Promise<void>;
  onEditScopes?: (token: TokenListItem) => void;
};

function isUserPAT(token: TokenListItem): boolean {
  return !token.owner_type || token.owner_type === "user";
}

/** Shared token card list with Edit scopes, Revoke, and Delete icon buttons. */
export function TokenList({
  tokens,
  busy = false,
  canAct = true,
  canRevoke,
  canDelete,
  showPrincipal = false,
  showScopes = false,
  principalType,
  empty,
  heading,
  headerNote,
  canCreate = false,
  onCreate,
  createPanel,
  onRevoke,
  onDelete,
  onEditScopes,
}: TokenListProps) {
  const ref = useRef<HTMLDivElement>(null);
  const [revokeTarget, setRevokeTarget] = useState<TokenListItem | null>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);

  const list =
    tokens.length === 0 ? (
      empty ?? null
    ) : (
      <ul className="gd-token-list">
        {tokens.map((token) => {
          const active = tokenStatus(token) === "Active";
          const userPAT = isUserPAT(token);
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
              showPrincipal={showPrincipal}
              principalType={principalType ? principalType(token) : token.owner_type}
              principalName={token.owner_name || token.owner_id}
              scopes={showScopes && userPAT ? token.scopes : undefined}
              scopesUpdatedAt={showScopes && userPAT ? token.scopes_updated_at : undefined}
              actions={
                <>
                  {active && onEditScopes && userPAT ? (
                    <IconButton
                      label="Edit scopes"
                      disabled={busy}
                      onClick={(e) => {
                        e.stopPropagation();
                        onEditScopes(token);
                      }}
                    >
                      <Pencil size={16} aria-hidden="true" />
                    </IconButton>
                  ) : null}
                  {active && (canRevoke ?? canAct) ? (
                    <IconButton
                      label="Revoke token"
                      disabled={busy}
                      onClick={(e) => {
                        e.stopPropagation();
                        setRevokeTarget(token);
                      }}
                    >
                      <Ban size={16} aria-hidden="true" />
                    </IconButton>
                  ) : null}
                  {(canDelete ?? canAct) ? (
                    <IconButton
                      label="Delete token"
                      className="gd-token-delete-icon"
                      disabled={busy}
                      onClick={(e) => {
                        e.stopPropagation();
                        if (!window.confirm("Delete this token? It cannot be recovered.")) return;
                        void onDelete(token.id);
                      }}
                    >
                      <Trash2 size={16} aria-hidden="true" />
                    </IconButton>
                  ) : null}
                </>
              }
            />
          );
        })}
      </ul>
    );

  return (
    <div ref={ref} className={heading || createPanel ? "gd-token-section" : undefined}>
      {heading ? (
        <div className="gd-token-list-head">
          <h3 className="gd-token-list-heading">{heading}</h3>
          {canCreate && onCreate ? (
            <IconButton label="Create token" disabled={busy} onClick={onCreate}>
              <Plus size={16} aria-hidden="true" />
            </IconButton>
          ) : null}
        </div>
      ) : null}
      {headerNote}
      {createPanel}
      {list}
      <ConfirmDialog
        open={Boolean(revokeTarget)}
        title="Revoke token?"
        body={revokeTarget ? `${revokeTarget.name} stops working immediately. This can't be undone.` : ""}
        confirmLabel="Revoke"
        anchor={ref.current}
        busy={busy}
        onCancel={() => setRevokeTarget(null)}
        onConfirm={() => {
          if (!revokeTarget) return;
          const id = revokeTarget.id;
          setRevokeTarget(null);
          void onRevoke(id);
        }}
      />
    </div>
  );
}
